import { AnypayCommand } from '../baseCommand';
export default class Login extends AnypayCommand<typeof Login> {
    static description: string;
    static enableJsonFlag: boolean;
    static examples: string[];
    static flags: {
        email: import("@oclif/core/lib/interfaces").OptionFlag<string | undefined, import("@oclif/core/lib/interfaces").CustomOptions>;
        password: import("@oclif/core/lib/interfaces").OptionFlag<string | undefined, import("@oclif/core/lib/interfaces").CustomOptions>;
        api: import("@oclif/core/lib/interfaces").OptionFlag<string, import("@oclif/core/lib/interfaces").CustomOptions>;
    };
    run(): Promise<any>;
}
