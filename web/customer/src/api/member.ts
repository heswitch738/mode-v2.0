import { request } from '@/utils/request'

export function customerLogin(data: { phone: string }) {
  return request({ url: '/member/customer/login', method: 'POST', data })
}

export function getCustomerProfile() {
  return request({ url: '/member/customer/profile', method: 'GET' })
}

export function wxLogin(data: { code: string }) {
  return request<{ openid: string }>({ url: '/member/wx/login', method: 'POST', data })
}

export function wxPhone(data: { openid: string; code: string; encrypted_data: string; iv: string }) {
  return request({ url: '/member/wx/phone', method: 'POST', data })
}
