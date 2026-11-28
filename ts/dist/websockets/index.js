"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.events = exports.subscribe = void 0;
const zod_1 = require("zod");
const ws_1 = require("ws");
const node_events_1 = require("node:events");
class WebsocketSession extends node_events_1.EventEmitter {
    constructor(props) {
        super();
        this.props = props;
        this.websocket = new ws_1.WebSocket(this.props.url, {
            headers: {
                Authorization: `Bearer ${this.props.auth.token}`,
            },
        });
        this.websocket.on('open', () => {
            this.emit('websocket.connected');
        });
        this.websocket.on('close', () => {
            this.emit('websocket.disconnected');
        });
        this.websocket.on('error', (_error) => {
            this.emit('websocket.disconnected');
        });
        this.websocket.on('message', (event) => {
            this.emit('websocket.message', event);
        });
    }
}
class BaseSubscription {
    constructor(options) {
        var _a, _b;
        this.onConnectedHandlers = [];
        this.onDisconnectedHandlers = [];
        this.onReconnectingHandlers = [];
        this.onWebsocketConnectedHandlers = [];
        this.onCloseHandlers = [];
        this.onErrorHandlers = [];
        this.onMessageHandlers = [];
        this.options = options;
        this.session = new WebsocketSession({
            url: ((_a = options.websocket) === null || _a === void 0 ? void 0 : _a.url) || 'wss://wss.anypayx.com',
            auth: {
                token: (_b = options.websocket) === null || _b === void 0 ? void 0 : _b.auth.token,
            },
        });
        this.session.on('websocket.connected', () => {
            for (const handler of this.onConnectedHandlers)
                handler();
        });
        this.session.on('websocket.disconnected', () => {
            for (const handler of this.onDisconnectedHandlers)
                handler();
        });
        this.session.on('websocket.error', error => {
            for (const handler of this.onErrorHandlers)
                handler(error);
        });
        this.session.on('websocket.message', message => {
            for (const handler of this.onMessageHandlers)
                handler(message);
        });
    }
    onMessage(handler) {
        this.onMessageHandlers.push(handler);
        return this;
    }
    onError(handler) {
        this.onErrorHandlers.push(handler);
        return this;
    }
    onConnected(handler) {
        this.onConnectedHandlers.push(handler);
        return this;
    }
    onWebsocketConnected(handler) {
        this.onWebsocketConnectedHandlers.push(handler);
        return this;
    }
    onDisconnected(handler) {
        this.onDisconnectedHandlers.push(handler);
        return this;
    }
    onReconnecting(handler) {
        this.onReconnectingHandlers.push(handler);
        return this;
    }
    onClose(handler) {
        this.onCloseHandlers.push(handler);
        return this;
    }
}
class AppSubscription extends BaseSubscription {
    constructor(options) {
        super(options);
        this.invoicePaidHandlers = [];
        this.invoiceCreatedHandlers = [];
        this.invoiceCancelledHandlers = [];
        this.paymentConfirmingHandlers = [];
        this.paymentConfirmedHandlers = [];
        this.paymentFailedHandlers = [];
        this.errorHandlers = [];
        this.onMessage((buffer) => {
            try {
                const message = JSON.parse(buffer.toString());
                switch (message.topic) {
                    case 'invoice.paid':
                        for (const handler of this.invoicePaidHandlers)
                            handler(message);
                        break;
                    case 'invoice.created':
                        for (const handler of this.invoiceCreatedHandlers)
                            handler(message);
                        break;
                    case 'invoice.cancelled':
                        for (const handler of this.invoiceCancelledHandlers)
                            handler(message);
                        break;
                    case 'payment.confirming':
                        for (const handler of this.paymentConfirmingHandlers)
                            handler(message);
                        break;
                    case 'payment.confirmed':
                        for (const handler of this.paymentConfirmedHandlers)
                            handler(message);
                        break;
                    case 'payment.failed':
                        for (const handler of this.paymentFailedHandlers)
                            handler(message);
                        break;
                    case 'websocket.connected':
                        for (const handler of this.onWebsocketConnectedHandlers)
                            handler(message);
                        break;
                }
            }
            catch (error) {
                for (const handler of this.onErrorHandlers)
                    handler(error);
            }
        });
    }
    onInvoicePaid(handler) {
        this.invoicePaidHandlers.push(handler);
        return this;
    }
    onInvoiceCreated(handler) {
        this.invoiceCreatedHandlers.push(handler);
        return this;
    }
    onInvoiceCancelled(handler) {
        this.invoiceCancelledHandlers.push(handler);
        return this;
    }
    onPaymentConfirming(handler) {
        this.paymentConfirmingHandlers.push(handler);
        return this;
    }
    onPaymentConfirmed(handler) {
        this.paymentConfirmedHandlers.push(handler);
        return this;
    }
    onPaymentFailed(handler) {
        this.paymentFailedHandlers.push(handler);
        return this;
    }
}
function subscribe(options) {
    return new AppSubscription(options);
}
exports.subscribe = subscribe;
var events;
(function (events) {
    const PaymentFailedEvent = zod_1.z.object({
        topic: zod_1.z.string().regex(/payment.failed/),
        payload: zod_1.z.object({
            account_id: zod_1.z.number().optional(),
            app_id: zod_1.z.number().optional(),
            invoice: zod_1.z.object({
                uid: zod_1.z.string(),
                status: zod_1.z.string().regex(/unpaid/),
            }),
            payment: zod_1.z.object({
                chain: zod_1.z.string(),
                currency: zod_1.z.string(),
                txid: zod_1.z.string(),
                status: zod_1.z.string().regex(/failed/),
            }),
        }),
    });
    const InvoicePaidEvent = zod_1.z.object({
        topic: zod_1.z.string().regex(/invoice.paid/),
        payload: zod_1.z.object({
            account_id: zod_1.z.number().optional(),
            app_id: zod_1.z.number().optional(),
            invoice: zod_1.z.object({
                uid: zod_1.z.string(),
                status: zod_1.z.string().regex(/paid/),
            }),
            payment: zod_1.z.object({
                chain: zod_1.z.string(),
                currency: zod_1.z.string(),
                txid: zod_1.z.string(),
                status: zod_1.z.string(),
            }),
        }),
    });
    const InvoiceCreatedEvent = zod_1.z.object({
        topic: zod_1.z.string().regex(/invoice.created/),
        payload: zod_1.z.object({
            account_id: zod_1.z.number().optional(),
            app_id: zod_1.z.number().optional(),
            invoice: zod_1.z.object({
                uid: zod_1.z.string(),
                status: zod_1.z.string().regex(/unpaid/),
                quote: zod_1.z.object({
                    value: zod_1.z.number(),
                    currency: zod_1.z.string(),
                }),
            }),
        }),
    });
    const InvoiceCancelledEvent = zod_1.z.object({
        topic: zod_1.z.string().regex(/invoice.created/),
        payload: zod_1.z.object({
            account_id: zod_1.z.number().optional(),
            app_id: zod_1.z.number().optional(),
            invoice: zod_1.z.object({
                uid: zod_1.z.string(),
                status: zod_1.z.string().regex(/cancelled/),
            }),
        }),
    });
    const PaymentConfirmingEvent = zod_1.z.object({
        topic: zod_1.z.string().regex(/payment.confirming/),
        payload: zod_1.z.object({
            account_id: zod_1.z.number().optional(),
            app_id: zod_1.z.number().optional(),
            invoice: zod_1.z.object({
                uid: zod_1.z.string(),
                status: zod_1.z.string().regex(/confirming/),
            }),
            payment: zod_1.z.object({
                chain: zod_1.z.string(),
                currency: zod_1.z.string(),
                txid: zod_1.z.string(),
                status: zod_1.z.string().regex(/confirming/),
            }),
        }),
    });
    const PaymentConfirmedEvent = zod_1.z.object({
        topic: zod_1.z.string().regex(/payment.confirmed/),
        payload: zod_1.z.object({
            account_id: zod_1.z.number().optional(),
            app_id: zod_1.z.number().optional(),
            invoice: zod_1.z.object({
                uid: zod_1.z.string(),
                status: zod_1.z.string().regex(/paid/),
            }),
            payment: zod_1.z.object({
                chain: zod_1.z.string(),
                currency: zod_1.z.string(),
                txid: zod_1.z.string(),
                status: zod_1.z.string().regex(/confirmed/),
            }),
            confirmation: zod_1.z.object({
                hash: zod_1.z.string(),
                height: zod_1.z.number(),
            }),
        }),
    });
    const WebsocketConnectedEvent = zod_1.z.object({
        topic: zod_1.z.string().regex(/websocket.connected/),
        payload: zod_1.z.object({
            uid: zod_1.z.string(),
        }),
    });
})(events = exports.events || (exports.events = {}));
