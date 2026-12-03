package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

// parseInvoiceCreateFlags parses args against a fresh copy of the invoice
// create flag set and returns the resulting amount.
func parseInvoiceCreateFlags(t *testing.T, args ...string) (string, error) {
	t.Helper()
	invoiceAmount = ""
	invoiceCreateCmd.Flags().VisitAll(func(f *pflag.Flag) {
		f.Changed = false
		_ = f.Value.Set(f.DefValue)
	})
	if err := invoiceCreateCmd.ParseFlags(args); err != nil {
		return "", err
	}
	if err := invoiceCreateCmd.ValidateFlagGroups(); err != nil {
		return "", err
	}
	return invoiceAmount, nil
}

func TestInvoiceCreateFlags_Amount(t *testing.T) {
	got, err := parseInvoiceCreateFlags(t, "--amount", "100")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "100" {
		t.Errorf("amount = %q, want 100", got)
	}
}

func TestInvoiceCreateFlags_ValueIsDeprecatedAlias(t *testing.T) {
	for _, args := range [][]string{{"--value", "42"}, {"-v", "42"}} {
		got, err := parseInvoiceCreateFlags(t, args...)
		if err != nil {
			t.Fatalf("%v: unexpected error: %v", args, err)
		}
		if got != "42" {
			t.Errorf("%v: amount = %q, want 42", args, got)
		}
	}
	f := invoiceCreateCmd.Flags().Lookup("value")
	if f == nil || f.Deprecated == "" || !f.Hidden {
		t.Errorf("--value should be marked deprecated and hidden")
	}
}

func TestInvoiceCreateFlags_AmountRequired(t *testing.T) {
	if _, err := parseInvoiceCreateFlags(t); err == nil {
		t.Fatal("expected error when neither --amount nor --value is set")
	}
}

func TestInvoiceCreateFlags_AmountAndValueConflict(t *testing.T) {
	_, err := parseInvoiceCreateFlags(t, "--amount", "1", "--value", "2")
	if err == nil || !strings.Contains(err.Error(), "amount") {
		t.Fatalf("expected mutually exclusive error, got %v", err)
	}
}
