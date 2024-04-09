import {Command, Flags, ux} from '@oclif/core'

import { AnypayCommand } from '../../baseCommand'

import { subscribe, events, SubscribeOptions } from '../../websockets'

export default class SubscribeApp extends AnypayCommand<typeof SubscribeApp> {
  static description = 'Subscribe to Event Stream for a Specific Anypay App'
 
  public static enableJsonFlag = true

  static examples = [
    `anypay-cli subscribe app --auth_token=YOUR_AUTH_TOKEN | jq`
  ]

  static flags = {
    websocket_url: Flags.string({
        char: 'w',
        long: 'websocket-url',
        description: 'URL of Anypay websocket server to connect',
        required: false,
        default: "wss://wss.anypayx.com"
    }),
    auth_token: Flags.string({
        char: 't',
        long: 'auth-token',
        description: 'Auth token for your anypay app (such as wallet bot app, etc)',
        required: true
    })
  }

  async run(): Promise<any> {

    try {

        const { flags } = await this.parse(SubscribeApp)

        const { auth_token, websocket_url } = flags

        const subscribeOptions: SubscribeOptions = {
            websocket: {
                auth: {
                    token: auth_token
                }
            }
        }

        if (websocket_url) {

            subscribeOptions.websocket.url = websocket_url

        }

        subscribe(subscribeOptions)

        .onInvoiceCreated((event: events.InvoiceCreatedEvent) => {        
            console.log(JSON.stringify(event))
        })
        .onInvoiceCancelled((event: events.InvoiceCancelledEvent) => {

            console.log(JSON.stringify(event))
        })
        .onInvoicePaid((event: events.InvoicePaidEvent) => {

            console.log(JSON.stringify(event))
        })
        .onPaymentConfirming((event: events.PaymentConfirmingEvent) => {

            console.log(JSON.stringify(event))
        })
        .onPaymentConfirmed((event: events.InvoiceCancelledEvent) => {

            console.log(JSON.stringify(event))
        })
        .onPaymentFailed((event: events.PaymentFailedEvent) => {

            console.log(JSON.stringify(event))
        })
        .onWebsocketConnected((event: events.WebsocketConnectedEvent) => {

            console.log(JSON.stringify(event))
        })
        .onError((error: Error) => {
            
            console.error(error)
        })


    } catch(error: any) {

      this.error(error.message)

    }

  }
}
