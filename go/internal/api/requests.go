package api

import (
	"encoding/json"
	"fmt"

	anypay "github.com/anypay/anypay-go"
)

// CreatePaymentRequest creates a payment request with an app token (POST /r).
// The body has one template entry with one output; options are sent as
// webhook_url, redirect_url and memo, the keys the server handler stores.
func (c *Client) CreatePaymentRequest(asset, chain, denomination, to, value, webhookURL, redirectURL, memo, apiKey string) (map[string]interface{}, error) {
	amount, err := anypay.ParseDecimal(value)
	if err != nil {
		return nil, fmt.Errorf("invalid amount %q: use a plain decimal such as 10 or 10.50", value)
	}

	params := anypay.CreatePaymentRequestParams{
		Template: []anypay.PaymentTemplate{{
			Currency: asset,
			Chain:    chain,
			To: []anypay.PaymentTemplateOutput{{
				Address:  to,
				Amount:   amount,
				Currency: denomination,
			}},
		}},
	}
	if webhookURL != "" || redirectURL != "" || memo != "" {
		params.Options = &anypay.PaymentRequestOptions{
			WebhookURL:  webhookURL,
			RedirectURL: redirectURL,
			Memo:        memo,
		}
	}

	pr, err := c.sdk.With(anypay.WithAppToken(apiKey)).PaymentRequests.Create(ctx(), params)
	if err != nil {
		if statusCode(err) == 401 {
			return nil, fmt.Errorf("authentication failed")
		}
		return nil, fmt.Errorf("failed to create payment request: %s", errorMessage(err))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(pr.Raw, &result); err != nil {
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
