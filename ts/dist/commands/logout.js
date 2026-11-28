"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
const account_1 = require("../account");
const baseCommand_1 = require("../baseCommand");
class Logout extends baseCommand_1.AnypayCommand {
    async run() {
        const { args, flags } = await this.parse(Logout);
        (0, account_1.logout)();
        this.log('Cleared local anypay credentials successfully');
        return { success: true };
    }
}
exports.default = Logout;
Logout.description = 'Removes account access tokens from local config file';
Logout.enableJsonFlag = true;
Logout.examples = [
    'anypay-cli logout',
];
