import {Command, Flags, CliUx} from '@oclif/core'

import { logout } from '../account'
import { AnypayCommand } from '../baseCommand'

const axios = require('axios')

  export default class Logout extends AnypayCommand<typeof Logout> {
  static description = 'Removes account access tokens from local config file'

  public static enableJsonFlag = true

  static examples = [
    `anypay logout`
  ]

  static args = []

  async run(): Promise<any> {

    const {args, flags} = await this.parse(Logout)

    logout()

    this.log('Cleared local anypay credentials successfully')

    return { success: true }

  }
}
