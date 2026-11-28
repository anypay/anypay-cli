"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
const core_1 = require("@oclif/core");
const client_1 = require("@anypay/client");
const client_2 = require("@anypay/client");
const QRCode = require('qrcode-terminal');
const axios = require('axios');
class RequestSimple extends core_1.Command {
    async run() {
        const { args, flags } = await this.parse(RequestSimple);
        var anypay = client_2.default;
        const options = {};
        if (flags.webhook_url) {
            options['webhook_url'] = flags.webhook_url;
            options['redirect_url'] = flags.redirect_url;
            options['memo'] = flags.memo;
        }
        if (flags.url && flags.apikey) {
            anypay = (0, client_1.app)({
                apiBase: flags.url,
                apiKey: flags.apiKey
            });
        }
        else if (flags.url) {
            anypay = (0, client_1.app)({
                apiBase: flags.url,
            });
        }
        else if (flags.apikey) {
            anypay = (0, client_1.app)({
                apiKey: flags.apikey,
            });
        }
        const result = await anypay.request([{
                currency: flags.asset,
                to: [{
                        address: flags.to,
                        amount: parseFloat(flags.value),
                        currency: flags.denomination
                    }]
            }], options);
        const keys = Object.keys(result);
        const rows = keys.map((row) => {
            return {
                key: row,
                value: result[row]
            };
        });
        QRCode.generate(result.uri, (qrcode) => {
            this.log(qrcode);
            core_1.ux.table(rows, {
                key: {
                    minWidth: 7,
                },
                value: {
                    minWidth: 7
                }
            }, {
                printLine: this.log.bind(this),
                ...flags, // parsed flags
            });
        });
        return result;
    }
}
exports.default = RequestSimple;
RequestSimple.description = 'Request Payment for a Specific Coin to a Single Address';
RequestSimple.enableJsonFlag = true;
RequestSimple.examples = [
    `anypay-cli request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989`,
];
RequestSimple.flags = {
    asset: core_1.Flags.string({ char: 'a', description: 'BSV, DASH, USDC, etc', required: true }),
    chain: core_1.Flags.string({ char: 'c', description: 'BSV, MATIC, SOL, etc', required: true }),
    denomination: core_1.Flags.string({ char: 'd', description: 'USD, EUR, JPY, CNY, etc', required: false, default: 'USD' }),
    value: core_1.Flags.string({ char: 'v', description: 'Amount to collect in terms of denomination', required: true }),
    to: core_1.Flags.string({ char: 't', description: 'Address or script to receive payment', required: true }),
    webhook_url: core_1.Flags.string({ char: 'w', description: 'URL to send invoice update webhook events', required: false }),
    redirect_url: core_1.Flags.string({ char: 'r', description: 'URL to redirect paying user in the web checkout', required: false }),
    memo: core_1.Flags.string({ char: 'm', description: 'Memo to be displayed in supported wallets', required: false }),
    url: core_1.Flags.string({ char: 'u', description: 'URL of Anypay API for Self-Hosting or Development', required: false }),
    apikey: core_1.Flags.string({ char: 'k', description: 'Anypay API Key', required: false })
};
