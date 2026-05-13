import request from '@/utils/request'

// 分类
export function getCategories() {
  return request.get('/menu/categories')
}

export function createCategory(data: { name: string; icon?: string; sort?: number }) {
  return request.post('/menu/categories', data)
}

export function updateCategory(id: number, data: any) {
  return request.put(`/menu/categories/${id}`, data)
}

export function deleteCategory(id: number) {
  return request.delete(`/menu/categories/${id}`)
}

// 菜品
export function getDishes(params?: { category_id?: number; status?: number; page?: number; page_size?: number }) {
  return request.get('/menu/dishes', { params })
}

export function getDish(id: number) {
  return request.get(`/menu/dishes/${id}`)
}

export function createDish(data: any) {
  return request.post('/menu/dishes', data)
}

export function updateDish(id: number, data: any) {
  return request.put(`/menu/dishes/${id}`, data)
}

export function deleteDish(id: number) {
  return request.delete(`/menu/dishes/${id}`)
}
