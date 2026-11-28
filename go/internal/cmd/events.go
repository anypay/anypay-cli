package cmd

import (
	"os"

	"github.com/anypay/anypay-cli/go/internal/api"
	"github.com/anypay/anypay-cli/go/internal/config"
	"github.com/anypay/anypay-cli/go/internal/ui"
	"github.com/spf13/cobra"
)

var eventsCmd = &cobra.Command{
	Use:     "events",
	Aliases: []string{"listevents"},
	Short:   "List account events",
	Long:    "List events for the authenticated account (v1.0.0 endpoint, host updated to api.anypayx.com)",
	RunE:    runEvents,
}

var eventsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List account events",
	Long:  "List events for the authenticated account",
	RunE:  runEvents,
}

func init() {
	eventsCmd.AddCommand(eventsListCmd)
}

func runEvents(cmd *cobra.Command, args []string) error {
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

	events, err := client.ListEvents(jwt)
	if err != nil {
		if cfg.JSON {
			ui.PrintError(err.Error(), "api_error")
		} else {
			ui.PrintMessage("Failed to list events: %v", err)
		}
		// 404 means endpoint not available
		if err.Error() == "endpoint not available on this server (was: api.anypayinc.com)" {
			os.Exit(3)
		}
		os.Exit(3)
	}

	if cfg.JSON {
		return ui.PrintJSON(map[string]interface{}{
			"events": events,
		})
	}

	// Print simple table
	for _, event := range events {
		ui.PrintTable(event)
		ui.PrintMessage("")
	}

	return nil
}
