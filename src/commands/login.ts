import {Command, Flags, CliUx} from '@oclif/core'

import { init } from 'anypay'

import Anypay from 'anypay'

import { saveAccountCredentials } from '../account'

const axios = require('axios')

import { AnypayCommand } from '../baseCommand'

export default class Login extends AnypayCommand<typeof Login> {
  static description = 'Authenticates with an anypay server and save your account access tokens'

  public static enableJsonFlag = true

  static examples = [
    `anypay login --email=ops@anypayx.com`
  ]

  static flags = {
    email: Flags.string({char: 'e', description: 'Existing Anypay Account Email Address', required: false}),
    password: Flags.string({char: 'p', description: 'Anypay Account Password', required: false}),
    api: Flags.string({char: 'a', description: 'API Base URL', default: 'https://api.anypayx.com'})
  }

  static args = []

  async run(): Promise<any> {

    const {args, flags} = await this.parse(Login)

    var { email, password } = flags

    if (!email) {
      email = await CliUx.ux.prompt('What is your anypay account email address?')
    }

    if (this.credentials && this.credentials.email === email) {
      this.log(`Already signed in as ${this.credentials.email}`)

      return 
    }

    if (!password) {
      password = await CliUx.ux.prompt('What is your password? (hidden)', {type: 'hide'})
    }

    try {

      const result = await axios.post(`${flags.api}/access_tokens`, {}, {
        auth: {
          username: email,
          password
        }
      })

      if (result.status === 401) {

        this.log("Invalid Email or Password")

        return { error: "unauthorized" }
      }

      if (result.status !== 200) {

        this.log("Unknown Error Signing In")

        return result.data

      }

      const result2 = await axios.post(`${flags.api}/v1/api/account/login`, {
        email,
        password
      })

      if (result2.status === 401) {

        this.log("Invalid Email or Password")

        return { error: "unauthorized" }
      }

      if (result2.status !== 200) {

        this.log("Unknown Error Signing In")

        return result2.data

      }

      const credentials = {
        email: result.data.email,
        account_id: result.data.account_id,
        accessToken: {
          uid: result.data.uid,
          jwt: result2.data.accessToken
        }
      }

      await saveAccountCredentials(credentials)

      this.log(`Signed in to Anypay as ${credentials.email}`)
      
      return credentials

    } catch(error: any) {

      this.error(error)

      return { error: error.message }
      

    }

  }
}
