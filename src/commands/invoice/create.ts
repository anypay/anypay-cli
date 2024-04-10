import {Command, Flags, ux} from '@oclif/core'

import { loadCredentials } from '../../account'
import { AnypayCommand } from '../../baseCommand'

import axios from 'axios'

interface CreateInvoiceParams {
  value: string
  webhook_url?: string
  redirect_url?: string
  memo?: string
}

export default class CreateInvoice extends AnypayCommand<typeof CreateInvoice> {
  static description = 'Request Payment for a Specific Coin to a Single Address'
 
  public static enableJsonFlag = true

  static examples = [
    `anypay-cli request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989`,
  ]

  static flags = {
    value: Flags.string({ char: 'v', description: 'Amount to collect in terms of denomination', required: true }),
    webhook_url: Flags.string({ char: 'w', description: 'URL to send invoice update webhook events', required: false }),
    redirect_url: Flags.string({ char: 'r', description: 'URL to redirect paying user in the web checkout', required: false }),
    memo: Flags.string({ char: 'm', description: 'Memo to be displayed in supported wallets', required: false })
  }

  async run(): Promise<any> {

    try {

      const {args, flags} = await this.parse(CreateInvoice)

      const credentials = await loadCredentials()

      ux.action.start('Creating new invoice')

      const params: CreateInvoiceParams = {
        value: flags.value
      }

      if (flags.webhook_url) {
          
          params.webhook_url = flags.webhook_url
  
      }
  
      const { data: { invoice } } = await axios.post(`${flags.api_base}/invoices`, params, {
        auth: {
          username: credentials.accessToken.uid,
          password: ''
        }
      })

      ux.action.stop()

      const data = {
        ...invoice,
        payment_options: invoice.payment_options.map((option: any) => option.currency).join(', ')
      }

      const keys: any = Object.keys(data)

      const rows = keys.map((row: any) => {
        return {
          key: row,
          value: data[row]
        }
      })

      ux.table(rows, {
        key: {
          minWidth: 7,
        },
        value: {
          minWidth: 7
        }
      }, {
        printLine: this.log.bind(this),
        ...flags, // parsed flags
      })
  
      return invoice

    } catch(error: any) {

      console.log(error)

      this.error(error.message)

    }

  }
}
