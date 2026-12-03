package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_CreateInvoice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/invoices" {
			t.Errorf("Expected /invoices, got %s", r.URL.Path)
		}

		user, pass, ok := r.BasicAuth()
		if !ok || user != "test-uid" || pass != "" {
			t.Errorf("Expected Basic auth test-uid:(empty)")
		}

		// Server validator (anypay/anypay src/server/v0/plugins/merchant_app.ts POST /invoices)
		// requires "amount" (Joi schema), not "value"
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["amount"] != "100" {
			t.Errorf("Expected amount 100, got %v", body["amount"])
		}
		if body["webhook_url"] != "https://example.com/hook" {
			t.Errorf("Expected webhook_url")
		}
		if body["redirect_url"] != "https://example.com/redirect" {
			t.Errorf("Expected redirect_url")
		}
		if body["memo"] != "test memo" {
			t.Errorf("Expected memo")
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"invoice": map[string]interface{}{
				"uid": "inv-123",
				"uri": "bitcoin:test",
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, false)
	req := &CreateInvoiceRequest{
		Amount:      "100",
		WebhookURL:  "https://example.com/hook",
		RedirectURL: "https://example.com/redirect",
		Memo:        "test memo",
	}

	invoice, err := client.CreateInvoice(req, "test-uid")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if invoice["uid"] != "inv-123" {
		t.Errorf("Expected uid inv-123, got %v", invoice["uid"])
	}
}

// TestClient_CreateInvoice_ExactBody pins the exact JSON sent to POST /invoices.
//
// The server validator (anypay/anypay src/server/v0/plugins/merchant_app.ts,
// POST /invoices, Joi schema) accepts these keys: "amount" (required),
// "webhook_url", "redirect_url", "memo". It does not accept "value".
// The body is encoded by anypay-go's CreateInvoiceParams, so keys follow that
// struct's field order and the body is byte-for-byte deterministic.
func TestClient_CreateInvoice_ExactBody(t *testing.T) {
	tests := []struct {
		name string
		req  *CreateInvoiceRequest
		want string
	}{
		{
			name: "amount only",
			req:  &CreateInvoiceRequest{Amount: "100"},
			want: `{"amount":"100"}`,
		},
		{
			name: "all fields",
			req: &CreateInvoiceRequest{
				Amount:      "52.00",
				WebhookURL:  "https://example.com/hook",
				RedirectURL: "https://example.com/redirect",
				Memo:        "test memo",
			},
			want: `{"amount":"52.00","redirect_url":"https://example.com/redirect","webhook_url":"https://example.com/hook","memo":"test memo"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []byte
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if ct := r.Header.Get("Content-Type"); ct != "application/json" {
					t.Errorf("Expected Content-Type application/json, got %q", ct)
				}
				b, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatalf("read body: %v", err)
				}
				got = b
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]interface{}{"invoice": map[string]interface{}{"uid": "inv-1"}})
			}))
			defer server.Close()

			if _, err := NewClient(server.URL, false).CreateInvoice(tt.req, "test-uid"); err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("request body mismatch\n got: %s\nwant: %s", got, tt.want)
			}
		})
	}
}

func TestClient_CancelInvoice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/invoices/inv-123" {
			t.Errorf("Expected /invoices/inv-123, got %s", r.URL.Path)
		}

		user, pass, ok := r.BasicAuth()
		if !ok || user != "test-uid" || pass != "" {
			t.Errorf("Expected Basic auth test-uid:(empty)")
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"invoice": map[string]interface{}{
				"uid":    "inv-123",
				"status": "cancelled",
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, false)
	invoice, err := client.CancelInvoice("inv-123", "test-uid")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if invoice["uid"] != "inv-123" {
		t.Errorf("Expected uid inv-123, got %v", invoice["uid"])
	}
	if invoice["status"] != "cancelled" {
		t.Errorf("Expected status cancelled, got %v", invoice["status"])
	}
}

func TestClient_CancelInvoice_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
	}))
	defer server.Close()

	client := NewClient(server.URL, false)
	_, err := client.CancelInvoice("inv-999", "test-uid")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if err.Error() != "invoice not found" {
		t.Errorf("Expected 'invoice not found', got %v", err)
	}
}

// The spec documents the cancel answer as the flat record, not wrapped in
// "invoice". Both shapes print the record.
func TestClient_CancelInvoice_FlatBody(t *testing.T) {
	s := jsonServer(t, 200, `{"uid":"inv-123","account_id":1,"status":"cancelled"}`, nil)
	invoice, err := NewClient(s.URL, false).CancelInvoice("inv-123", "test-uid")
	if err != nil {
		t.Fatal(err)
	}
	if invoice["uid"] != "inv-123" || invoice["status"] != "cancelled" {
		t.Errorf("invoice = %v", invoice)
	}
}

func TestClient_CreateInvoice_InvalidAmount(t *testing.T) {
	calls := 0
	s := jsonServer(t, 200, `{}`, func(*http.Request) { calls++ })
	_, err := NewClient(s.URL, false).CreateInvoice(&CreateInvoiceRequest{Amount: "1e3"}, "test-uid")
	if err == nil {
		t.Fatal("expected an error")
	}
	if calls != 0 {
		t.Errorf("request sent for an invalid amount")
	}
}

func TestClient_CreateInvoice_ServerError(t *testing.T) {
	s := jsonServer(t, 400, `{"statusCode":400,"error":"Bad Request","message":"\"amount\" is required"}`, nil)
	_, err := NewClient(s.URL, false).CreateInvoice(&CreateInvoiceRequest{Amount: "1"}, "test-uid")
	if err == nil || err.Error() != "failed to create invoice: Bad Request" {
		t.Errorf("err = %v", err)
	}
}
