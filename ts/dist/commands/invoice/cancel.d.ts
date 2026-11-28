import { AnypayCommand } from '../../baseCommand';
export default class CancelInvoice extends AnypayCommand<typeof CancelInvoice> {
    static description: string;
    static enableJsonFlag: boolean;
    static examples: string[];
    static flags: {
        uid: import("@oclif/core/lib/interfaces").OptionFlag<string, import("@oclif/core/lib/interfaces").CustomOptions>;
    };
    run(): Promise<any>;
}
