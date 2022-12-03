import {Command, Flags, CliUx} from '@oclif/core'

import { loadCredentials } from '../../account'
import { AnypayCommand } from '../../baseCommand'

const QRCode = require('qrcode-terminal')

const axios = require('axios')

export default class CreateInvoice extends AnypayCommand<typeof CreateInvoice> {
  static description = 'Request Payment for a Specific Coin to a Single Address'
 
  public static enableJsonFlag = true

  static examples = [
    `anypay request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989`,
  ]

  static flags = {
    value: Flags.string({ char: 'v', description: 'Amount to collect in terms of denomination', required: true }),
    webhook_url: Flags.string({ char: 'w', description: 'URL to send invoice update webhook events', required: false }),
    redirect_url: Flags.string({ char: 'r', description: 'URL to redirect paying user in the web checkout', required: false }),
    memo: Flags.string({ char: 'm', description: 'Memo to be displayed in supported wallets', required: false })
  }

  static args = []

  async run(): Promise<any> {

    try {

      const {args, flags} = await this.parse(CreateInvoice)

      const credentials = await loadCredentials()

      CliUx.ux.action.start('Creating new invoice')
  
      const { data: { invoice } } = await axios.post(`${flags.api}/invoices`, {
        amount: flags.value
      }, {
        auth: {
          username: credentials.accessToken.uid,
          password: ''
        }
      })

      invoice.payment_options = invoice.payment_options.map((option: any) => option.currency)

      CliUx.ux.action.stop()

      const keys: any = Object.keys(invoice)

      const rows = keys.map((row: any) => {
        
        console.log(keys[row])
  
        return {
          key: row,
          value: invoice[row]
        }
      })
  
      QRCode.generate(invoice.uri, (qrcode: string) => {

        this.log(qrcode)

        CliUx.ux.table(rows, {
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

      })
  
      return invoice

    } catch(error: any) {

      this.error(error.message)

    }

  }
}
