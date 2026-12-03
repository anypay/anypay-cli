package api

import (
	"io"
	"net/http"
	"testing"
)

// TestClient_CreatePaymentRequest_ExactBody pins the POST /r body: template as
// an array, amount as a decimal string, options as webhook_url/redirect_url/memo
// (the keys the server handler stores).
func TestClient_CreatePaymentRequest_ExactBody(t *testing.T) {
	var got []byte
	s := jsonServer(t, 200, `{"id":1,"app_id":2,"template":[{"currency":"BSV"}],"invoice_uid":"inv-9","uri":"pay:?r=x","status":"unpaid","options":{"webhook_url":"https://h"}}`, func(r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/r" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if user, pass, ok := r.BasicAuth(); !ok || user != "app-key" || pass != "" {
			t.Errorf("Basic auth = %q:%q", user, pass)
		}
		got, _ = io.ReadAll(r.Body)
	})
	res, err := NewClient(s.URL, false).CreatePaymentRequest("BSV", "BSV", "USD", "1Addr", "5.00", "https://h", "https://r", "hi", "app-key")
	if err != nil {
		t.Fatal(err)
	}
	// Key order follows anypay-go's CreatePaymentRequestParams structs.
	want := `{"template":[{"currency":"BSV","chain":"BSV","to":[{"address":"1Addr","amount":"5.00","currency":"USD"}]}],"options":{"webhook_url":"https://h","redirect_url":"https://r","memo":"hi"}}`
	if string(got) != want {
		t.Errorf("body mismatch\n got: %s\nwant: %s", got, want)
	}
	if res["uid"] != "inv-9" || res["webhook_url"] != "https://h" {
		t.Errorf("result = %v", res)
	}
}

func TestClient_CreatePaymentRequest_Unauthorized(t *testing.T) {
	s := jsonServer(t, 401, `{"error":"Unauthorized"}`, nil)
	_, err := NewClient(s.URL, false).CreatePaymentRequest("BSV", "BSV", "USD", "1Addr", "5", "", "", "", "bad")
	if err == nil || err.Error() != "authentication failed" {
		t.Errorf("err = %v", err)
	}
}

func TestClient_CreatePaymentRequest_InvalidAmount(t *testing.T) {
	calls := 0
	s := jsonServer(t, 200, `{}`, func(*http.Request) { calls++ })
	if _, err := NewClient(s.URL, false).CreatePaymentRequest("BSV", "BSV", "USD", "1Addr", "five", "", "", "", "k"); err == nil {
		t.Fatal("expected an error")
	}
	if calls != 0 {
		t.Errorf("request sent for an invalid amount")
	}
}
