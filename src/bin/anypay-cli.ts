#!/usr/bin/env node

require('dotenv').config()

import { program } from 'commander'

import { authorize, token, versions } from '../lib'

import { listPayments } from '../lib/payments'
import { listEvents } from '../lib/events'

import { readFileSync } from 'fs'

const prompt = require("prompt-async");

program
  .option('-a, --auth-token <token>', 'account access json webtoken')
  .option('-v, --version <version>', 'version of api to access: v1 or v0')

program
  .command('token')
  .description('get new access token with username, password')
  .action(async () => {

    const {email, password} = await prompt.get([{
      name: "email",
      required: true
    }, {
      name: "password",
      required: true,
      hidden: true
    }]);

    let version = program.opts().version || versions.v1

    let result = await token(email, password, version)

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

    client.socket.on('authentication.error', (error: Error) => {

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

function loadCredentials() {
  // look for --auth-token program option
  // look in $HOME/.anypay/auth.json
}

program
  .command('listpayments')
  .description('list all payments received by my account')
  .action(async (options) => {

    //let client = await authorize(options['auth-token'])

    let { jwt } = JSON.parse(readFileSync(`${process.env.HOME}/.anypay/auth.json`).toString())

    console.log(jwt)

    let { payments } = await listPayments(jwt)

    for (let payment of payments) {

      console.log(payment)

    }

  })

program
  .command('listevents')
  .description('list all events occurred for an account')
  .action(async (options) => {

    let { jwt } = JSON.parse(readFileSync(`${process.env.HOME}/.anypay/auth.json`).toString())

    let { events } = await listEvents(jwt)

    for (let event of events) {

      console.log(events)

    }

  })

program.parse(process.argv)

