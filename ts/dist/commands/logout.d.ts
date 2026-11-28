import { AnypayCommand } from '../baseCommand';
export default class Logout extends AnypayCommand<typeof Logout> {
    static description: string;
    static enableJsonFlag: boolean;
    static examples: string[];
    run(): Promise<any>;
}
