package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/api"
	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var requestCmd = &cobra.Command{
	Use:   "request",
	Short: "Request payment using Web3 payment protocols",
	Long:  "Create payment requests",
}

var requestSimpleCmd = &cobra.Command{
	Use:   "simple",
	Short: "Request payment for a specific coin to a single address",
	Long:  "Request payment for a specific coin to a single address (peer-to-peer payment request)",
	RunE:  runRequestSimple,
}

var (
	requestAsset        string
	requestChain        string
	requestDenomination string
	requestValue        string
	requestTo           string
	requestWebhookURL   string
	requestRedirectURL  string
	requestMemo         string
	requestURL          string
	requestAPIKey       string
)

func init() {
	requestCmd.AddCommand(requestSimpleCmd)

	requestSimpleCmd.Flags().StringVar(&requestAsset, "asset", "", "Coin/asset to receive (required)")
	requestSimpleCmd.Flags().StringVar(&requestAsset, "currency", "", "Alias for --asset")
	requestSimpleCmd.Flags().StringVarP(&requestChain, "chain", "c", "", "Chain (required)")
	requestSimpleCmd.Flags().StringVarP(&requestDenomination, "denomination", "d", "USD", "Fiat denomination")
	requestSimpleCmd.Flags().StringVarP(&requestValue, "value", "v", "", "Amount (required)")
	requestSimpleCmd.Flags().StringVar(&requestValue, "amount", "", "Alias for --value")
	requestSimpleCmd.Flags().StringVar(&requestTo, "to", "", "Destination address (required)")
	requestSimpleCmd.Flags().StringVar(&requestTo, "address", "", "Alias for --to")
	requestSimpleCmd.Flags().StringVarP(&requestWebhookURL, "webhook-url", "w", "", "Webhook URL")
	requestSimpleCmd.Flags().StringVarP(&requestRedirectURL, "redirect-url", "r", "", "Redirect URL")
	requestSimpleCmd.Flags().StringVarP(&requestMemo, "memo", "m", "", "Memo")
	requestSimpleCmd.Flags().StringVarP(&requestURL, "url", "u", "", "API URL override")
	requestSimpleCmd.Flags().StringVarP(&requestAPIKey, "apikey", "k", "", "API key")

	requestSimpleCmd.MarkFlagRequired("asset")
	requestSimpleCmd.MarkFlagRequired("chain")
	requestSimpleCmd.MarkFlagRequired("value")
	requestSimpleCmd.MarkFlagRequired("to")
}

func runRequestSimple(cmd *cobra.Command, args []string) error {
	// Get API key
	apiKey := requestAPIKey
	if apiKey == "" {
		configDir := config.GetConfigDir(cfg.ConfigDir)
		creds, _ := config.LoadCredentials(configDir)
		if creds != nil && creds.AccessToken != nil {
			apiKey = creds.AccessToken.UID
		}
	}
	if apiKey == "" {
		if envToken := os.Getenv("ANYPAY_AUTH_TOKEN"); envToken != "" {
			apiKey = envToken
		}
	}
	if apiKey == "" {
		if cfg.JSON {
			ui.PrintError("not logged in; run: anypay login or provide --apikey", "auth_error")
		} else {
			ui.PrintMessage("Not logged in. Run 'anypay login' or provide --apikey")
		}
		os.Exit(2)
	}

	// Use --url override or default API base
	apiBase := requestURL
	if apiBase == "" {
		apiBase = cfg.APIBase
	}

	client := api.NewClient(apiBase, cfg.Verbose)

	result, err := client.CreatePaymentRequest(
		requestAsset,
		requestChain,
		requestDenomination,
		requestTo,
		requestValue,
		requestWebhookURL,
		requestRedirectURL,
		requestMemo,
		apiKey,
	)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "api_error")
		} else {
			ui.PrintMessage("Failed to create payment request: %v", err)
		}
		os.Exit(3)
	}

	// Print QR code (unless --json)
	if !cfg.JSON {
		if uri, ok := result["uri"].(string); ok && uri != "" {
			if err := ui.PrintQR(uri, false); err != nil {
				ui.PrintMessage("Failed to generate QR code: %v", err)
			}
			ui.PrintMessage("")
		}
	}

	if cfg.JSON {
		return ui.PrintJSON(result)
	}

	ui.PrintTable(result)
	return nil
}
