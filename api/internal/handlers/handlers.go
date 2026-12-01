package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sammorton11/honeypot-proxy/internal/geoip"
	"github.com/sammorton11/honeypot-proxy/internal/models"
	"github.com/sammorton11/honeypot-proxy/internal/repository"
)

var googleClient = &http.Client{Timeout: 5 * time.Second}

type googleTokenInfo struct {
	Aud   string `json:"aud"`
	Email string `json:"email"`
}

func verifyGoogleToken(r *http.Request, idToken, clientID string) (string, error) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet,
		"https://oauth2.googleapis.com/tokeninfo?id_token="+idToken, nil)
	if err != nil {
		return "", err
	}
	resp, err := googleClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("google rejected token")
	}
	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return "", err
	}
	if info.Aud != clientID {
		return "", fmt.Errorf("token audience mismatch")
	}
	return info.Email, nil
}

func GoogleAuth(allowedEmail, apiKey, googleClientID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if allowedEmail == "" || apiKey == "" || googleClientID == "" {
			http.Error(w, "server misconfigured", http.StatusInternalServerError)
			return
		}
		var body struct {
			Credential string `json:"credential"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Credential == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		email, err := verifyGoogleToken(r, body.Credential, googleClientID)
		if err != nil {
			log.Printf("Google token verification failed: %v", err)
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		if email != allowedEmail {
			http.Error(w, "unauthorized", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": apiKey})
	}
}

type GeoLookup func(ip string) geoip.Location

func DeleteAll(rep repository.AttemptStoreInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := rep.DeleteAll(r.Context()); err != nil {
			log.Println("Error: ", err)
			http.Error(w, "Error deleting attempts", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func DeleteByID(rep repository.AttemptStoreInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			http.Error(w, "Invalid id", http.StatusBadRequest)
			return
		}
		if err := rep.DeleteByID(r.Context(), id); err != nil {
			log.Println("Error: ", err)
			http.Error(w, "Error deleting attempt", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func GetAttemptByID(rep repository.AttemptStoreInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil {
			http.Error(w, "Invalid id", http.StatusBadRequest)
			return
		}
		attempt, err := rep.GetByID(r.Context(), id)
		if err != nil {
			log.Println("Error getting attempt by id:", err)
			http.Error(w, "Attempt not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(attempt); err != nil {
			log.Println("Error encoding attempt:", err)
		}
	}
}

func GetAllAttempts(rep repository.AttemptStoreInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		attempts, err := rep.GetAll(r.Context())
		if err != nil {
			log.Println("Get All Attempts Error: ", err)
			http.Error(w, "Error retrieving attempts", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(attempts); err != nil {
			log.Println("Error encoding attempts:", err)
		}
	}
}

func InsertAttempt(rep repository.AttemptStoreInterface, lookup GeoLookup) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var attempt models.Attempt
		if err := json.NewDecoder(r.Body).Decode(&attempt); err != nil {
			log.Println("Error parsing request body: ", err)
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Strip port from address before GeoIP lookup
		host, _, err := net.SplitHostPort(attempt.Address)
		if err != nil {
			host = attempt.Address
		}
		loc := lookup(host)
		attempt.Country = loc.Country
		attempt.City = loc.City

		if err := rep.Insert(r.Context(), attempt); err != nil {
			log.Println("Error inserting attempt: ", err)
			http.Error(w, "Error inserting attempt", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}
