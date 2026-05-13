import { request } from '@/utils/request'

export interface CreateOrderReq {
  order_type: number
  table_no?: string
  remark?: string
  items: {
    dish_id: number
    dish_name: string
    dish_image?: string
    spec_name?: string
    extras?: string
    quantity: number
    unit_price: number
  }[]
}

export function createOrder(data: CreateOrderReq) {
  return request({ url: '/order/orders', method: 'POST', data })
}

export function getOrders(params?: { status?: number; page?: number; page_size?: number }) {
  return request({ url: '/order/orders', method: 'GET', data: params })
}

export function getOrder(id: number) {
  return request({ url: `/order/orders/${id}`, method: 'GET' })
}

export function getTables() {
  return request({ url: '/order/tables', method: 'GET' })
}
