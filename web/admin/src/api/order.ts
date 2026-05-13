import request from '@/utils/request'

// 订单
export function getOrders(params?: { status?: number; order_type?: number; page?: number; page_size?: number }) {
  return request.get('/order/orders', { params })
}

export function getOrder(id: number) {
  return request.get(`/order/orders/${id}`)
}

export function createOrder(data: any) {
  return request.post('/order/orders', data)
}

export function updateOrderStatus(id: number, status: number) {
  return request.put(`/order/orders/${id}/status`, { status })
}

export function payOrder(id: number, payChannel: string) {
  return request.post(`/order/orders/${id}/pay`, { pay_channel: payChannel })
}

export function getOrderLogs(orderId: number) {
  return request.get(`/order/orders/${orderId}/logs`)
}

// 桌台
export function getTables() {
  return request.get('/order/tables')
}

// 排队
export function getQueues(params?: { status?: number }) {
  return request.get('/order/queues', { params })
}

export function createQueue(data: { phone?: string; people_count?: number }) {
  return request.post('/order/queues', data)
}

export function callQueue(id: number) {
  return request.put(`/order/queues/${id}/call`)
}

export function seatQueue(id: number) {
  return request.put(`/order/queues/${id}/seat`)
}

export function cancelQueue(id: number) {
  return request.put(`/order/queues/${id}/cancel`)
}

// 桌台管理
export function createTable(data: { table_no: string; capacity?: number; area?: string }) {
  return request.post('/order/tables', data)
}

export function updateTable(id: number, data: any) {
  return request.put(`/order/tables/${id}`, data)
}

export function deleteTable(id: number) {
  return request.delete(`/order/tables/${id}`)
}

// 统计
export function getOrderStatistics(params?: { period?: string }) {
  return request.get('/order/statistics', { params })
}

export function getDailyRevenue(params?: { days?: number }) {
  return request.get('/order/statistics/daily', { params })
}

export function getTopDishes(params?: { limit?: number }) {
  return request.get('/order/statistics/dishes', { params })
}
