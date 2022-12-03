import {Command, Flags, CliUx} from '@oclif/core'

import { init } from 'anypay'

import Anypay from 'anypay'

const QRCode = require('qrcode-terminal')

const axios = require('axios')

export default class RequestSimple extends Command {
  static description = 'Request Payment for a Specific Coin to a Single Address'

  public static enableJsonFlag = true

  static examples = [
    `anypay request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989`,
  ]

  static flags = {
    asset: Flags.string({char: 'a', description: 'BSV, DASH, USDC, etc', required: true}),
    chain: Flags.string({char: 'c', description: 'BSV, MATIC, SOL, etc', required: true}),
    denomination: Flags.string({char: 'd', description: 'USD, EUR, JPY, CNY, etc', required: false, default: 'USD'}),
    value: Flags.string({ char: 'v', description: 'Amount to collect in terms of denomination', required: true }),
    to: Flags.string({ char: 't', description: 'Address or script to receive payment', required: true }),
    webhook_url: Flags.string({ char: 'w', description: 'URL to send invoice update webhook events', required: false }),
    redirect_url: Flags.string({ char: 'r', description: 'URL to redirect paying user in the web checkout', required: false }),
    memo: Flags.string({ char: 'm', description: 'Memo to be displayed in supported wallets', required: false }),
    url: Flags.string({ char: 'u', description: 'URL of Anypay API for Self-Hosting or Development', required: false }),
    apikey: Flags.string({ char: 'k', description: 'Anypay API Key', required: false })
  }

  static args = []

  async run(): Promise<any> {

    const {args, flags} = await this.parse(RequestSimple)

    var anypay = Anypay

    const options: any = {}

    if (flags.webhook_url) {

      options['webhook_url'] = flags.webhook_url

      options['redirect_url'] = flags.redirect_url

      options['memo'] = flags.memo
    }

    if (flags.url && flags.apikey) {

      anypay = init({
        apiBase: flags.url,
        apiKey: flags.apiKey
      })

    } else if (flags.url) {

      anypay = init({
        apiBase: flags.url,
      })
      
    } else if (flags.apikey) {


      anypay = init({
        apiKey: flags.apikey,
      })

    }

    const result: any = await anypay.request([{
      currency: flags.asset,
      to: [{
        address: flags.to,
        amount: parseFloat(flags.value),
        currency: flags.denomination
      }]
    }],
    options)

    const keys: any = Object.keys(result)

    const rows = keys.map((row: any) => {
      
      console.log(keys[row])

      return {
        key: row,
        value: result[row]
      }
    })


    QRCode.generate(result.uri, (qrcode: string) => {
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

    return result
  }
}
