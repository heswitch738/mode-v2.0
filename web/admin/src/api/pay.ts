import request from '@/utils/request'

export function createPayment(data: { order_no: string; amount: number; channel: string }) {
  return request.post('/pay/create', data)
}

export function getPaymentStatus(orderNo: string) {
  return request.get(`/pay/status/${orderNo}`)
}

// 查询已启用的支付渠道
export function getEnabledChannels() {
  return request.get('/pay/channels')
}

// 支付渠道配置管理
export function getChannelConfigs() {
  return request.get('/pay/channel-configs')
}

export function createChannelConfig(data: any) {
  return request.post('/pay/channel-configs', data)
}

export function updateChannelConfig(id: number, data: any) {
  return request.put(`/pay/channel-configs/${id}`, data)
}

export function deleteChannelConfig(id: number) {
  return request.delete(`/pay/channel-configs/${id}`)
}
