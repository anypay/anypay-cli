package ui

import (
	"fmt"
	"sort"
	"strings"
)

// PrintTable prints a simple two-column table
func PrintTable(data map[string]interface{}) {
	// Sort keys for consistent output
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	maxKeyLen := 0
	for _, k := range keys {
		if len(k) > maxKeyLen {
			maxKeyLen = len(k)
		}
	}

	for _, k := range keys {
		value := formatValue(data[k])
		fmt.Printf("%-*s  %s\n", maxKeyLen, k, value)
	}
}

// formatValue converts a value to a string for table display
func formatValue(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case []interface{}:
		// For arrays like payment_options, show comma-separated currencies
		currencies := make([]string, 0)
		for _, item := range val {
			if m, ok := item.(map[string]interface{}); ok {
				if currency, ok := m["currency"].(string); ok {
					currencies = append(currencies, currency)
				}
			}
		}
		if len(currencies) > 0 {
			return strings.Join(currencies, ", ")
		}
		return fmt.Sprintf("%v", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}
