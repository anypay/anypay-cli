
import axios from 'axios'

import { API_BASE } from './http'
interface Event {
  currency: string;
  createdAt: Date;
  amount: string;
  txid: string;
  outputs: [];
}

interface ListEventsResponse {
  events: any[];
}

export async function listEvents(token: string): Promise<ListEventsResponse> {

  console.log(API_BASE)

  var resp = await axios({
    method: 'GET',
    url: `${API_BASE}/v1/api/account/events`,
    headers: {
      'authorization': `Bearer ${token}`
    }
  })

  return resp.data

}

