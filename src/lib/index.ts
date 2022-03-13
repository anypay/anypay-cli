
import axios from 'axios'

import { EventEmitter } from 'events'

import io, { Socket } from 'socket.io-client'

type Integer = number;

export async function token(email: string, password: string): Promise<string> {

  let resp = await axios({
    method: 'POST',
    url: 'https://api.anypayinc.com/v1/api/account/login',
    data: {
      email, password 
    }
  })

  return resp.data.accessToken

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

    this.socket = io('http://localhost:8001', {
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

