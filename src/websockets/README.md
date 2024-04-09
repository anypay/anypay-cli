# Anypay Websockets Subscriptions

## Usage

```
import { events, subscribe, SubscribeOptions } from './'

if (!process.env.ANYPAY_AUTH_TOKEN) {
    throw new Error("ANYPAY_AUTH_TOKEN environment variable required")
}

const subscribeOptions: SubscribeOptions = {
    websocket: {
        auth: {
            token: process.env.ANYPAY_AUTH_TOKEN
        }
    }
}

if (process.env.ANYPAY_WEBSOCKET_URL) {

    subscribeOptions.websocket.url = process.env.ANYPAY_WEBSOCKET_URL

}

subscribe(subscribeOptions)

.onInvoiceCreated((event: events.InvoiceCreatedEvent) => {

    this.log(`New Invoice Created: ${event.payload.invoice.uid}`)
})
.onInvoiceCancelled((event: events.InvoiceCancelledEvent) => {

    this.log(`Invoice Cancelled: ${event.payload.invoice.uid}`)
})
.onInvoicePaid((event: events.InvoicePaidEvent) => {

    this.log(`Invoice Paid: ${event.payload.invoice.uid}`)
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
.onMessage((message: any) => {
    this.log(`Message: ${message}`)
})
```