"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
const core_1 = require("@oclif/core");
const account_1 = require("../../account");
const baseCommand_1 = require("../../baseCommand");
const axios_1 = require("axios");
class CreateInvoice extends baseCommand_1.AnypayCommand {
    async run() {
        try {
            const { args, flags } = await this.parse(CreateInvoice);
            const credentials = await (0, account_1.loadCredentials)();
            core_1.ux.action.start('Creating new invoice');
            const params = {
                value: flags.value
            };
            if (flags.webhook_url) {
                params.webhook_url = flags.webhook_url;
            }
            const { data: { invoice } } = await axios_1.default.post(`${flags.api_base}/invoices`, params, {
                auth: {
                    username: credentials.accessToken.uid,
                    password: ''
                }
            });
            core_1.ux.action.stop();
            const data = {
                ...invoice,
                payment_options: invoice.payment_options.map((option) => option.currency).join(', ')
            };
            const keys = Object.keys(data);
            const rows = keys.map((row) => {
                return {
                    key: row,
                    value: data[row]
                };
            });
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
            return invoice;
        }
        catch (error) {
            console.log(error);
            this.error(error.message);
        }
    }
}
exports.default = CreateInvoice;
CreateInvoice.description = 'Request Payment for a Specific Coin to a Single Address';
CreateInvoice.enableJsonFlag = true;
CreateInvoice.examples = [
    `anypay-cli request simple --chain MATIC --currency USDC --denomination=USD --amount=52.00 --address=0xA77547a3fB82a5Fa4DB408144870B69c70906989`,
];
CreateInvoice.flags = {
    value: core_1.Flags.string({ char: 'v', description: 'Amount to collect in terms of denomination', required: true }),
    webhook_url: core_1.Flags.string({ char: 'w', description: 'URL to send invoice update webhook events', required: false }),
    redirect_url: core_1.Flags.string({ char: 'r', description: 'URL to redirect paying user in the web checkout', required: false }),
    memo: core_1.Flags.string({ char: 'm', description: 'Memo to be displayed in supported wallets', required: false })
};
