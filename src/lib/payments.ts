
import axios from 'axios'

import { API_BASE } from './http'

interface Payment {
  currency: string;
  createdAt: Date;
  amount: string;
  txid: string;
  outputs: [];
}

interface ListPaymentsResponse {
  payments: Payment[];
}

export async function listPayments(token: string): Promise<ListPaymentsResponse> {

  console.log(API_BASE)

  var resp = await axios({
    method: 'GET',
    url: `${API_BASE}/v1/api/account/payments`,
    headers: {
      'authorization': `Bearer ${token}`
    }
  })

  return resp.data

}

