package api

import (
	"fmt"
)

// Invoice represents an invoice
type Invoice struct {
	UID            string                   `json:"uid"`
	URI            string                   `json:"uri,omitempty"`
	PaymentOptions []map[string]interface{} `json:"payment_options,omitempty"`
	// Pass through all other fields
	Extra map[string]interface{} `json:"-"`
}

// InvoiceEnvelope wraps an invoice response
type InvoiceEnvelope struct {
	Invoice map[string]interface{} `json:"invoice"`
}

// CreateInvoiceRequest represents the invoice creation request
type CreateInvoiceRequest struct {
	// Amount is sent as "amount", the key the server's POST /invoices Joi
	// validator requires (anypay/anypay src/server/v0/plugins/merchant_app.ts).
	Amount      string `json:"amount"`
	WebhookURL  string `json:"webhook_url,omitempty"`
	RedirectURL string `json:"redirect_url,omitempty"`
	Memo        string `json:"memo,omitempty"`
}

// CreateInvoice creates a new invoice
func (c *Client) CreateInvoice(req *CreateInvoiceRequest, uid string) (map[string]interface{}, error) {
	body := make(map[string]interface{})
	body["amount"] = req.Amount
	if req.WebhookURL != "" {
		body["webhook_url"] = req.WebhookURL
	}
	if req.RedirectURL != "" {
		body["redirect_url"] = req.RedirectURL
	}
	if req.Memo != "" {
		body["memo"] = req.Memo
	}

	auth := &AuthConfig{
		BasicUsername: uid,
		BasicPassword: "",
	}

	resp, err := c.Do("POST", "/invoices", body, auth)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("authentication failed")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to create invoice: %s", GetErrorMessage(resp))
	}

	var envelope InvoiceEnvelope
	if err := ParseResponse(resp, &envelope); err != nil {
		return nil, err
	}

	return envelope.Invoice, nil
}

// CancelInvoice cancels an invoice
func (c *Client) CancelInvoice(invoiceUID, authUID string) (map[string]interface{}, error) {
	auth := &AuthConfig{
		BasicUsername: authUID,
		BasicPassword: "",
	}

	path := fmt.Sprintf("/invoices/%s", invoiceUID)
	resp, err := c.Do("DELETE", path, nil, auth)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("authentication failed")
	}

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("invoice not found")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to cancel invoice: %s", GetErrorMessage(resp))
	}

	var envelope InvoiceEnvelope
	if err := ParseResponse(resp, &envelope); err != nil {
		return nil, err
	}

	return envelope.Invoice, nil
}
