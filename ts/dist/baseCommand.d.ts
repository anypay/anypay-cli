import { Command, Interfaces } from '@oclif/core';
export type Flags<T extends typeof Command> = Interfaces.InferredFlags<typeof AnypayCommand['baseFlags'] & T['flags']>;
export type Args<T extends typeof Command> = Interfaces.InferredArgs<T['args']>;
export declare abstract class AnypayCommand<T extends typeof Command> extends Command {
    credentials: any;
    static enableJsonFlag: boolean;
    static baseFlags: {
        api_base: Interfaces.OptionFlag<string, Interfaces.CustomOptions>;
        auth_token: Interfaces.OptionFlag<string, Interfaces.CustomOptions>;
    };
    protected flags: Flags<T>;
    protected args: Args<T>;
    init(): Promise<void>;
    protected catch(err: Error & {
        exitCode?: number;
    }): Promise<any>;
    protected finally(_: Error | undefined): Promise<any>;
}
