package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func jsonServer(t *testing.T, status int, body string, check func(r *http.Request)) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			check(r)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return s
}

func TestClient_ListPayments(t *testing.T) {
	s := jsonServer(t, 200, `{"payments":[{"txid":"abc","amount":1.5}]}`, func(r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/api/account/payments" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer jwt-1" {
			t.Errorf("Authorization = %q", got)
		}
	})
	payments, err := NewClient(s.URL, false).ListPayments("jwt-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(payments) != 1 || payments[0]["txid"] != "abc" || payments[0]["amount"] != 1.5 {
		t.Errorf("payments = %v", payments)
	}
}

func TestClient_ListEvents_KeepsAllFields(t *testing.T) {
	s := jsonServer(t, 200, `{"account_id":1,"events":[{"id":7,"type":"invoice.paid","createdAt":"2026-12-01T00:00:00.000Z","updatedAt":"2026-12-01T00:00:00.000Z","extra":"kept"}]}`, func(r *http.Request) {
		if r.URL.Path != "/v1/api/account/events" || r.Header.Get("Authorization") != "Bearer jwt-1" {
			t.Errorf("got %s auth %q", r.URL.Path, r.Header.Get("Authorization"))
		}
	})
	events, err := NewClient(s.URL, false).ListEvents("jwt-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0]["type"] != "invoice.paid" || events[0]["extra"] != "kept" {
		t.Errorf("events = %v", events)
	}
}

func TestClient_AccountErrors(t *testing.T) {
	tests := []struct {
		status int
		body   string
		want   string
	}{
		{401, `{"error":"Unauthorized"}`, "authentication failed"},
		{404, `{"statusCode":404,"error":"Not Found","message":"Not Found"}`, endpointUnavailable},
		{500, `{"statusCode":500,"error":"Internal Server Error","message":"An internal server error occurred"}`, "failed to list payments: Internal Server Error"},
		{502, ``, "failed to list payments: HTTP 502"},
		{503, `upstream down`, "failed to list payments: upstream down"},
	}
	for _, tt := range tests {
		s := jsonServer(t, tt.status, tt.body, nil)
		_, err := NewClient(s.URL, false).ListPayments("jwt-1")
		if err == nil || err.Error() != tt.want {
			t.Errorf("status %d: err = %v, want %q", tt.status, err, tt.want)
		}
	}
}

func TestClient_UserAgent(t *testing.T) {
	s := jsonServer(t, 200, `{"payments":[]}`, func(r *http.Request) {
		if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "anypay/dev (") {
			t.Errorf("User-Agent = %q", ua)
		}
	})
	if _, err := NewClient(s.URL+"/", false).ListPayments("jwt-1"); err != nil {
		t.Fatal(err)
	}
}
