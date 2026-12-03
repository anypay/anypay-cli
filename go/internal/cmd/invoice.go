package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/api"
	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var invoiceCmd = &cobra.Command{
	Use:   "invoice",
	Short: "Invoice commands",
	Long:  "Create and manage invoices",
}

var invoiceCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an invoice to collect a payment",
	Long:  "Create an invoice on the authenticated account",
	RunE:  runInvoiceCreate,
}

var invoiceCancelCmd = &cobra.Command{
	Use:   "cancel",
	Short: "Cancel an invoice",
	Long:  "Cancel an invoice by UID",
	RunE:  runInvoiceCancel,
}

var (
	invoiceAmount      string
	invoiceWebhookURL  string
	invoiceRedirectURL string
	invoiceMemo        string
	invoiceCancelUID   string
)

func init() {
	invoiceCmd.AddCommand(invoiceCreateCmd)
	invoiceCmd.AddCommand(invoiceCancelCmd)

	invoiceCreateCmd.Flags().StringVar(&invoiceAmount, "amount", "", "Amount to collect (required)")
	// --value is the old name for --amount. It still works but prints a
	// deprecation warning on stderr and is hidden from help.
	invoiceCreateCmd.Flags().StringVarP(&invoiceAmount, "value", "v", "", "Deprecated alias for --amount")
	invoiceCreateCmd.Flags().MarkDeprecated("value", "use --amount instead")
	invoiceCreateCmd.Flags().StringVarP(&invoiceWebhookURL, "webhook-url", "w", "", "URL to receive invoice update webhooks")
	invoiceCreateCmd.Flags().StringVarP(&invoiceRedirectURL, "redirect-url", "r", "", "URL to redirect the payer after web checkout")
	invoiceCreateCmd.Flags().StringVarP(&invoiceMemo, "memo", "m", "", "Memo displayed in supported wallets")
	invoiceCreateCmd.MarkFlagsOneRequired("amount", "value")
	invoiceCreateCmd.MarkFlagsMutuallyExclusive("amount", "value")

	invoiceCancelCmd.Flags().StringVarP(&invoiceCancelUID, "uid", "u", "", "Invoice UID to cancel (required)")
	invoiceCancelCmd.MarkFlagRequired("uid")
}

func runInvoiceCreate(cmd *cobra.Command, args []string) error {
	configDir := config.GetConfigDir(cfg.ConfigDir)
	creds, err := config.LoadCredentials(configDir)
	if err != nil {
		if cfg.JSON {
			ui.PrintError("Failed to load credentials: "+err.Error(), "config_error")
		} else {
			ui.PrintMessage("Failed to load credentials: %v", err)
		}
		os.Exit(1)
	}

	uid, err := config.GetToken(cfg, creds, false)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "auth_error")
		} else {
			ui.PrintMessage(err.Error())
		}
		os.Exit(2)
	}

	client := api.NewClient(cfg.APIBase, cfg.Verbose)

	req := &api.CreateInvoiceRequest{
		Amount:      invoiceAmount,
		WebhookURL:  invoiceWebhookURL,
		RedirectURL: invoiceRedirectURL,
		Memo:        invoiceMemo,
	}

	if !cfg.JSON {
		ui.PrintMessage("Creating new invoice...")
	}

	invoice, err := client.CreateInvoice(req, uid)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "api_error")
		} else {
			ui.PrintMessage("Failed to create invoice: %v", err)
		}
		os.Exit(3)
	}

	if cfg.JSON {
		return ui.PrintJSON(invoice)
	}

	ui.PrintTable(invoice)
	return nil
}

func runInvoiceCancel(cmd *cobra.Command, args []string) error {
	configDir := config.GetConfigDir(cfg.ConfigDir)
	creds, err := config.LoadCredentials(configDir)
	if err != nil {
		if cfg.JSON {
			ui.PrintError("Failed to load credentials: "+err.Error(), "config_error")
		} else {
			ui.PrintMessage("Failed to load credentials: %v", err)
		}
		os.Exit(1)
	}

	uid, err := config.GetToken(cfg, creds, false)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "auth_error")
		} else {
			ui.PrintMessage(err.Error())
		}
		os.Exit(2)
	}

	client := api.NewClient(cfg.APIBase, cfg.Verbose)

	if !cfg.JSON {
		ui.PrintMessage("Cancelling invoice...")
	}

	invoice, err := client.CancelInvoice(invoiceCancelUID, uid)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "api_error")
		} else {
			ui.PrintMessage("Failed to cancel invoice: %v", err)
		}
		// 404 should exit 5
		if err.Error() == "invoice not found" {
			os.Exit(5)
		}
		os.Exit(3)
	}

	if cfg.JSON {
		return ui.PrintJSON(invoice)
	}

	ui.PrintMessage("Invoice Cancelled")
	return nil
}
