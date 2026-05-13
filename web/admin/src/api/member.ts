import request from '@/utils/request'

export function getMembers(params?: { keyword?: string; level?: number; page?: number; page_size?: number }) {
  return request.get('/member/members', { params })
}

export function getMember(id: number) {
  return request.get(`/member/members/${id}`)
}

export function createMember(data: { name: string; phone: string; gender?: number; birthday?: string; level?: number; remark?: string }) {
  return request.post('/member/members', data)
}

export function updateMember(id: number, data: any) {
  return request.put(`/member/members/${id}`, data)
}

export function deleteMember(id: number) {
  return request.delete(`/member/members/${id}`)
}

export function rechargeMember(id: number, data: { amount: number; remark?: string }) {
  return request.post(`/member/members/${id}/recharge`, data)
}

export function addPoints(id: number, data: { points: number }) {
  return request.post(`/member/members/${id}/points`, data)
}
