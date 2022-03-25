
import axios from 'axios'

import { EventEmitter } from 'events'

import io, { Socket } from 'socket.io-client'

type Integer = number;

import { API_BASE } from './http'

export enum versions {
  v1 = 'v1',
  v0 = 'v0'
}

export async function token(email: string, password: string, version: versions= versions.v1): Promise<string> {

  switch(version) {

    case versions.v1:

      var resp = await axios({
        method: 'POST',
        url: `${API_BASE}/v1/api/account/login`,
        data: {
          email, password 
        }
      })

      return resp.data.accessToken

    case versions.v0:

      var resp = await axios({
        method: 'POST',
        url: `${API_BASE}/access_tokens`,
        auth: {
          username: email, password 
        }
      })

      return resp.data.uid

    default:
      throw new Error('invalid version')
      break;
  }

}

export async function authorize(token?: string): Promise<Client> {

  if (token) {

  } else {

    token = process.env.ANYPAY_AUTH_TOKEN

  }

  if (!token) {

    throw new Error('NotAuthorized')
  }

  return new Client({ token })

}

class LogStream extends EventEmitter {

  socket: Socket;

  constructor(socket: Socket) {

    super()

    this.socket = socket

  }

  close() {

  }

}

class Client {

  token: string;

  socket: Socket;

  constructor({token}: {token: string}) {

    this.token = token;

    this.socket = io('http://localhost:8090', {
      extraHeaders: {
        Authorization: `Bearer ${token}`
      }
    });

    this.socket.on('connect', () => {

      console.log('connect')

    })


  }

  logs(latest: Integer=0): LogStream {

    return new LogStream(this.socket)

  }



}

import * as payments from './payments'

export { payments }
