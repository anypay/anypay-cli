import { AnypayCommand } from '../../baseCommand';
export default class SubscribeApp extends AnypayCommand<typeof SubscribeApp> {
    static description: string;
    static enableJsonFlag: boolean;
    static examples: string[];
    static flags: {
        websocket_url: import("@oclif/core/lib/interfaces").OptionFlag<string, import("@oclif/core/lib/interfaces").CustomOptions>;
        auth_token: import("@oclif/core/lib/interfaces").OptionFlag<string, import("@oclif/core/lib/interfaces").CustomOptions>;
    };
    run(): Promise<any>;
}
