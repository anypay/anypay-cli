package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadCredentials(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()

	creds := &Credentials{
		Email:     "test@example.com",
		AccountID: 123,
		AccessToken: &AccessToken{
			UID: "test-uid",
			JWT: "test-jwt",
		},
	}

	// Save
	if err := SaveCredentials(tmpDir, creds); err != nil {
		t.Fatalf("Failed to save credentials: %v", err)
	}

	// Check file permissions
	authPath := filepath.Join(tmpDir, "auth.json")
	info, err := os.Stat(authPath)
	if err != nil {
		t.Fatalf("Failed to stat file: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("Expected file mode 0600, got %o", info.Mode().Perm())
	}

	// Load
	loaded, err := LoadCredentials(tmpDir)
	if err != nil {
		t.Fatalf("Failed to load credentials: %v", err)
	}

	if loaded.Email != creds.Email {
		t.Errorf("Expected email %s, got %s", creds.Email, loaded.Email)
	}
	if loaded.AccountID != creds.AccountID {
		t.Errorf("Expected account_id %d, got %d", creds.AccountID, loaded.AccountID)
	}
	if loaded.AccessToken.UID != creds.AccessToken.UID {
		t.Errorf("Expected UID %s, got %s", creds.AccessToken.UID, loaded.AccessToken.UID)
	}
	if loaded.AccessToken.JWT != creds.AccessToken.JWT {
		t.Errorf("Expected JWT %s, got %s", creds.AccessToken.JWT, loaded.AccessToken.JWT)
	}
}

func TestLoadCredentials_NotExists(t *testing.T) {
	tmpDir := t.TempDir()

	creds, err := LoadCredentials(tmpDir)
	if err != nil {
		t.Fatalf("Expected nil error for missing file, got: %v", err)
	}
	if creds != nil {
		t.Errorf("Expected nil credentials, got %v", creds)
	}
}

func TestDeleteCredentials(t *testing.T) {
	tmpDir := t.TempDir()

	creds := &Credentials{
		Email:     "test@example.com",
		AccountID: 123,
		AccessToken: &AccessToken{
			UID: "test-uid",
			JWT: "test-jwt",
		},
	}

	// Save
	SaveCredentials(tmpDir, creds)

	// Delete
	if err := DeleteCredentials(tmpDir); err != nil {
		t.Fatalf("Failed to delete credentials: %v", err)
	}

	// Verify deleted
	authPath := filepath.Join(tmpDir, "auth.json")
	if _, err := os.Stat(authPath); !os.IsNotExist(err) {
		t.Errorf("Expected file to be deleted")
	}
}

func TestDeleteCredentials_NotExists(t *testing.T) {
	tmpDir := t.TempDir()

	// Should not error if file doesn't exist
	if err := DeleteCredentials(tmpDir); err != nil {
		t.Errorf("Expected no error when deleting non-existent file, got: %v", err)
	}
}

func TestLoadCredentials_LegacyFormat(t *testing.T) {
	tmpDir := t.TempDir()
	authPath := filepath.Join(tmpDir, "auth.json")

	// Write legacy format with top-level jwt
	legacyJSON := `{"jwt": "legacy-jwt-token"}`
	if err := os.WriteFile(authPath, []byte(legacyJSON), 0600); err != nil {
		t.Fatalf("Failed to write legacy format: %v", err)
	}

	// Load
	creds, err := LoadCredentials(tmpDir)
	if err != nil {
		t.Fatalf("Failed to load legacy credentials: %v", err)
	}

	if creds.JWT != "legacy-jwt-token" {
		t.Errorf("Expected JWT legacy-jwt-token, got %s", creds.JWT)
	}
	if creds.AccessToken == nil || creds.AccessToken.JWT != "legacy-jwt-token" {
		t.Errorf("Expected AccessToken.JWT to be migrated")
	}
}
