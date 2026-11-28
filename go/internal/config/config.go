package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Credentials represents the stored authentication credentials
type Credentials struct {
	Email       string       `json:"email"`
	AccountID   int          `json:"account_id"`
	AccessToken *AccessToken `json:"accessToken"`
	// Legacy v1 format support
	JWT string `json:"jwt,omitempty"`
}

// AccessToken represents the access token structure
type AccessToken struct {
	UID string `json:"uid"`
	JWT string `json:"jwt"`
}

// Config holds global configuration
type Config struct {
	ConfigDir     string
	APIBase       string
	WebsocketURL  string
	AuthToken     string
	JSON          bool
	Verbose       bool
}

// GetConfigDir returns the config directory path
func GetConfigDir(override string) string {
	if override != "" {
		return override
	}
	if envDir := os.Getenv("ANYPAY_CONFIG_DIR"); envDir != "" {
		return envDir
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ".anypay"
	}
	return filepath.Join(homeDir, ".anypay")
}

// LoadCredentials loads credentials from auth.json
func LoadCredentials(configDir string) (*Credentials, error) {
	authPath := filepath.Join(configDir, "auth.json")
	
	data, err := os.ReadFile(authPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // Not an error, just no credentials
		}
		return nil, fmt.Errorf("failed to read credentials: %w", err)
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("failed to parse credentials: %w", err)
	}

	// Handle legacy v1 format with top-level jwt field
	if creds.AccessToken == nil && creds.JWT != "" {
		creds.AccessToken = &AccessToken{JWT: creds.JWT}
	}

	return &creds, nil
}

// SaveCredentials saves credentials to auth.json with secure permissions
func SaveCredentials(configDir string, creds *Credentials) error {
	// Create directory with mode 0700
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	authPath := filepath.Join(configDir, "auth.json")
	
	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal credentials: %w", err)
	}

	// Write file with mode 0600
	if err := os.WriteFile(authPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write credentials: %w", err)
	}

	return nil
}

// DeleteCredentials removes the auth.json file
func DeleteCredentials(configDir string) error {
	authPath := filepath.Join(configDir, "auth.json")
	err := os.Remove(authPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete credentials: %w", err)
	}
	return nil
}

// GetToken returns the token to use for authentication
// Priority: auth_token flag > env var > credentials file
func GetToken(cfg *Config, creds *Credentials, requireBearer bool) (string, error) {
	// Check flag override
	if cfg.AuthToken != "" {
		return cfg.AuthToken, nil
	}

	// Check environment variable
	if envToken := os.Getenv("ANYPAY_AUTH_TOKEN"); envToken != "" {
		return envToken, nil
	}

	// Check credentials file
	if creds != nil && creds.AccessToken != nil {
		if requireBearer {
			return creds.AccessToken.JWT, nil
		}
		return creds.AccessToken.UID, nil
	}

	return "", fmt.Errorf("not logged in; run: anypay login")
}
