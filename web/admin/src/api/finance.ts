import request from '@/utils/request'

// 营收概览
export function getRevenueOverview(params: { start_date: string; end_date: string }) {
  return request.get('/order/analytics/overview', { params })
}

// 营收趋势
export function getRevenueTrend(params: { start_date: string; end_date: string; group_by?: string }) {
  return request.get('/order/analytics/trend', { params })
}

// 支出分类
export function getExpenseCategory(params: { start_date: string; end_date: string }) {
  return request.get('/order/analytics/category', { params })
}

// 支出列表
export function getExpenses(params?: { start_date?: string; end_date?: string; category?: string; page?: number; page_size?: number }) {
  return request.get('/order/expenses', { params })
}

// 新增支出
export function createExpense(data: { category: string; amount: number; description?: string; expense_date?: string }) {
  return request.post('/order/expenses', data)
}

// 编辑支出
export function updateExpense(id: number, data: any) {
  return request.put(`/order/expenses/${id}`, data)
}

// 删除支出
export function deleteExpense(id: number) {
  return request.delete(`/order/expenses/${id}`)
}

// ========== 票据管理 ==========

// 票据列表
export function getInvoices(params?: { start_date?: string; end_date?: string; type?: string; page?: number; page_size?: number }) {
  return request.get('/order/invoices', { params })
}

// 票据详情
export function getInvoice(id: number) {
  return request.get(`/order/invoices/${id}`)
}

// 新增票据
export function createInvoice(data: { invoice_no?: string; type: number; amount: number; tax_amount?: number; title: string; tax_no?: string; content?: string; status?: number; invoice_date?: string; remark?: string }) {
  return request.post('/order/invoices', data)
}

// 编辑票据
export function updateInvoice(id: number, data: any) {
  return request.put(`/order/invoices/${id}`, data)
}

// 删除票据
export function deleteInvoice(id: number) {
  return request.delete(`/order/invoices/${id}`)
}
