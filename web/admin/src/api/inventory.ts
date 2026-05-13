import request from '@/utils/request'

// 原料
export function getIngredients(params?: { category?: string }) {
  return request.get('/inventory/ingredients', { params })
}

export function createIngredient(data: { name: string; unit: string; category?: string }) {
  return request.post('/inventory/ingredients', data)
}

export function updateIngredient(id: number, data: any) {
  return request.put(`/inventory/ingredients/${id}`, data)
}

export function deleteIngredient(id: number) {
  return request.delete(`/inventory/ingredients/${id}`)
}

// 库存
export function getStocks(params?: { warning?: boolean }) {
  return request.get('/inventory/stocks', { params })
}

export function deleteStock(id: number) {
  return request.delete(`/inventory/stocks/${id}`)
}

export function updateStockWarningLine(id: number, warning_line: number) {
  return request.put(`/inventory/stocks/${id}/warning-line`, { warning_line })
}

export function stockIn(data: { ingredient_id: number; quantity: number; cost_price: number; reason?: string; operator?: string }) {
  return request.post('/inventory/stocks/in', data)
}

export function stockOut(data: { ingredient_id: number; quantity: number; reason?: string; operator?: string }) {
  return request.post('/inventory/stocks/out', data)
}

export function adjustStock(data: { ingredient_id: number; new_quantity: number; reason?: string; operator?: string }) {
  return request.post('/inventory/stocks/adjust', data)
}

// 库存预警
export function getWarningStocks() {
  return request.get('/inventory/stocks/warning')
}

// 库存流水
export function getStockLogs(params?: { ingredient_id?: number; page?: number; page_size?: number }) {
  return request.get('/inventory/stock-logs', { params })
}

// BOM
export function getDishBOM(dishId: number) {
  return request.get('/inventory/bom', { params: { dish_id: dishId } })
}

export function setDishBOM(dishId: number, items: { ingredient_id: number; quantity: number }[]) {
  return request.post('/inventory/bom', { dish_id: dishId, items })
}

// 采购建议
export function getPurchaseSuggestions() {
  return request.get('/inventory/purchase-suggestions')
}

// 采购单
export function getPurchaseOrders(params?: { status?: number; page?: number; page_size?: number }) {
  return request.get('/inventory/purchase-orders', { params })
}

export function getPurchaseOrder(id: number) {
  return request.get(`/inventory/purchase-orders/${id}`)
}

export function createPurchaseOrder(data: { supplier?: string; remark?: string; operator?: string; items: { ingredient_id: number; quantity: number; unit_price: number }[] }) {
  return request.post('/inventory/purchase-orders', data)
}

export function auditPurchaseOrder(id: number, approved: boolean) {
  return request.put(`/inventory/purchase-orders/${id}/audit`, { approved })
}

export function receivePurchaseOrder(id: number, data: { receive_date?: string } = {}) {
  return request.put(`/inventory/purchase-orders/${id}/receive`, data)
}
