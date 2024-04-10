import {Command, Flags, ux} from '@oclif/core'

import { loadCredentials } from '../../account'
import { AnypayCommand } from '../../baseCommand'

import {generate} from 'qrcode-terminal'

import axios from 'axios'

export default class CancelInvoice extends AnypayCommand<typeof CancelInvoice> {
  static description = 'Request Payment for a Specific Coin to a Single Address'
 
  public static enableJsonFlag = true

  static examples = [
    `anypay-cli invoice cancel --uid=INVOICE_UID`,
  ]

  static flags = {
    uid: Flags.string({ char: 'u', description: 'UID of invoice to cancel', required: true })
  }

  async run(): Promise<any> {

    try {

      const {args, flags} = await this.parse(CancelInvoice)

      const credentials = await loadCredentials()

      ux.action.start('Cancelling new invoice')
  
      const { data: { invoice } } = await axios.delete(`${flags.api_base}/invoices/${flags.uid}`, {
        auth: {
          username: credentials.accessToken.uid,
          password: ''
        }
      })

      ux.action.stop()

      this.log('Invoice Cancelled')


    } catch(error: any) {

      console.log(error)

      this.error(error.message)

    }

  }
}
