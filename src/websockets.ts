import { z } from "zod"

class BaseSubscription {

    onConnectedHandlers: WebsocketConnectedHandler[] = []
    onDisconnectedHandlers: WebsocketDisconnectedHandler[] = []
    onReconnectingHandlers: WebsocketReconnectingHandler[] = []
    onCloseHandlers: WebsocketCloseHandler[] = []
    onErrorHandlers: ErrorHandler[] = []
    
    onError(handler: ErrorHandler) {
        this.onErrorHandlers.push(handler)
        return this
    }

    onConnected(handler: WebsocketConnectedHandler) {
        this.onConnectedHandlers.push(handler)
        return this
    }

    onDisconnected(handler: WebsocketDisconnectedHandler) {
        this.onDisconnectedHandlers.push(handler)
        return this
    }

    onReconnecting(handler: WebsocketReconnectingHandler) {
        this.onReconnectingHandlers.push(handler)
        return this
    }

    onClose(handler: WebsocketCloseHandler) {
        this.onCloseHandlers.push(handler)
        return this
    }
}

interface Event {
    topic: string;
    payload: any;
}


type WebsocketConnectedHandler = () => void;
type WebsocketDisconnectedHandler = () => void;
type WebsocketReconnectingHandler = () => void;
type WebsocketCloseHandler = () => void;
type InvoicePaidHandler = (event: events.InvoicePaidEvent) => void;
type InvoiceCreatedHandler = (event: events.InvoiceCreatedEvent) => void;
type InvoiceCancelledHandler = (event: events.InvoiceCancelledEvent) => void;
type PaymentConfirmingHandler = (event: events.PaymentConfirmingEvent) => void;
type PaymentConfirmedHandler = (event: events.PaymentConfirmedEvent) => void;
type PaymentFailedHandler = (event: events.PaymentFailedEvent) => void;
type ErrorHandler = (error: Error) => void;

class InvoiceSubscription extends BaseSubscription {  
    invoicePaidHandlers: InvoicePaidHandler[] = []
    invoiceCreatedHandlers: InvoiceCreatedHandler[] = []
    invoiceCancelledHandlers: InvoiceCancelledHandler[] = []
    paymentConfirmingHandlers: PaymentConfirmingHandler[] = []
    paymentConfirmedHandlers: PaymentConfirmedHandler[] = []
    paymentFailedHandlers: PaymentFailedHandler[] = []
    errorHandlers: ErrorHandler[] = []

    onInvoicePaid(handler: InvoicePaidHandler) {
        this.invoicePaidHandlers.push(handler)
        return this
    }

    onInvoiceCreated(handler: InvoiceCreatedHandler) {
        this.invoiceCreatedHandlers.push(handler)
        return this
    }

    onInvoiceCancelled(handler: InvoiceCancelledHandler) {
        this.invoiceCancelledHandlers.push(handler)
        return this
    }

    onPaymentConfirming(handler: PaymentConfirmingHandler) {
        this.paymentConfirmingHandlers.push(handler)
        return this
    }

    onPaymentConfirmed(handler: PaymentConfirmedHandler) {
        this.paymentConfirmedHandlers.push(handler)
        return this
    }

    onPaymentFailed(handler: PaymentFailedHandler) {
        this.paymentFailedHandlers.push(handler)
        return this
    }
}

class AppSubscription extends InvoiceSubscription {

}
class AccountSubscription extends AppSubscription {

}

interface BaseSubscribeOptions {
    websocket?: {
        url?: string
    }
}

interface AppSubscribeOptions extends BaseSubscribeOptions {
    app: {
        auth: {
            token: string
        }
    }
}

interface AccountSubscribeOptions extends BaseSubscribeOptions {
    account: {
        auth: {
            token: string
        }
    }
}

interface InvoiceSubscribeOptions extends BaseSubscribeOptions {
    invoice: {
        uid: string;
        auth?: {
            token: string
        }
    }
}

export type SubscribeOptions = AppSubscribeOptions | AccountSubscribeOptions | InvoiceSubscribeOptions;

export function subscribe(
    options: SubscribeOptions
): AppSubscription | InvoiceSubscription | AccountSubscription {

    if ((options as AppSubscribeOptions).app) {

        return new AppSubscription()

    } else if ((options as AccountSubscribeOptions).account) {

        return new AccountSubscription()

    } else if ((options as InvoiceSubscribeOptions).invoice) {

        return new InvoiceSubscription()

    }

    throw new Error()

}

export namespace events {

    const PaymentFailedEvent = z.object({
        topic: z.string().regex(/payment.failed/),
        payload: z.object({
          account_id: z.number().optional(),
          app_id: z.number().optional(),
          invoice: z.object({
            uid: z.string(),
            status: z.string().regex(/unpaid/),
          }),
          payment: z.object({
            chain: z.string(),
            currency: z.string(),
            txid: z.string(),
            status: z.string().regex(/failed/)
          })
        })
      })
      
    export type PaymentFailedEvent = z.infer<typeof PaymentFailedEvent>

    export type InvoicePaidEvent = Event;

    const InvoiceCreatedEvent = z.object({
        topic: z.string().regex(/invoice.created/),
        payload: z.object({
          account_id: z.number().optional(),
          app_id: z.number().optional(),
          invoice: z.object({
            uid: z.string(),
            status: z.string().regex(/unpaid/),
            quote: z.object({
              value: z.number(),
              currency: z.string()
            }),
          })
        })
      })
      
    export type InvoiceCreatedEvent = z.infer<typeof InvoiceCreatedEvent>
    
    const InvoiceCancelledEvent = z.object({
        topic: z.string().regex(/invoice.created/),
        payload: z.object({
          account_id: z.number().optional(),
          app_id: z.number().optional(),
          invoice: z.object({
            uid: z.string(),
            status: z.string().regex(/cancelled/),
          })
        })
      })
      
    export type InvoiceCancelledEvent = z.infer<typeof InvoiceCancelledEvent>
        
    const PaymentConfirmingEvent = z.object({
        topic: z.string().regex(/payment.confirming/),
        payload: z.object({
            account_id: z.number().optional(),
            app_id: z.number().optional(),
            invoice: z.object({
                uid: z.string(),
                status: z.string().regex(/confirming/)
            }),
            payment: z.object({
                chain: z.string(),
                currency: z.string(),
                txid: z.string(),
                status: z.string().regex(/confirming/)
            })
        })
    })

    export type PaymentConfirmingEvent = z.infer<typeof PaymentConfirmingEvent>

    const PaymentConfirmedEvent = z.object({
        topic: z.string().regex(/payment.confirmed/),
        payload: z.object({
          account_id: z.number().optional(),
          app_id: z.number().optional(),
          invoice: z.object({
            uid: z.string(),
            status: z.string().regex(/paid/),
          }),
          payment: z.object({
            chain: z.string(),
            currency: z.string(),
            txid: z.string(),
            status: z.string().regex(/confirmed/)
          }),
          confirmation: z.object({
            hash: z.string(),
            height: z.number()
          })
        })
      })
      
      export type PaymentConfirmedEvent = z.infer<typeof PaymentConfirmedEvent>
    
    
}

