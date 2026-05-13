import { request } from '@/utils/request'

export function createPayment(data: { order_no: string; amount: number; channel: string }) {
  return request({ url: '/pay/create', method: 'POST', data })
}

export function getPaymentStatus(orderNo: string) {
  return request({ url: `/pay/status/${orderNo}`, method: 'GET' })
}
