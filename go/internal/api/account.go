package api

import (
	"fmt"
)

// PaymentsResponse represents the GET /v1/api/account/payments response
type PaymentsResponse struct {
	Payments []map[string]interface{} `json:"payments"`
}

// EventsResponse represents the GET /v1/api/account/events response
type EventsResponse struct {
	Events []map[string]interface{} `json:"events"`
}

// ListPayments lists account payments
func (c *Client) ListPayments(jwt string) ([]map[string]interface{}, error) {
	auth := &AuthConfig{
		BearerToken: jwt,
	}

	resp, err := c.Do("GET", "/v1/api/account/payments", nil, auth)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("authentication failed")
	}

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("endpoint not available on this server (was: api.anypayinc.com)")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to list payments: %s", GetErrorMessage(resp))
	}

	var result PaymentsResponse
	if err := ParseResponse(resp, &result); err != nil {
		return nil, err
	}

	return result.Payments, nil
}

// ListEvents lists account events
func (c *Client) ListEvents(jwt string) ([]map[string]interface{}, error) {
	auth := &AuthConfig{
		BearerToken: jwt,
	}

	resp, err := c.Do("GET", "/v1/api/account/events", nil, auth)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("authentication failed")
	}

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("endpoint not available on this server (was: api.anypayinc.com)")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to list events: %s", GetErrorMessage(resp))
	}

	var result EventsResponse
	if err := ParseResponse(resp, &result); err != nil {
		return nil, err
	}

	return result.Events, nil
}
