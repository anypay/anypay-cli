// Copyright 2020 Anypay Inc. All rights reserved.
// Use of this source code is governed by a the
// license that can be found in the LICENSE file.

package longlived

import (
  "github.com/google/uuid"
)

type LongLivedInvoice struct {
  Currency string
  Amount float64
  Uid string
}

type LongLivedInvoiceParams struct {
  Currency string
  Amount float64
}

func CreateLongLivedInvoice(params LongLivedInvoiceParams) LongLivedInvoice {

  var longlived = LongLivedInvoice{
    Currency: params.Currency,
    Amount: params.Amount,
    Uid:  uuid.New().String(),
  }

  return longlived

}

