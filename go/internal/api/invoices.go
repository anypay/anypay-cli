package api

import (
	"encoding/json"
	"fmt"

	anypay "github.com/anypay/anypay-go"
)

// CreateInvoiceRequest is what `anypay invoice create` sends.
type CreateInvoiceRequest struct {
	// Amount is a decimal string such as "52.00". It is sent as given.
	Amount      string
	WebhookURL  string
	RedirectURL string
	Memo        string
}

// CreateInvoice creates an invoice with the account access token
// (POST /invoices) and returns the invoice object as the server sent it.
func (c *Client) CreateInvoice(req *CreateInvoiceRequest, uid string) (map[string]interface{}, error) {
	amount, err := anypay.ParseDecimal(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("invalid amount %q: use a plain decimal such as 10 or 10.50", req.Amount)
	}
	inv, err := c.sdk.With(anypay.WithAccessToken(uid)).Invoices.CreateLegacy(ctx(), anypay.CreateInvoiceParams{
		Amount:      amount,
		WebhookURL:  req.WebhookURL,
		RedirectURL: req.RedirectURL,
		Memo:        req.Memo,
	})
	if err != nil {
		if statusCode(err) == 401 {
			return nil, fmt.Errorf("authentication failed")
		}
		return nil, fmt.Errorf("failed to create invoice: %s", errorMessage(err))
	}
	return toMap(inv.Raw)
}

// CancelInvoice cancels an invoice (DELETE /invoices/{uid}). The server
// answers with the cancelled record; if it is wrapped in "invoice", the inner
// object is returned.
func (c *Client) CancelInvoice(invoiceUID, authUID string) (map[string]interface{}, error) {
	res, err := c.sdk.With(anypay.WithAccessToken(authUID)).Invoices.Cancel(ctx(), invoiceUID)
	if err != nil {
		switch statusCode(err) {
		case 401:
			return nil, fmt.Errorf("authentication failed")
		case 404:
			return nil, fmt.Errorf("invoice not found")
		}
		return nil, fmt.Errorf("failed to cancel invoice: %s", errorMessage(err))
	}
	var envelope struct {
		Invoice json.RawMessage `json:"invoice"`
	}
	if json.Unmarshal(res.Raw, &envelope) == nil && len(envelope.Invoice) > 0 && envelope.Invoice[0] == '{' {
		return toMap(envelope.Invoice)
	}
	return toMap(res.Raw)
}
