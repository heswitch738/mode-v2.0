import request from '@/utils/request'
import axios from 'axios'

// 大屏展示（公开接口，不需要登录）
export function getDisplaySign(id: number) {
  return axios.get(`/api/signage/display/${id}`).then(r => r.data?.data)
}

export function getDisplayMenu(signId: number, categoryId?: number) {
  const params: any = { page: 1, page_size: 200, status: 1 }
  if (categoryId) params.category_id = categoryId
  return axios.get('/api/menu/dishes', { params }).then(r => r.data?.data?.list || [])
}

// 招牌
export function getSigns(params?: { page?: number; page_size?: number }) {
  return request.get('/signage/signs', { params })
}

export function getSign(id: number) {
  return request.get(`/signage/signs/${id}`)
}

export function createSign(data: { name: string; location?: string; template_type?: string; category_id?: number; refresh_interval?: number }) {
  return request.post('/signage/signs', data)
}

export function updateSign(id: number, data: any) {
  return request.put(`/signage/signs/${id}`, data)
}

export function deleteSign(id: number) {
  return request.delete(`/signage/signs/${id}`)
}

// 内容项
export function getSlides(signId: number) {
  return request.get(`/signage/signs/${signId}/slides`)
}

export function createSlide(signId: number, data: { title?: string; content?: string; image_url?: string; link_url?: string; duration?: number; sort?: number }) {
  return request.post(`/signage/signs/${signId}/slides`, data)
}

export function updateSlide(signId: number, slideId: number, data: any) {
  return request.put(`/signage/signs/${signId}/slides/${slideId}`, data)
}

export function deleteSlide(signId: number, slideId: number) {
  return request.delete(`/signage/signs/${signId}/slides/${slideId}`)
}
