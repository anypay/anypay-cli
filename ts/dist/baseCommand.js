"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.AnypayCommand = void 0;
const core_1 = require("@oclif/core");
var LogLevel;
(function (LogLevel) {
    LogLevel["debug"] = "debug";
    LogLevel["info"] = "info";
    LogLevel["warn"] = "warn";
    LogLevel["error"] = "error";
})(LogLevel || (LogLevel = {}));
class AnypayCommand extends core_1.Command {
    async init() {
        await super.init();
        const { args, flags } = await this.parse({
            flags: this.ctor.flags,
            baseFlags: super.ctor.baseFlags,
            enableJsonFlag: this.ctor.enableJsonFlag,
            args: this.ctor.args,
            strict: this.ctor.strict,
        });
        this.flags = flags;
        this.args = args;
    }
    async catch(err) {
        // add any custom logic to handle errors from the command
        // or simply return the parent class error handling
        return super.catch(err);
    }
    async finally(_) {
        // called after run and catch regardless of whether or not the command errored
        return super.finally(_);
    }
}
exports.AnypayCommand = AnypayCommand;
// add the --json flag
AnypayCommand.enableJsonFlag = true;
// define flags that can be inherited by any command that extends BaseCommand
AnypayCommand.baseFlags = {
    api_base: core_1.Flags.string({ char: 'a', description: 'API Base URL', default: 'https://api.anypayx.com' }),
    auth_token: core_1.Flags.string({ char: 't', description: 'API Auth Token', default: '' })
};
