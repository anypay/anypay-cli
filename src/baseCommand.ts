import {Command, Flags, Interfaces} from '@oclif/core'
import { loadCredentials } from './account'

enum LogLevel {
  debug = 'debug',
  info = 'info',
  warn = 'warn',
  error = 'error',
}

export type Flags<T extends typeof Command> = Interfaces.InferredFlags<typeof AnypayCommand['globalFlags'] & T['flags']>

export abstract class AnypayCommand<T extends typeof Command> extends Command {

    credentials: any;

  // add the --json flag
  static enableJsonFlag = true

  // define flags that can be inherited by any command that extends BaseCommand
  static globalFlags = {
    'log-level': Flags.enum<LogLevel>({
      summary: 'Specify level for logging.',
      options: Object.values(LogLevel),
      helpGroup: 'GLOBAL',
    }),
    api: Flags.string({char: 'a', description: 'API Base URL', default: 'https://api.anypayx.com'})
  }

  protected flags!: Flags<T>

  public async init(): Promise<void> {
    await super.init()

    this.credentials = await loadCredentials()
    const {flags} = await this.parse(this.constructor as Interfaces.Command.Class)
    this.flags = flags
  }

  protected async catch(err: Error & {exitCode?: number}): Promise<any> {
    // add any custom logic to handle errors from the command
    // or simply return the parent class error handling
    return super.catch(err)
  }

  protected async finally(_: Error | undefined): Promise<any> {
    // called after run and catch regardless of whether or not the command errored
    return super.finally(_)
  }
}
