package api

import (
	"fmt"
)

// AccessTokenResponse represents the POST /access_tokens response
type AccessTokenResponse struct {
	Email     string `json:"email"`
	AccountID int    `json:"account_id"`
	UID       string `json:"uid"`
}

// LoginResponse represents the POST /v1/api/account/login response
type LoginResponse struct {
	AccessToken string `json:"accessToken"`
}

// CreateAccessToken calls POST /access_tokens
func (c *Client) CreateAccessToken(email, password string) (*AccessTokenResponse, error) {
	auth := &AuthConfig{
		BasicUsername: email,
		BasicPassword: password,
	}

	resp, err := c.Do("POST", "/access_tokens", map[string]interface{}{}, auth)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("invalid email or password")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to create access token: %s", GetErrorMessage(resp))
	}

	var result AccessTokenResponse
	if err := ParseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// AccountLogin calls POST /v1/api/account/login
func (c *Client) AccountLogin(email, password string) (*LoginResponse, error) {
	body := map[string]string{
		"email":    email,
		"password": password,
	}

	resp, err := c.Do("POST", "/v1/api/account/login", body, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("invalid email or password")
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("failed to login: %s", GetErrorMessage(resp))
	}

	var result LoginResponse
	if err := ParseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
