package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSanitizeMessage(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{"no special characters", []byte("hello world"), "hello world"},
		{"carriage return and newline replaced", []byte("hello\rworld\n"), "hello_world_"},
		{"empty input", []byte(""), ""},
		{"only control chars", []byte("\r\n"), "__"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeMessage(tt.input)
			fmt.Println(got)
			if got != tt.expected {
				t.Errorf("sanitizeMessage(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestSendAttempt(t *testing.T) {
	var received Attempt

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("failed to decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	attempt := Attempt{
		Address:  "192.168.1.1:54321",
		Network:  "tcp",
		Protocol: "ssh",
		Message:  "SSH-2.0-libssh",
	}

	if err := sendAttempt(server.URL, attempt.Address, attempt.Network, attempt.Protocol, attempt.Message); err != nil {
		t.Fatalf("sendAttempt returned unexpected error: %v", err)
	}

	if received.Address != attempt.Address {
		t.Errorf("address = %q, want %q", received.Address, attempt.Address)
	}
	if received.Network != attempt.Network {
		t.Errorf("network = %q, want %q", received.Network, attempt.Network)
	}
	if received.Message != attempt.Message {
		t.Errorf("message = %q, want %q", received.Message, attempt.Message)
	}
}

func TestSendAttemptServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	// sendAttempt only checks for transport errors, not HTTP status codes.
	// A 500 from the server still returns nil — this test documents that behaviour.
	err := sendAttempt(server.URL, "1.2.3.4", "tcp", "ssh", "test")
	if err != nil {
		t.Errorf("unexpected error on 500 response: %v", err)
	}
}
