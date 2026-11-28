package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/api"
	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with an Anypay server",
	Long:  "Authenticates with an Anypay server and saves your account access tokens to ~/.anypay/auth.json",
	RunE:  runLogin,
}

var (
	loginEmail    string
	loginPassword string
)

func init() {
	loginCmd.Flags().StringVarP(&loginEmail, "email", "e", "", "Account email address")
	loginCmd.Flags().StringVarP(&loginPassword, "password", "p", "", "Account password")
}

func runLogin(cmd *cobra.Command, args []string) error {
	configDir := config.GetConfigDir(cfg.ConfigDir)

	// Prompt for email if not provided
	if loginEmail == "" {
		email, err := ui.PromptVisible("What is your anypay account email address?")
		if err != nil {
			return err
		}
		loginEmail = email
	}

	// Check if already signed in
	existingCreds, _ := config.LoadCredentials(configDir)
	if existingCreds != nil && existingCreds.Email == loginEmail {
		if cfg.JSON {
			return ui.PrintJSON(map[string]interface{}{
				"email":             existingCreds.Email,
				"already_signed_in": true,
			})
		}
		ui.PrintMessage("Already signed in as %s", existingCreds.Email)
		return nil
	}

	// Prompt for password if not provided
	if loginPassword == "" {
		password, err := ui.PromptHidden("What is your password? (hidden)")
		if err != nil {
			return err
		}
		loginPassword = password
	}

	// Create API client
	client := api.NewClient(cfg.APIBase, cfg.Verbose)

	// Call POST /access_tokens
	accessTokenResp, err := client.CreateAccessToken(loginEmail, loginPassword)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "auth_error")
		} else {
			ui.PrintMessage("Invalid Email or Password")
		}
		os.Exit(2)
	}

	// Call POST /v1/api/account/login
	loginResp, err := client.AccountLogin(loginEmail, loginPassword)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "auth_error")
		} else {
			ui.PrintMessage("Invalid Email or Password")
		}
		os.Exit(2)
	}

	// Build credentials
	creds := &config.Credentials{
		Email:     accessTokenResp.Email,
		AccountID: accessTokenResp.AccountID,
		AccessToken: &config.AccessToken{
			UID: accessTokenResp.UID,
			JWT: loginResp.AccessToken,
		},
	}

	// Save credentials
	if err := config.SaveCredentials(configDir, creds); err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "save_error")
		} else {
			ui.PrintMessage("Failed to save credentials: %v", err)
		}
		os.Exit(1)
	}

	// Output
	if cfg.JSON {
		return ui.PrintJSON(creds)
	}

	ui.PrintMessage("Signed in to Anypay as %s", creds.Email)
	return nil
}
