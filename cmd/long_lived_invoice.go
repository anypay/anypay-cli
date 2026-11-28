// Copyright 2020 Anypay Inc. All rights reserved.
// Use of this source code is governed by a the
// license that can be found in the LICENSE file.

// Command line action to create a new long-lived invoice.

package cmd

import (
  "github.com/anypay/anypay-golang/longlived"
  "github.com/spf13/cobra"
  "fmt"
  "strconv"
)

func init() {
  var currency string
  var amount string

  long_lived_invoice_command.Flags().StringVarP(&currency, "currency", "c", "", "Base Currency Denomination (required)")
  long_lived_invoice_command.Flags().StringVarP(&amount, "amount", "a", "", "Amount of Base Currency (required)")

  rootCmd.AddCommand(long_lived_invoice_command)
}


var long_lived_invoice_command = &cobra.Command{

  Use: "long_lived_invoice",
  Short: "Create a new invoice that can be shared and does not expire.",
  Long: "Long lived invoices as opposed to short-lived payment request invoices",

  Run: func(cmd *cobra.Command, args []string) {

    currency, _ := cmd.Flags().GetString("currency")
    amountString, _ := cmd.Flags().GetString("amount")

    fmt.Println("run the command to create a long-lived invoice for %s", currency)

    amount, err := strconv.ParseFloat(amountString, 64)

    if err != nil {
      fmt.Println(err)
    }

    params := longlived.LongLivedInvoiceParams{
      Currency: currency,
      Amount: amount,
    }

    longLivedInvoice := longlived.CreateLongLivedInvoice(params)

    fmt.Println(longLivedInvoice)

  },
}

