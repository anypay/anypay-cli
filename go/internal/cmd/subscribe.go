package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/anypay/anypay-cli/go/internal/api"
	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/anypay/anypay-cli/go/internal/ws"
	"github.com/spf13/cobra"
)

var subscribeCmd = &cobra.Command{
	Use:   "subscribe",
	Short: "Subscribe to real-time event streams",
	Long:  "Subscribe to invoice and account event streams via websockets",
}

var subscribeAppCmd = &cobra.Command{
	Use:   "app",
	Short: "Subscribe to app/account event stream",
	Long:  "Subscribe to the event stream for an Anypay app and print each event as JSON",
	RunE:  runSubscribeApp,
}

var subscribeInvoiceCmd = &cobra.Command{
	Use:   "invoice",
	Short: "Subscribe to invoice events or create an invoice",
	Long: `Subscribe to a specific invoice's events (--uid) or create an invoice (deprecated).

Use --uid to subscribe to an existing invoice's real-time events.
Using --value without --uid creates an invoice (deprecated; use 'anypay invoice create' instead).`,
	RunE: runSubscribeInvoice,
}

var (
	subscribeAuthToken     string
	subscribeWebsocketURL  string
	subscribeInvoiceUID    string
	subscribeInvoiceValue  string
	subscribeWebhookURL    string
	subscribeRedirectURL   string
	subscribeMemo          string
)

func init() {
	subscribeCmd.AddCommand(subscribeAppCmd)
	subscribeCmd.AddCommand(subscribeInvoiceCmd)

	subscribeAppCmd.Flags().StringVarP(&subscribeAuthToken, "auth-token", "t", "", "App auth token (required)")
	subscribeAppCmd.Flags().StringVarP(&subscribeWebsocketURL, "websocket-url", "w", "", "Websocket server URL")

	subscribeInvoiceCmd.Flags().StringVarP(&subscribeInvoiceUID, "uid", "u", "", "Invoice UID to subscribe to")
	subscribeInvoiceCmd.Flags().StringVarP(&subscribeInvoiceValue, "value", "v", "", "Amount (deprecated create mode)")
	subscribeInvoiceCmd.Flags().StringVarP(&subscribeWebhookURL, "webhook-url", "w", "", "Webhook URL (deprecated create mode)")
	subscribeInvoiceCmd.Flags().StringVarP(&subscribeRedirectURL, "redirect-url", "r", "", "Redirect URL (deprecated create mode)")
	subscribeInvoiceCmd.Flags().StringVarP(&subscribeMemo, "memo", "m", "", "Memo (deprecated create mode)")
}

func runSubscribeApp(cmd *cobra.Command, args []string) error {
	token := subscribeAuthToken
	if token == "" {
		token = cfg.AuthToken
	}
	if token == "" {
		if envToken := os.Getenv("ANYPAY_AUTH_TOKEN"); envToken != "" {
			token = envToken
		}
	}
	if token == "" {
		configDir := config.GetConfigDir(cfg.ConfigDir)
		creds, _ := config.LoadCredentials(configDir)
		if creds != nil && creds.AccessToken != nil && creds.AccessToken.JWT != "" {
			token = creds.AccessToken.JWT
		}
	}
	if token == "" {
		if cfg.JSON {
			ui.PrintError("not logged in; run: anypay login or provide --auth-token", "auth_error")
		} else {
			ui.PrintMessage("Not logged in. Run 'anypay login' or provide --auth-token")
		}
		os.Exit(2)
	}

	wsURL := subscribeWebsocketURL
	if wsURL == "" {
		wsURL = cfg.WebsocketURL
	}

	client := &ws.Client{
		URL:     wsURL,
		Token:   token,
		Verbose: cfg.Verbose,
	}

	handler := func(msg ws.Message) error {
		data, _ := json.Marshal(msg)
		fmt.Println(string(data))
		return nil
	}

	if err := client.Connect(handler); err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "websocket_error")
		} else {
			ui.PrintMessage("Websocket error: %v", err)
		}
		os.Exit(4)
	}

	return nil
}

func runSubscribeInvoice(cmd *cobra.Command, args []string) error {
	// If --uid is provided, subscribe to that invoice
	if subscribeInvoiceUID != "" {
		return subscribeToInvoice(subscribeInvoiceUID)
	}

	// Deprecated create mode
	if subscribeInvoiceValue != "" {
		ui.PrintMessage("WARNING: Creating an invoice via 'subscribe invoice' is deprecated.")
		ui.PrintMessage("         Use 'anypay invoice create' and 'anypay subscribe invoice --uid' instead.")
		return createAndShowInvoice()
	}

	ui.PrintMessage("Error: either --uid or --value is required")
	os.Exit(1)
	return nil
}

func subscribeToInvoice(invoiceUID string) error {
	// Get token (optional for invoice subscription)
	token := cfg.AuthToken
	if token == "" {
		if envToken := os.Getenv("ANYPAY_AUTH_TOKEN"); envToken != "" {
			token = envToken
		}
	}
	if token == "" {
		configDir := config.GetConfigDir(cfg.ConfigDir)
		creds, _ := config.LoadCredentials(configDir)
		if creds != nil && creds.AccessToken != nil && creds.AccessToken.JWT != "" {
			token = creds.AccessToken.JWT
		}
	}

	wsURL := cfg.WebsocketURL

	client := &ws.Client{
		URL:     wsURL,
		Token:   token,
		Verbose: cfg.Verbose,
	}

	handler := func(msg ws.Message) error {
		data, _ := json.Marshal(msg)
		fmt.Println(string(data))
		return nil
	}

	if err := client.ConnectInvoice(invoiceUID, handler); err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "websocket_error")
		} else {
			ui.PrintMessage("Websocket error: %v", err)
		}
		os.Exit(4)
	}

	return nil
}

func createAndShowInvoice() error {
	configDir := config.GetConfigDir(cfg.ConfigDir)
	creds, err := config.LoadCredentials(configDir)
	if err != nil || creds == nil || creds.AccessToken == nil {
		if cfg.JSON {
			ui.PrintError("not logged in; run: anypay login", "auth_error")
		} else {
			ui.PrintMessage("Not logged in. Run 'anypay login'")
		}
		os.Exit(2)
	}

	client := api.NewClient(cfg.APIBase, cfg.Verbose)

	req := &api.CreateInvoiceRequest{
		Value:       subscribeInvoiceValue,
		WebhookURL:  subscribeWebhookURL,
		RedirectURL: subscribeRedirectURL,
		Memo:        subscribeMemo,
	}

	invoice, err := client.CreateInvoice(req, creds.AccessToken.UID)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "api_error")
		} else {
			ui.PrintMessage("Failed to create invoice: %v", err)
		}
		os.Exit(3)
	}

	// Print QR code (small)
	if !cfg.JSON {
		if uri, ok := invoice["uri"].(string); ok && uri != "" {
			if err := ui.PrintQR(uri, true); err != nil {
				ui.PrintMessage("Failed to generate QR code: %v", err)
			}
			ui.PrintMessage("")
		}
	}

	if cfg.JSON {
		return ui.PrintJSON(invoice)
	}

	ui.PrintTable(invoice)
	return nil
}
