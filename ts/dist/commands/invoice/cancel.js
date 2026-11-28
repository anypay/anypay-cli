"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
const core_1 = require("@oclif/core");
const account_1 = require("../../account");
const baseCommand_1 = require("../../baseCommand");
const axios_1 = require("axios");
class CancelInvoice extends baseCommand_1.AnypayCommand {
    async run() {
        try {
            const { args, flags } = await this.parse(CancelInvoice);
            const credentials = await (0, account_1.loadCredentials)();
            core_1.ux.action.start('Cancelling new invoice');
            const { data: { invoice } } = await axios_1.default.delete(`${flags.api_base}/invoices/${flags.uid}`, {
                auth: {
                    username: credentials.accessToken.uid,
                    password: '',
                },
            });
            core_1.ux.action.stop();
            this.log('Invoice Cancelled');
        }
        catch (error) {
            console.log(error);
            this.error(error.message);
        }
    }
}
exports.default = CancelInvoice;
CancelInvoice.description = 'Request Payment for a Specific Coin to a Single Address';
CancelInvoice.enableJsonFlag = true;
CancelInvoice.examples = [
    'anypay-cli invoice cancel --uid=INVOICE_UID',
];
CancelInvoice.flags = {
    uid: core_1.Flags.string({ char: 'u', description: 'UID of invoice to cancel', required: true }),
};
