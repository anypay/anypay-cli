package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Stream account events (alias of subscribe app)",
	Long: `Stream account events from the websocket.

This command is an alias of 'anypay subscribe app'.
The original v1 logs command connected to localhost:8090 socket.io, which is not available.`,
	RunE: runLogs,
}

func runLogs(cmd *cobra.Command, args []string) error {
	if !cfg.JSON {
		ui.PrintMessage("NOTE: 'logs' now streams account events from the websocket (see 'subscribe app')")
		ui.PrintMessage("")
	}

	// Token required - delegate to subscribe app logic
	token := cfg.AuthToken
	if token == "" {
		if envToken := os.Getenv("ANYPAY_AUTH_TOKEN"); envToken != "" {
			token = envToken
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

	// Use subscribe app implementation
	subscribeAuthToken = token
	return runSubscribeApp(cmd, args)
}
