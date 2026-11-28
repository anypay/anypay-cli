package ui

import (
	"encoding/json"
	"fmt"
	"os"
)

// PrintJSON prints a value as JSON to stdout
func PrintJSON(v interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}

// PrintError prints an error as JSON
func PrintError(message string, code string) error {
	return PrintJSON(map[string]string{
		"error": message,
		"code":  code,
	})
}

// PrintMessage prints a message to stderr (unless it would interfere with JSON output)
func PrintMessage(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}
