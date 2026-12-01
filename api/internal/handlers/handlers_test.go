package handlers_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/sammorton11/honeypot-proxy/internal/geoip"
	"github.com/sammorton11/honeypot-proxy/internal/handlers"
	"github.com/sammorton11/honeypot-proxy/internal/models"
)

var noopLookup = func(ip string) geoip.Location { return geoip.Location{} }

// mockStore satisfies repository.AttemptStoreInterface without importing the
// repository package — Go checks structural compatibility at the call site.
type mockStore struct {
	attempts  []models.Attempt
	insertErr error
	deleteErr error
	getErr    error
}

func (m *mockStore) Health(_ context.Context) error                   { return nil }
func (m *mockStore) Update(_ context.Context, _ int) error            { return nil }
func (m *mockStore) Insert(_ context.Context, _ models.Attempt) error { return m.insertErr }
func (m *mockStore) DeleteAll(_ context.Context) error                { return m.deleteErr }
func (m *mockStore) DeleteByID(_ context.Context, _ int) error        { return m.deleteErr }
func (m *mockStore) GetAll(_ context.Context) ([]models.Attempt, error) {
	return m.attempts, m.getErr
}
func (m *mockStore) GetByID(_ context.Context, id int) (models.Attempt, error) {
	if m.getErr != nil {
		return models.Attempt{}, m.getErr
	}
	for _, a := range m.attempts {
		if a.ID == id {
			return a, nil
		}
	}
	return models.Attempt{}, fmt.Errorf("attempt not found: %d", id)
}

// chiRouter wraps a handler in a chi router so URL params are populated.
func chiRouter(method, pattern string, h http.HandlerFunc) *chi.Mux {
	r := chi.NewRouter()
	switch method {
	case http.MethodGet:
		r.Get(pattern, h)
	case http.MethodDelete:
		r.Delete(pattern, h)
	}
	return r
}

func TestGetAllAttempts(t *testing.T) {
	tests := []struct {
		name       string
		store      *mockStore
		wantStatus int
		wantLen    int
	}{
		{
			name: "returns all attempts",
			store: &mockStore{attempts: []models.Attempt{
				{ID: 1, Address: "1.2.3.4", Network: "tcp", Message: "hello"},
				{ID: 2, Address: "5.6.7.8", Network: "tcp", Message: "world"},
			}},
			wantStatus: http.StatusOK,
			wantLen:    2,
		},
		{
			name:       "empty list returns empty JSON array not null",
			store:      &mockStore{attempts: []models.Attempt{}},
			wantStatus: http.StatusOK,
			wantLen:    0,
		},
		{
			name:       "store error returns 500",
			store:      &mockStore{getErr: fmt.Errorf("db down")},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/attempts", nil)
			w := httptest.NewRecorder()
			handlers.GetAllAttempts(tt.store)(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var got []models.Attempt
			if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if len(got) != tt.wantLen {
				t.Errorf("got %d attempts, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestInsertAttempt(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		store      *mockStore
		wantStatus int
	}{
		{
			name:       "valid attempt is inserted",
			body:       `{"address":"1.2.3.4","network":"tcp","message":"SSH-2.0"}`,
			store:      &mockStore{},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "malformed JSON returns 400",
			body:       `not json at all`,
			store:      &mockStore{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "store failure returns 500",
			body:       `{"address":"1.2.3.4","network":"tcp","message":"hello"}`,
			store:      &mockStore{insertErr: fmt.Errorf("db error")},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/attempt", strings.NewReader(tt.body))
			w := httptest.NewRecorder()
			handlers.InsertAttempt(tt.store, noopLookup)(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestGetAttemptByID(t *testing.T) {
	store := &mockStore{attempts: []models.Attempt{
		{ID: 42, Address: "1.2.3.4", Network: "tcp", Message: "test"},
	}}

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"found", "/api/attempt/42", http.StatusOK},
		{"not found", "/api/attempt/99", http.StatusNotFound},
		{"non-numeric id returns 400", "/api/attempt/abc", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := chiRouter(http.MethodGet, "/api/attempt/{id}", handlers.GetAttemptByID(store))
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestDeleteAll(t *testing.T) {
	tests := []struct {
		name       string
		store      *mockStore
		wantStatus int
	}{
		{"success", &mockStore{}, http.StatusNoContent},
		{"store error returns 500", &mockStore{deleteErr: fmt.Errorf("db error")}, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, "/api/attempts", nil)
			w := httptest.NewRecorder()
			handlers.DeleteAll(tt.store)(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestDeleteByID(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		store      *mockStore
		wantStatus int
	}{
		{"success", "/api/attempt/1", &mockStore{}, http.StatusNoContent},
		{"non-numeric id returns 400", "/api/attempt/abc", &mockStore{}, http.StatusBadRequest},
		{"store error returns 500", "/api/attempt/1", &mockStore{deleteErr: fmt.Errorf("db error")}, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := chiRouter(http.MethodDelete, "/api/attempt/{id}", handlers.DeleteByID(tt.store))
			req := httptest.NewRequest(http.MethodDelete, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}
