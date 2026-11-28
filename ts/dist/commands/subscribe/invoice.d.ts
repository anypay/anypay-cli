import { AnypayCommand } from '../../baseCommand';
export default class CreateInvoice extends AnypayCommand<typeof CreateInvoice> {
    static description: string;
    static enableJsonFlag: boolean;
    static examples: string[];
    static flags: {
        value: import("@oclif/core/lib/interfaces").OptionFlag<string, import("@oclif/core/lib/interfaces").CustomOptions>;
        webhook_url: import("@oclif/core/lib/interfaces").OptionFlag<string | undefined, import("@oclif/core/lib/interfaces").CustomOptions>;
        redirect_url: import("@oclif/core/lib/interfaces").OptionFlag<string | undefined, import("@oclif/core/lib/interfaces").CustomOptions>;
        memo: import("@oclif/core/lib/interfaces").OptionFlag<string | undefined, import("@oclif/core/lib/interfaces").CustomOptions>;
    };
    run(): Promise<any>;
}
