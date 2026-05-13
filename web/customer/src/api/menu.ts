import { request } from '@/utils/request'

export function getCategories() {
  return request({ url: '/menu/categories', method: 'GET' })
}

export function getDishes(params?: { category_id?: number; status?: number; page?: number; page_size?: number }) {
  return request({ url: '/menu/dishes', method: 'GET', data: params })
}

export function getDish(id: number) {
  return request({ url: `/menu/dishes/${id}`, method: 'GET' })
}
