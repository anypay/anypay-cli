// Package api adapts the Anypay Go client library (github.com/anypay/anypay-go)
// to what the CLI commands need: the same method names, result shapes, error
// messages and exit-code signals the commands used before the library existed.
// HTTP, authentication and encoding are done by the library.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"

	anypay "github.com/anypay/anypay-go"
)

// Version is the CLI version sent in the User-Agent. It is "dev" unless set
// at build time.
var Version = "dev"

// Client is the CLI's API client. It wraps an *anypay.Client.
type Client struct {
	sdk     *anypay.Client
	Verbose bool
}

// NewClient creates a client for baseURL (for example https://api.anypayx.com).
func NewClient(baseURL string, verbose bool) *Client {
	ua := fmt.Sprintf("anypay/%s (%s; %s; go%s)", Version, runtime.GOOS, runtime.GOARCH, runtime.Version())
	return &Client{
		sdk: anypay.New(
			anypay.WithBaseURL(strings.TrimSuffix(baseURL, "/")),
			anypay.WithUserAgent(ua),
		),
		Verbose: verbose,
	}
}

// statusCode returns the HTTP status of an API error, or 0 for any other
// error. A request the library refused to send for lack of credentials counts
// as 401, which is what the server answered before the library checked.
func statusCode(err error) int {
	var ae *anypay.APIError
	if errors.As(err, &ae) {
		return ae.StatusCode
	}
	if errors.Is(err, anypay.ErrNoCredentials) {
		return 401
	}
	return 0
}

// errorMessage gives the message the CLI has always printed for a failed
// call: the body's "error" field, else its "message" field, else a short raw
// body, else "HTTP <status>". Errors without a response print as they are.
func errorMessage(err error) string {
	var ae *anypay.APIError
	if !errors.As(err, &ae) {
		return err.Error()
	}
	var body map[string]interface{}
	if json.Unmarshal(ae.Body, &body) == nil {
		if msg, ok := body["error"].(string); ok {
			return msg
		}
		if msg, ok := body["message"].(string); ok {
			return msg
		}
	}
	if len(ae.Body) > 0 && len(ae.Body) < 200 {
		return string(ae.Body)
	}
	return fmt.Sprintf("HTTP %d", ae.StatusCode)
}

// toMap decodes a raw JSON object for printing. A null or empty body gives nil.
func toMap(raw json.RawMessage) (map[string]interface{}, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return m, nil
}

func ctx() context.Context { return context.Background() }
