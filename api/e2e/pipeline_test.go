//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

var baseURL = getEnv("E2E_BASE_URL", "http://localhost")
var apiKey = os.Getenv("API_SECRET_KEY")

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type attempt struct {
	ID        int       `json:"id"`
	Address   string    `json:"address"`
	Network   string    `json:"network"`
	Message   string    `json:"message"`
	Country   string    `json:"country"`
	City      string    `json:"city"`
	CreatedAt time.Time `json:"created_at"`
}

func TestHealthCheck(t *testing.T) {
	res, err := http.Get(baseURL + "/api/health")
	if err != nil {
		t.Fatalf("health check request failed: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("health = %d, want 200", res.StatusCode)
	}
}

func TestIngestAndRetrieve(t *testing.T) {
	if apiKey == "" {
		t.Skip("API_SECRET_KEY not set — skipping e2e test")
	}

	body, _ := json.Marshal(map[string]string{
		"address": "203.0.113.42:54321",
		"network": "tcp",
		"message": "SSH-2.0-e2e-test",
	})

	res, err := http.Post(baseURL+"/api/attempt", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("insert request failed: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("insert status = %d, want 201", res.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodGet, baseURL+"/api/attempts", nil)
	req.Header.Set("X-API-KEY", apiKey)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get all request failed: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get all status = %d, want 200", res.StatusCode)
	}

	var attempts []attempt
	if err := json.NewDecoder(res.Body).Decode(&attempts); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	var found *attempt
	for i := range attempts {
		if attempts[i].Message == "SSH-2.0-e2e-test" {
			found = &attempts[i]
			break
		}
	}
	if found == nil {
		t.Fatal("inserted attempt not found in response")
	}
	if found.Address != "203.0.113.42:54321" {
		t.Errorf("address = %q, want 203.0.113.42:54321", found.Address)
	}
	t.Logf("recorded: id=%d country=%q city=%q", found.ID, found.Country, found.City)

	req, _ = http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/attempt/%d", baseURL, found.ID), nil)
	req.Header.Set("X-API-KEY", apiKey)
	res, _ = http.DefaultClient.Do(req)
	res.Body.Close()
}

func TestUnauthorizedIsRejected(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, baseURL+"/api/attempts", nil)
	req.Header.Set("X-API-KEY", "not-the-right-key")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", res.StatusCode)
	}
}
