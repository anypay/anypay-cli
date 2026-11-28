"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
const core_1 = require("@oclif/core");
const account_1 = require("../account");
const axios = require('axios');
const baseCommand_1 = require("../baseCommand");
class Login extends baseCommand_1.AnypayCommand {
    async run() {
        const { args, flags } = await this.parse(Login);
        let { email, password } = flags;
        if (!email) {
            email = await core_1.ux.prompt('What is your anypay account email address?');
        }
        if (this.credentials && this.credentials.email === email) {
            this.log(`Already signed in as ${this.credentials.email}`);
            return;
        }
        if (!password) {
            password = await core_1.ux.prompt('What is your password? (hidden)', { type: 'hide' });
        }
        try {
            const result = await axios.post(`${flags.api}/access_tokens`, {}, {
                auth: {
                    username: email,
                    password,
                },
            });
            if (result.status === 401) {
                this.log('Invalid Email or Password');
                return { error: 'unauthorized' };
            }
            if (result.status !== 200) {
                this.log('Unknown Error Signing In');
                return result.data;
            }
            const result2 = await axios.post(`${flags.api}/v1/api/account/login`, {
                email,
                password,
            });
            if (result2.status === 401) {
                this.log('Invalid Email or Password');
                return { error: 'unauthorized' };
            }
            if (result2.status !== 200) {
                this.log('Unknown Error Signing In');
                return result2.data;
            }
            const credentials = {
                email: result.data.email,
                account_id: result.data.account_id,
                accessToken: {
                    uid: result.data.uid,
                    jwt: result2.data.accessToken,
                },
            };
            await (0, account_1.saveAccountCredentials)(credentials);
            this.log(`Signed in to Anypay as ${credentials.email}`);
            return credentials;
        }
        catch (error) {
            this.error(error);
            return { error: error.message };
        }
    }
}
exports.default = Login;
Login.description = 'Authenticates with an anypay server and save your account access tokens';
Login.enableJsonFlag = true;
Login.examples = [
    'anypay-cli login --email=ops@anypayx.com',
];
Login.flags = {
    email: core_1.Flags.string({ char: 'e', description: 'Existing Anypay Account Email Address', required: false }),
    password: core_1.Flags.string({ char: 'p', description: 'Anypay Account Password', required: false }),
    api: core_1.Flags.string({ char: 'a', description: 'API Base URL', default: 'https://api.anypayx.com' }),
};
