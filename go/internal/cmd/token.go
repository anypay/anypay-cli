package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var tokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Print the current access token",
	Long:  "Print the current access token from stored credentials",
	RunE:  runToken,
}

var (
	tokenKind    string
	tokenRefresh bool
)

func init() {
	tokenCmd.Flags().StringVar(&tokenKind, "kind", "jwt", "Token kind: jwt or uid")
	tokenCmd.Flags().BoolVar(&tokenRefresh, "refresh", false, "Refresh token (use 'anypay login' instead)")
}

func runToken(cmd *cobra.Command, args []string) error {
	if tokenRefresh {
		if cfg.JSON {
			ui.PrintError("use 'anypay login' to refresh tokens", "usage_error")
		} else {
			ui.PrintMessage("To refresh your token, run: anypay login")
		}
		os.Exit(1)
	}

	configDir := config.GetConfigDir(cfg.ConfigDir)
	creds, err := config.LoadCredentials(configDir)
	if err != nil || creds == nil || creds.AccessToken == nil {
		if cfg.JSON {
			ui.PrintError("not logged in; run: anypay login", "auth_error")
		} else {
			ui.PrintMessage("Not logged in. Run: anypay login")
		}
		os.Exit(2)
	}

	var token string
	if tokenKind == "uid" {
		token = creds.AccessToken.UID
	} else {
		token = creds.AccessToken.JWT
	}

	if cfg.JSON {
		return ui.PrintJSON(map[string]string{
			"token": token,
			"kind":  tokenKind,
		})
	}

	ui.PrintMessage(token)
	return nil
}
