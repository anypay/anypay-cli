package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"time"
)

// Client is the API client for Anypay
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
	Verbose    bool
}

// NewClient creates a new API client
func NewClient(baseURL string, verbose bool) *Client {
	version := "dev" // Will be set by build
	return &Client{
		BaseURL: strings.TrimSuffix(baseURL, "/"),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		UserAgent: fmt.Sprintf("anypay/%s (%s; %s; go%s)", version, runtime.GOOS, runtime.GOARCH, runtime.Version()),
		Verbose:   verbose,
	}
}

// Do executes an HTTP request
func (c *Client) Do(method, path string, body interface{}, auth *AuthConfig) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonData)
	}

	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if auth != nil {
		if auth.BasicUsername != "" {
			req.SetBasicAuth(auth.BasicUsername, auth.BasicPassword)
		}
		if auth.BearerToken != "" {
			req.Header.Set("Authorization", "Bearer "+auth.BearerToken)
		}
	}

	if c.Verbose {
		fmt.Fprintf(io.Discard, "HTTP %s %s\n", method, url)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	if c.Verbose {
		fmt.Fprintf(io.Discard, "HTTP %d\n", resp.StatusCode)
	}

	return resp, nil
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	BasicUsername string
	BasicPassword string
	BearerToken   string
}

// ParseResponse parses a JSON response
func ParseResponse(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	return nil
}

// GetErrorMessage extracts error message from response
func GetErrorMessage(resp *http.Response) string {
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	var errResp map[string]interface{}
	if json.Unmarshal(body, &errResp) == nil {
		if msg, ok := errResp["error"].(string); ok {
			return msg
		}
		if msg, ok := errResp["message"].(string); ok {
			return msg
		}
	}

	if len(body) > 0 && len(body) < 200 {
		return string(body)
	}

	return fmt.Sprintf("HTTP %d", resp.StatusCode)
}
