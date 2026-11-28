package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/spf13/cobra"
)

var (
	cfg *config.Config
	
	// Version information set via ldflags during build
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "anypay",
	Short: "Anypay CLI - Bitcoin & Stablecoin Payments",
	Long: `The official command-line interface for the Anypay payments platform.

Create crypto payment invoices, subscribe to real-time payment events,
and automate Bitcoin, Ethereum, and stablecoin payment workflows.`,
}

// Execute executes the root command
func Execute() error {
	return rootCmd.Execute()
}

// SetVersion sets version information (for use by main.go)
func SetVersion(v, c, d string) {
	version = v
	commit = c
	date = d
	if version != "" && version != "dev" {
		rootCmd.Version = version
	} else {
		rootCmd.Version = "dev"
	}
	rootCmd.SetVersionTemplate("anypay version {{.Version}}\ncommit: " + commit + "\nbuilt: " + date + "\n")
}

func init() {
	cfg = &config.Config{}

	// Global flags
	rootCmd.PersistentFlags().StringVarP(&cfg.APIBase, "api-base", "a", getEnvOrDefault("ANYPAY_API_BASE", "https://api.anypayx.com"), "API base URL")
	rootCmd.PersistentFlags().StringVarP(&cfg.AuthToken, "auth-token", "t", os.Getenv("ANYPAY_AUTH_TOKEN"), "Override stored token")
	rootCmd.PersistentFlags().BoolVar(&cfg.JSON, "json", getEnvBool("ANYPAY_JSON"), "Print only JSON output")
	rootCmd.PersistentFlags().StringVar(&cfg.ConfigDir, "config-dir", "", "Config directory (default $HOME/.anypay)")
	rootCmd.PersistentFlags().StringVar(&cfg.WebsocketURL, "websocket-url", getEnvOrDefault("ANYPAY_WEBSOCKET_URL", "wss://wss.anypayx.com"), "Websocket server URL")
	rootCmd.PersistentFlags().BoolVar(&cfg.Verbose, "verbose", false, "Verbose logging")
	rootCmd.PersistentFlags().BoolVar(&cfg.Verbose, "debug", false, "Debug logging (alias for verbose)")

	// Add subcommands
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(invoiceCmd)
	rootCmd.AddCommand(requestCmd)
	rootCmd.AddCommand(subscribeCmd)
	rootCmd.AddCommand(tokenCmd)
	rootCmd.AddCommand(paymentsCmd)
	rootCmd.AddCommand(eventsCmd)
	rootCmd.AddCommand(logsCmd)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string) bool {
	value := os.Getenv(key)
	return value == "1" || value == "true"
}
