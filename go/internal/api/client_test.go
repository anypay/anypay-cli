package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_CreateAccessToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/access_tokens" {
			t.Errorf("Expected /access_tokens, got %s", r.URL.Path)
		}

		user, pass, ok := r.BasicAuth()
		if !ok || user != "test@example.com" || pass != "password123" {
			t.Errorf("Expected Basic auth test@example.com:password123")
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"email":      "test@example.com",
			"account_id": 123,
			"uid":        "test-uid-123",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, false)
	resp, err := client.CreateAccessToken("test@example.com", "password123")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if resp.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", resp.Email)
	}
	if resp.AccountID != 123 {
		t.Errorf("Expected account_id 123, got %d", resp.AccountID)
	}
	if resp.UID != "test-uid-123" {
		t.Errorf("Expected uid test-uid-123, got %s", resp.UID)
	}
}

func TestClient_CreateAccessToken_Unauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid credentials"})
	}))
	defer server.Close()

	client := NewClient(server.URL, false)
	_, err := client.CreateAccessToken("test@example.com", "wrong")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if err.Error() != "invalid email or password" {
		t.Errorf("Expected 'invalid email or password', got %v", err)
	}
}

func TestClient_AccountLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/api/account/login" {
			t.Errorf("Expected /v1/api/account/login, got %s", r.URL.Path)
		}

		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["email"] != "test@example.com" || body["password"] != "password123" {
			t.Errorf("Expected email/password in body")
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"accessToken": "jwt-token-abc123",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, false)
	resp, err := client.AccountLogin("test@example.com", "password123")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if resp.AccessToken != "jwt-token-abc123" {
		t.Errorf("Expected jwt-token-abc123, got %s", resp.AccessToken)
	}
}
