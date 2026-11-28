/// <reference types="node" />
/// <reference types="node" />
/// <reference types="node" />
import { z } from 'zod';
import { WebSocket } from 'ws';
import { EventEmitter } from 'node:events';
declare class WebsocketSession extends EventEmitter {
    websocket: WebSocket;
    props: {
        url: string;
        auth: {
            token: string;
        };
    };
    constructor(props: {
        url: string;
        auth: {
            token: string;
        };
    });
}
declare class BaseSubscription {
    session: WebsocketSession;
    options: BaseSubscribeOptions;
    onConnectedHandlers: WebsocketConnectedHandler[];
    onDisconnectedHandlers: WebsocketDisconnectedHandler[];
    onReconnectingHandlers: WebsocketReconnectingHandler[];
    onWebsocketConnectedHandlers: WebsocketSessionConnectedHandler[];
    onCloseHandlers: WebsocketCloseHandler[];
    onErrorHandlers: ErrorHandler[];
    onMessageHandlers: MessageHandler[];
    constructor(options: BaseSubscribeOptions);
    onMessage(handler: MessageHandler): this;
    onError(handler: ErrorHandler): this;
    onConnected(handler: WebsocketConnectedHandler): this;
    onWebsocketConnected(handler: WebsocketSessionConnectedHandler): this;
    onDisconnected(handler: WebsocketDisconnectedHandler): this;
    onReconnecting(handler: WebsocketReconnectingHandler): this;
    onClose(handler: WebsocketCloseHandler): this;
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
type WebsocketSessionConnectedHandler = (event: events.WebsocketConnectedEvent) => void;
type ErrorHandler = (error: Error) => void;
type MessageHandler = (buffer: Buffer) => void;
declare class AppSubscription extends BaseSubscription {
    invoicePaidHandlers: InvoicePaidHandler[];
    invoiceCreatedHandlers: InvoiceCreatedHandler[];
    invoiceCancelledHandlers: InvoiceCancelledHandler[];
    paymentConfirmingHandlers: PaymentConfirmingHandler[];
    paymentConfirmedHandlers: PaymentConfirmedHandler[];
    paymentFailedHandlers: PaymentFailedHandler[];
    errorHandlers: ErrorHandler[];
    constructor(options: AppSubscribeOptions);
    onInvoicePaid(handler: InvoicePaidHandler): this;
    onInvoiceCreated(handler: InvoiceCreatedHandler): this;
    onInvoiceCancelled(handler: InvoiceCancelledHandler): this;
    onPaymentConfirming(handler: PaymentConfirmingHandler): this;
    onPaymentConfirmed(handler: PaymentConfirmedHandler): this;
    onPaymentFailed(handler: PaymentFailedHandler): this;
}
interface BaseSubscribeOptions {
    websocket: {
        url?: string;
        auth: {
            token: string;
        };
    };
}
type AppSubscribeOptions = BaseSubscribeOptions;
type AccountSubscribeOptions = BaseSubscribeOptions;
interface InvoiceSubscribeOptions extends BaseSubscribeOptions {
    invoice: {
        uid: string;
        auth: {
            token: string;
        };
    };
}
export type SubscribeOptions = AppSubscribeOptions | AccountSubscribeOptions | InvoiceSubscribeOptions | BaseSubscription;
export declare function subscribe(options: SubscribeOptions): AppSubscription;
export declare namespace events {
    const PaymentFailedEvent: z.ZodObject<{
        topic: z.ZodString;
        payload: z.ZodObject<{
            account_id: z.ZodOptional<z.ZodNumber>;
            app_id: z.ZodOptional<z.ZodNumber>;
            invoice: z.ZodObject<{
                uid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                uid: string;
                status: string;
            }, {
                uid: string;
                status: string;
            }>;
            payment: z.ZodObject<{
                chain: z.ZodString;
                currency: z.ZodString;
                txid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }>;
        }, "strip", z.ZodTypeAny, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }>;
    }, "strip", z.ZodTypeAny, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }>;
    export type PaymentFailedEvent = z.infer<typeof PaymentFailedEvent>;
    const InvoicePaidEvent: z.ZodObject<{
        topic: z.ZodString;
        payload: z.ZodObject<{
            account_id: z.ZodOptional<z.ZodNumber>;
            app_id: z.ZodOptional<z.ZodNumber>;
            invoice: z.ZodObject<{
                uid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                uid: string;
                status: string;
            }, {
                uid: string;
                status: string;
            }>;
            payment: z.ZodObject<{
                chain: z.ZodString;
                currency: z.ZodString;
                txid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }>;
        }, "strip", z.ZodTypeAny, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }>;
    }, "strip", z.ZodTypeAny, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }>;
    export type InvoicePaidEvent = z.infer<typeof InvoicePaidEvent>;
    const InvoiceCreatedEvent: z.ZodObject<{
        topic: z.ZodString;
        payload: z.ZodObject<{
            account_id: z.ZodOptional<z.ZodNumber>;
            app_id: z.ZodOptional<z.ZodNumber>;
            invoice: z.ZodObject<{
                uid: z.ZodString;
                status: z.ZodString;
                quote: z.ZodObject<{
                    value: z.ZodNumber;
                    currency: z.ZodString;
                }, "strip", z.ZodTypeAny, {
                    value: number;
                    currency: string;
                }, {
                    value: number;
                    currency: string;
                }>;
            }, "strip", z.ZodTypeAny, {
                uid: string;
                status: string;
                quote: {
                    value: number;
                    currency: string;
                };
            }, {
                uid: string;
                status: string;
                quote: {
                    value: number;
                    currency: string;
                };
            }>;
        }, "strip", z.ZodTypeAny, {
            invoice: {
                uid: string;
                status: string;
                quote: {
                    value: number;
                    currency: string;
                };
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }, {
            invoice: {
                uid: string;
                status: string;
                quote: {
                    value: number;
                    currency: string;
                };
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }>;
    }, "strip", z.ZodTypeAny, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
                quote: {
                    value: number;
                    currency: string;
                };
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
                quote: {
                    value: number;
                    currency: string;
                };
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }>;
    export type InvoiceCreatedEvent = z.infer<typeof InvoiceCreatedEvent>;
    const InvoiceCancelledEvent: z.ZodObject<{
        topic: z.ZodString;
        payload: z.ZodObject<{
            account_id: z.ZodOptional<z.ZodNumber>;
            app_id: z.ZodOptional<z.ZodNumber>;
            invoice: z.ZodObject<{
                uid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                uid: string;
                status: string;
            }, {
                uid: string;
                status: string;
            }>;
        }, "strip", z.ZodTypeAny, {
            invoice: {
                uid: string;
                status: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }, {
            invoice: {
                uid: string;
                status: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }>;
    }, "strip", z.ZodTypeAny, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }>;
    export type InvoiceCancelledEvent = z.infer<typeof InvoiceCancelledEvent>;
    const PaymentConfirmingEvent: z.ZodObject<{
        topic: z.ZodString;
        payload: z.ZodObject<{
            account_id: z.ZodOptional<z.ZodNumber>;
            app_id: z.ZodOptional<z.ZodNumber>;
            invoice: z.ZodObject<{
                uid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                uid: string;
                status: string;
            }, {
                uid: string;
                status: string;
            }>;
            payment: z.ZodObject<{
                chain: z.ZodString;
                currency: z.ZodString;
                txid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }>;
        }, "strip", z.ZodTypeAny, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }>;
    }, "strip", z.ZodTypeAny, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }>;
    export type PaymentConfirmingEvent = z.infer<typeof PaymentConfirmingEvent>;
    const PaymentConfirmedEvent: z.ZodObject<{
        topic: z.ZodString;
        payload: z.ZodObject<{
            account_id: z.ZodOptional<z.ZodNumber>;
            app_id: z.ZodOptional<z.ZodNumber>;
            invoice: z.ZodObject<{
                uid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                uid: string;
                status: string;
            }, {
                uid: string;
                status: string;
            }>;
            payment: z.ZodObject<{
                chain: z.ZodString;
                currency: z.ZodString;
                txid: z.ZodString;
                status: z.ZodString;
            }, "strip", z.ZodTypeAny, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }, {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            }>;
            confirmation: z.ZodObject<{
                hash: z.ZodString;
                height: z.ZodNumber;
            }, "strip", z.ZodTypeAny, {
                hash: string;
                height: number;
            }, {
                hash: string;
                height: number;
            }>;
        }, "strip", z.ZodTypeAny, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            confirmation: {
                hash: string;
                height: number;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }, {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            confirmation: {
                hash: string;
                height: number;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        }>;
    }, "strip", z.ZodTypeAny, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            confirmation: {
                hash: string;
                height: number;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }, {
        topic: string;
        payload: {
            invoice: {
                uid: string;
                status: string;
            };
            payment: {
                chain: string;
                currency: string;
                status: string;
                txid: string;
            };
            confirmation: {
                hash: string;
                height: number;
            };
            account_id?: number | undefined;
            app_id?: number | undefined;
        };
    }>;
    export type PaymentConfirmedEvent = z.infer<typeof PaymentConfirmedEvent>;
    const WebsocketConnectedEvent: z.ZodObject<{
        topic: z.ZodString;
        payload: z.ZodObject<{
            uid: z.ZodString;
        }, "strip", z.ZodTypeAny, {
            uid: string;
        }, {
            uid: string;
        }>;
    }, "strip", z.ZodTypeAny, {
        topic: string;
        payload: {
            uid: string;
        };
    }, {
        topic: string;
        payload: {
            uid: string;
        };
    }>;
    export type WebsocketConnectedEvent = z.infer<typeof WebsocketConnectedEvent>;
    export type Any = InvoicePaidEvent | InvoiceCreatedEvent | InvoiceCancelledEvent | PaymentConfirmingEvent | PaymentConfirmedEvent | PaymentFailedEvent | WebsocketConnectedEvent;
    export {};
}
export {};
