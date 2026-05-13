import request from '@/utils/request'

export function getSetting(key: string) {
  return request.get(`/user/settings/${key}`)
}

export function saveSetting(key: string, data: any) {
  return request.put(`/user/settings/${key}`, data)
}
