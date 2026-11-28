package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/api"
	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var paymentsCmd = &cobra.Command{
	Use:     "payments",
	Aliases: []string{"listpayments"},
	Short:   "List account payments",
	Long:    "List payments for the authenticated account (v1.0.0 endpoint, host updated to api.anypayx.com)",
	RunE:    runPayments,
}

var paymentsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List account payments",
	Long:  "List payments for the authenticated account",
	RunE:  runPayments,
}

func init() {
	paymentsCmd.AddCommand(paymentsListCmd)
}

func runPayments(cmd *cobra.Command, args []string) error {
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

	jwt := creds.AccessToken.JWT
	if cfg.AuthToken != "" {
		jwt = cfg.AuthToken
	}

	client := api.NewClient(cfg.APIBase, cfg.Verbose)

	payments, err := client.ListPayments(jwt)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "api_error")
		} else {
			ui.PrintMessage("Failed to list payments: %v", err)
		}
		// 404 means endpoint not available
		if err.Error() == "endpoint not available on this server (was: api.anypayinc.com)" {
			os.Exit(3)
		}
		os.Exit(3)
	}

	if cfg.JSON {
		return ui.PrintJSON(map[string]interface{}{
			"payments": payments,
		})
	}

	// Print simple table
	for _, payment := range payments {
		ui.PrintTable(payment)
		ui.PrintMessage("")
	}

	return nil
}
