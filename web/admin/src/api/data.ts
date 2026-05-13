import request from '@/utils/request'

export function getOverview(params?: { period?: string }) {
  return request.get('/data/overview', { params })
}

export function getRevenueTrend(params?: { period?: string; days?: number }) {
  return request.get('/data/revenue', { params })
}

export function getDishRanking(params?: { period?: string; limit?: number }) {
  return request.get('/data/dishes', { params })
}

export function getCategoryBreakdown(params?: { period?: string }) {
  return request.get('/data/categories', { params })
}

export function getOrderTypeBreakdown(params?: { period?: string }) {
  return request.get('/data/order-types', { params })
}
