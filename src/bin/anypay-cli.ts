#!/usr/bin/env node

require('dotenv').config()

import { program } from 'commander'

import { authorize, token } from '../lib'

const prompt = require("prompt-async");

program
  .option('-a, --auth-token <token>', 'account access json webtoken')

program
  .command('token')
  .description('get new access token with username, password')
  .action(async (options) => {

    const {email, password} = await prompt.get([{
      name: "email",
      required: true
    }, {
      name: "password",
      required: true,
      hidden: true
    }]);

    let result = await token(email, password)

    console.log(result)

  })

program
  .command('logs [n]')
  .description('tail the logs of activity in your account')
  .action(async (n=0, options) => {

    let client = await authorize(options['auth-token'])

    console.log('authorized')

    let log = await client.logs()

    console.log('logging')

    log.on('log', console.log)

    client.socket.on('authentication.error', (error) => {

      console.error(error)

    })

    client.socket.on('close', () => {

      console.log('close')

    })

    client.socket.on('disconnected', () => {

      console.log('disconnected')

    })

    client.socket.on('error', () => {

      console.log('error')

    })


  })

program.parse(process.argv)

