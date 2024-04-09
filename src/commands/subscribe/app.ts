import {Command, Flags, ux} from '@oclif/core'

import { AnypayCommand } from '../../baseCommand'

import { subscribe, events, SubscribeOptions } from '../../websockets'

export default class SubscribeApp extends AnypayCommand<typeof SubscribeApp> {
  static description = 'Subscribe to Event Stream for a Specific Anypay App'
 
  public static enableJsonFlag = true

  static examples = [
    `anypay-cli subscribe app --auth-token=YOUR_AUTH_TOKEN | jq`
  ]

  static flags = {
    websocket_url: Flags.string({
        char: 'w',
        description: 'URL of Anypay websocket server to connect',
        required: false,
        default: "wss://wss.anypayx.com"
    }),
    auth_token: Flags.string({
        char: 't',
        description: 'Auth token for your anypay app (such as wallet bot app, etc)',
        required: true
    })
  }

  async run(): Promise<any> {

    try {

        const { flags } = await this.parse(SubscribeApp)

        const { auth_token, websocket_url } = flags

        const subscribeOptions: SubscribeOptions = {
            app: {
                auth: {
                    token: auth_token
                }
            }
        }

        if (websocket_url) {

            subscribeOptions.websocket = {

                url: websocket_url

            }
        }

        subscribe(subscribeOptions)

        .onInvoiceCreated((event: events.InvoiceCreatedEvent) => {

            this.log(`New Invoice Created: ${event.payload.invoice.uid}`)
        })
        .onInvoiceCancelled((event: events.InvoiceCancelledEvent) => {

            this.log(`Invoice Cancelled: ${event.payload.invoice.uid}`)
        })
        .onInvoicePaid((event: events.InvoicePaidEvent) => {

            this.log(`Invoice Paid: ${event.payload.invoice_id}`)
        })
        .onPaymentConfirming((event: events.PaymentConfirmingEvent) => {

            this.log(`Payment Confirming: ${event.payload.invoice.uid}`)
        })
        .onPaymentConfirmed((event: events.InvoiceCancelledEvent) => {

            this.log(`Payment Confirmed: ${event.payload.invoice.uid}`)
        })
        .onPaymentFailed((event: events.PaymentFailedEvent) => {

            this.log(`Payment Failed: ${event.payload.invoice.uid}`)
        })
        .onConnected(() => {

            this.log(`Websocket Connected`)
        })
        .onDisconnected(() => {
            
            this.log(`Websocket Disconnected`)
        })
        .onReconnecting(() => {
                
            this.log(`Websocket Reconnecting`)
        })
        .onClose(() => {

            this.log(`Subscription Closed`)
        })
        .onError((error: Error) => {
            
            this.log(`Error: ${error.message}`)
        })


    } catch(error: any) {

      this.error(error.message)

    }

  }
}
