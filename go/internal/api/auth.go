package api

import (
	"fmt"

	anypay "github.com/anypay/anypay-go"
)

// AccessTokenResponse is the POST /access_tokens answer the CLI stores.
type AccessTokenResponse struct {
	Email     string `json:"email"`
	AccountID int    `json:"account_id"`
	UID       string `json:"uid"`
}

// LoginResponse is the POST /v1/api/account/login answer the CLI stores.
type LoginResponse struct {
	AccessToken string `json:"accessToken"`
}

// CreateAccessToken gets an account access token with email and password
// (POST /access_tokens).
func (c *Client) CreateAccessToken(email, password string) (*AccessTokenResponse, error) {
	tok, err := c.sdk.With(anypay.WithEmailPassword(email, password)).Account.CreateAccessToken(ctx())
	if err != nil {
		if statusCode(err) == 401 {
			return nil, fmt.Errorf("invalid email or password")
		}
		return nil, fmt.Errorf("failed to create access token: %s", errorMessage(err))
	}
	return &AccessTokenResponse{Email: tok.Email, AccountID: int(tok.AccountID), UID: tok.UID}, nil
}

// AccountLogin logs in and returns the JWT (POST /v1/api/account/login).
func (c *Client) AccountLogin(email, password string) (*LoginResponse, error) {
	res, err := c.sdk.Account.Login(ctx(), email, password)
	if err != nil {
		if statusCode(err) == 401 {
			return nil, fmt.Errorf("invalid email or password")
		}
		return nil, fmt.Errorf("failed to login: %s", errorMessage(err))
	}
	return &LoginResponse{AccessToken: res.AccessToken}, nil
}
