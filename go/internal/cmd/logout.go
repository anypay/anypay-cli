package cmd

import (
	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove local access tokens",
	Long:  "Removes stored credentials from ~/.anypay/auth.json",
	RunE:  runLogout,
}

func runLogout(cmd *cobra.Command, args []string) error {
	configDir := config.GetConfigDir(cfg.ConfigDir)

	// Delete credentials file
	if err := config.DeleteCredentials(configDir); err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "delete_error")
		} else {
			ui.PrintMessage("Failed to delete credentials: %v", err)
		}
		return err
	}

	// Output
	if cfg.JSON {
		return ui.PrintJSON(map[string]bool{"success": true})
	}

	ui.PrintMessage("Cleared local anypay credentials successfully")
	return nil
}
