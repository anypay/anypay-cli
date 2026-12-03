package api

import (
	"encoding/json"
	"errors"
	"fmt"

	anypay "github.com/anypay/anypay-go"
)

const endpointUnavailable = "endpoint not available on this server (was: api.anypayinc.com)"

// ListPayments lists account payments (GET /v1/api/account/payments, JWT).
func (c *Client) ListPayments(jwt string) ([]map[string]interface{}, error) {
	raw, err := c.sdk.With(anypay.WithJWT(jwt)).Account.Payments(ctx(), anypay.PageParams{})
	if err != nil {
		return nil, accountError("payments", err)
	}
	var result struct {
		Payments []map[string]interface{} `json:"payments"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return result.Payments, nil
}

// ListEvents lists account events (GET /v1/api/account/events, JWT).
func (c *Client) ListEvents(jwt string) ([]map[string]interface{}, error) {
	events, err := c.sdk.With(anypay.WithJWT(jwt)).Events.ListForAccount(ctx())
	if err != nil {
		return nil, accountError("events", err)
	}
	out := make([]map[string]interface{}, 0, len(events))
	for _, e := range events {
		m, err := toMap(e.Raw)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func accountError(what string, err error) error {
	switch statusCode(err) {
	case 401:
		return fmt.Errorf("authentication failed")
	case 404:
		return errors.New(endpointUnavailable)
	}
	return fmt.Errorf("failed to list %s: %s", what, errorMessage(err))
}
