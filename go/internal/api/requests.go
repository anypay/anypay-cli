package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	anypay "github.com/anypay/anypay-go"
)

// CreatePaymentRequest creates a payment request with an app token (POST /r).
//
// The body is built here and sent through the library's raw Client.Do, not
// PaymentRequests.Create: the CLI has always sent the amount as a string and
// the options as webhook_url, redirect_url and memo. The server handler reads
// options.webhook_url and options.redirect_url (anypay-spec openapi
// x-anypay-compat on createPaymentRequest), while the library sends webhook
// and redirect, which the server accepts but does not store.
func (c *Client) CreatePaymentRequest(asset, chain, denomination, to, value, webhookURL, redirectURL, memo, apiKey string) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"template": []map[string]interface{}{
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
		},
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

	resp, err := c.sdk.With(anypay.WithAppToken(apiKey)).Do(ctx(), anypay.Request{
		Method: http.MethodPost,
		Path:   "/r",
		Auth:   anypay.AuthAppToken,
		Body:   body,
	})
	if err != nil {
		if statusCode(err) == 401 {
			return nil, fmt.Errorf("authentication failed")
		}
		return nil, fmt.Errorf("failed to create payment request: %s", errorMessage(err))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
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
