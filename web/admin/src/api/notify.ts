import request from '@/utils/request'

export function getNotifications(params?: { page?: number; page_size?: number }) {
  return request.get('/notify/list', { params })
}

export function markRead(id: number) {
  return request.put(`/notify/read/${id}`)
}

export function markAllRead() {
  return request.put('/notify/read-all')
}

export function getUnreadCount() {
  return request.get('/notify/unread-count')
}
