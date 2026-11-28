package api

import (
	"fmt"
)

// PaymentRequestTemplate represents the payment request template
type PaymentRequestTemplate struct {
	Currency string                   `json:"currency"`
	Chain    string                   `json:"chain"`
	To       []map[string]interface{} `json:"to"`
}

// PaymentRequestOptions represents the payment request options
type PaymentRequestOptions struct {
	WebhookURL  string `json:"webhook_url,omitempty"`
	RedirectURL string `json:"redirect_url,omitempty"`
	Memo        string `json:"memo,omitempty"`
}

// CreatePaymentRequest creates a payment request
func (c *Client) CreatePaymentRequest(asset, chain, denomination, to, value, webhookURL, redirectURL, memo, apiKey string) (map[string]interface{}, error) {
	template := []map[string]interface{}{
		{
			"currency": asset,
			"chain":    chain,
			"to": []map[string]interface{}{
				{
					"address":  to,
					"amount":   value,
					"currency": denomination,
				},
			},
		},
	}

	body := map[string]interface{}{
		"template": template,
	}

	options := make(map[string]interface{})
	if webhookURL != "" {
		options["webhook_url"] = webhookURL
	}
	if redirectURL != "" {
		options["redirect_url"] = redirectURL
	}
	if memo != "" {
		options["memo"] = memo
	}

	if len(options) > 0 {
		body["options"] = options
	}

	auth := &AuthConfig{
		BasicUsername: apiKey,
		BasicPassword: "",
	}

	resp, err := c.Do("POST", "/r", body, auth)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("authentication failed")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to create payment request: %s", GetErrorMessage(resp))
	}

	var result map[string]interface{}
	if err := ParseResponse(resp, &result); err != nil {
		return nil, err
	}

	// SDK behavior: set uid from invoice_uid
	if invoiceUID, ok := result["invoice_uid"].(string); ok {
		result["uid"] = invoiceUID
	}

	// Merge options into result
	if opts, ok := result["options"].(map[string]interface{}); ok {
		for k, v := range opts {
			result[k] = v
		}
	}

	return result, nil
}
