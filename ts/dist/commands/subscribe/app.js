"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
const core_1 = require("@oclif/core");
const baseCommand_1 = require("../../baseCommand");
const client_1 = require("@anypay/client");
class SubscribeApp extends baseCommand_1.AnypayCommand {
    async run() {
        try {
            const { flags } = await this.parse(SubscribeApp);
            const { auth_token, websocket_url } = flags;
            const subscribeOptions = {
                websocket: {
                    auth: {
                        token: auth_token
                    }
                }
            };
            if (websocket_url) {
                subscribeOptions.websocket.url = websocket_url;
            }
            (0, client_1.subscribe)(subscribeOptions)
                .onInvoiceCreated((event) => {
                console.log(JSON.stringify(event));
            })
                .onInvoiceCancelled((event) => {
                console.log(JSON.stringify(event));
            })
                .onInvoicePaid((event) => {
                console.log(JSON.stringify(event));
            })
                .onPaymentConfirming((event) => {
                console.log(JSON.stringify(event));
            })
                .onPaymentConfirmed((event) => {
                console.log(JSON.stringify(event));
            })
                .onPaymentFailed((event) => {
                console.log(JSON.stringify(event));
            })
                .onWebsocketConnected((event) => {
                console.log(JSON.stringify(event));
            })
                .onError((error) => {
                console.error(error);
            });
        }
        catch (error) {
            this.error(error.message);
        }
    }
}
exports.default = SubscribeApp;
SubscribeApp.description = 'Subscribe to Event Stream for a Specific Anypay App';
SubscribeApp.enableJsonFlag = true;
SubscribeApp.examples = [
    `anypay-cli subscribe app --auth_token=YOUR_AUTH_TOKEN | jq`
];
SubscribeApp.flags = {
    websocket_url: core_1.Flags.string({
        char: 'w',
        long: 'websocket-url',
        description: 'URL of Anypay websocket server to connect',
        required: false,
        default: "wss://wss.anypayx.com"
    }),
    auth_token: core_1.Flags.string({
        char: 't',
        long: 'auth-token',
        description: 'Auth token for your anypay app (such as wallet bot app, etc)',
        required: true
    })
};
