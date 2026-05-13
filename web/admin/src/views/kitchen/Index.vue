<template>
  <div class="kitchen" ref="kitchenRef">
    <!-- 顶部栏 -->
    <div class="top-bar">
      <div class="brand">
        <span class="brand-icon">M</span>
        <span class="brand-text">mode 厨房显示</span>
      </div>
      <div class="stats">
        <span class="stat-item pending">待制作 <strong>{{ countByStatus(1) }}</strong></span>
        <span class="stat-item cooking">制作中 <strong>{{ countByStatus(2) }}</strong></span>
        <span class="stat-item ready">待出餐 <strong>{{ countByStatus(3) }}</strong></span>
      </div>
      <div class="top-right">
        <span class="time">{{ currentTime }}</span>
        <button class="btn-fullscreen" @click="toggleFullscreen">
          {{ isFullscreen ? '退出全屏' : '全屏' }}
        </button>
      </div>
    </div>

    <!-- 双屏内容 -->
    <div class="screens">
      <!-- 左屏：订单信息 -->
      <div class="screen screen-orders">
        <div class="screen-title">
          <span class="title-icon">📋</span>
          <span>订单信息</span>
        </div>
        <div class="order-grid">
          <div
            v-for="order in orders"
            :key="order.id"
            :class="['order-card', `status-${order.status}`, { urgent: isUrgent(order) }]"
          >
            <div class="card-head">
              <div class="order-no">#{{ order.order_no?.slice(-6) }}</div>
              <div class="tags">
                <span v-if="order.table_no" class="tag table">{{ order.table_no }}号桌</span>
                <span class="tag type">{{ orderTypeText(order.order_type) }}</span>
              </div>
              <div class="time-ago" :class="{ 'time-urgent': isUrgent(order) }">{{ timeAgo(order.created_at) }}</div>
            </div>

            <div class="items">
              <div v-for="item in order.items" :key="item.id" class="item-row">
                <span class="item-name">{{ item.dish_name }}</span>
                <span v-if="item.spec_name" class="item-spec">{{ item.spec_name }}</span>
                <span class="item-qty">x{{ item.quantity }}</span>
              </div>
            </div>

            <div v-if="order.remark" class="remark">{{ order.remark }}</div>

            <div class="actions">
              <button v-if="order.status === 1" class="btn btn-start" @click="updateStatus(order.id, 2)">
                开始制作
              </button>
              <button v-if="order.status === 2" class="btn btn-ready" @click="updateStatus(order.id, 3)">
                出餐完成
              </button>
              <button v-if="order.status === 3" class="btn btn-done" @click="updateStatus(order.id, 4)">
                已取餐
              </button>
            </div>
          </div>

          <div v-if="orders.length === 0" class="empty">暂无待处理订单</div>
        </div>
      </div>

      <!-- 右屏：备菜信息 -->
      <div class="screen screen-prep">
        <div class="screen-title">
          <span class="title-icon">🥬</span>
          <span>备菜清单</span>
          <span class="prep-count">共 {{ prepItems.length }} 种原料</span>
        </div>
        <div class="prep-grid">
          <div v-for="item in prepItems" :key="item.name" class="prep-card">
            <div class="prep-name">{{ item.name }}</div>
            <div class="prep-qty">
              <span class="prep-num">{{ item.totalQty }}</span>
              <span class="prep-unit">{{ item.unit }}</span>
            </div>
            <div class="prep-dishes">
              <span v-for="d in item.dishes" :key="d" class="prep-dish-tag">{{ d }}</span>
            </div>
          </div>

          <div v-if="prepItems.length === 0" class="empty">暂无需备菜</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { getOrders, updateOrderStatus } from '@/api/order'
import { getDishBOM } from '@/api/inventory'

interface OrderItem {
  id: number
  dish_id: number
  dish_name: string
  spec_name: string
  quantity: number
}

interface Order {
  id: number
  order_no: string
  table_no: string
  order_type: number
  status: number
  items: OrderItem[]
  remark: string
  created_at: string
}

interface BOMItem {
  ingredient_id: number
  quantity: number
  ingredient?: { name: string; unit: string }
}

const orders = ref<Order[]>([])
const bomMap = reactive<Record<number, BOMItem[]>>({})
const currentTime = ref('')
const isFullscreen = ref(false)
let timer: number | null = null
let refreshTimer: number | null = null

const kitchenRef = ref<HTMLElement>()

const toggleFullscreen = () => {
  const el = kitchenRef.value || document.documentElement
  if (!document.fullscreenElement) {
    el.requestFullscreen()
  } else {
    document.exitFullscreen()
  }
}

const onFullscreenChange = () => {
  isFullscreen.value = !!document.fullscreenElement
}

const countByStatus = (status: number) => orders.value.filter(o => o.status === status).length
const orderTypeText = (type: number) => ({ 1: '堂食', 2: '外卖', 3: '自提' }[type] || '未知')

const timeAgo = (dateStr: string) => {
  const diff = Date.now() - new Date(dateStr).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return '刚刚'
  if (mins < 60) return `${mins}分钟`
  return `${Math.floor(mins / 60)}小时${mins % 60}分`
}

const isUrgent = (order: Order) => {
  const diff = Date.now() - new Date(order.created_at).getTime()
  return diff > 15 * 60000 && order.status < 3
}

// 汇总备菜清单
const prepItems = computed(() => {
  const map: Record<string, { name: string; totalQty: number; unit: string; dishes: Set<string> }> = {}

  for (const order of orders.value) {
    if (order.status >= 4) continue
    for (const item of order.items) {
      const boms = bomMap[item.dish_id]
      if (!boms) continue
      for (const bi of boms) {
        const key = bi.ingredient?.name || `id_${bi.ingredient_id}`
        if (!map[key]) {
          map[key] = { name: bi.ingredient?.name || '未知', totalQty: 0, unit: bi.ingredient?.unit || '', dishes: new Set() }
        }
        map[key].totalQty += bi.quantity * item.quantity
        map[key].dishes.add(item.dish_name)
      }
    }
  }

  return Object.values(map)
    .map(i => ({ ...i, totalQty: Number(i.totalQty.toFixed(1)), dishes: Array.from(i.dishes) }))
    .sort((a, b) => b.totalQty - a.totalQty)
})

const updateTime = () => {
  currentTime.value = new Date().toLocaleTimeString('zh-CN')
}

const loadBOM = async (dishIds: number[]) => {
  const newIds = dishIds.filter(id => id && !bomMap[id])
  for (const id of newIds) {
    try {
      const res: any = await getDishBOM(id)
      bomMap[id] = res?.data || res || []
    } catch {
      bomMap[id] = []
    }
  }
}

const loadOrders = async () => {
  try {
    const statuses = [1, 2, 3]
    const results = await Promise.all(
      statuses.map(s => getOrders({ status: s, page_size: 50 }))
    )

    const all: Order[] = []
    for (const res of results) {
      const data = (res as any)?.data || res
      all.push(...(data?.list || []))
    }

    orders.value = all.sort((a, b) =>
      new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
    )

    const dishIds = new Set<number>()
    for (const order of orders.value) {
      for (const item of order.items) {
        dishIds.add(item.dish_id)
      }
    }
    loadBOM(Array.from(dishIds))
  } catch (err) {
    console.error('Failed to load orders:', err)
  }
}

const updateStatus = async (id: number, status: number) => {
  try {
    await updateOrderStatus(id, status)
    loadOrders()
  } catch {}
}

onMounted(() => {
  updateTime()
  timer = window.setInterval(updateTime, 1000)
  refreshTimer = window.setInterval(loadOrders, 10000)
  loadOrders()
  document.addEventListener('fullscreenchange', onFullscreenChange)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
  if (refreshTimer) clearInterval(refreshTimer)
  document.removeEventListener('fullscreenchange', onFullscreenChange)
})
</script>

<style scoped>
.kitchen {
  height: calc(100vh - 110px);
  display: flex;
  flex-direction: column;
  background: var(--bg-page);
}

.kitchen:fullscreen {
  height: 100vh;
}


/* 顶部栏 */
.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  background: var(--bg-header);
  color: #fff;
  flex-shrink: 0;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-icon {
  width: 32px;
  height: 32px;
  background: var(--color-primary);
  color: #fff;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: bold;
}

.brand-text {
  font-size: 16px;
  font-weight: 600;
}

.stats {
  display: flex;
  gap: 20px;
}

.stat-item {
  font-size: 13px;
  color: #aaa;
  padding: 4px 12px;
  border-radius: 6px;
  background: rgba(255,255,255,0.06);
}

.stat-item strong {
  font-size: 18px;
  margin-left: 6px;
}

.stat-item.pending strong { color: var(--color-warning); }
.stat-item.cooking strong { color: var(--color-primary); }
.stat-item.ready strong { color: var(--color-success); }

.top-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.time {
  font-size: 14px;
  color: #aaa;
  font-variant-numeric: tabular-nums;
}

.btn-fullscreen {
  padding: 6px 16px;
  background: rgba(255,255,255,0.15);
  color: #fff;
  border: 1px solid rgba(255,255,255,0.3);
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-fullscreen:hover {
  background: var(--color-primary);
  border-color: var(--color-primary);
}

/* 双屏布局 */
.screens {
  flex: 1;
  display: flex;
  gap: 0;
  overflow: hidden;
}

.screen {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.screen-orders {
  border-right: 2px solid var(--border-color);
}

.screen-title {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  font-size: 15px;
  font-weight: 600;
  color: #333;
  background: #fff;
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
}

.title-icon {
  font-size: 18px;
}

.prep-count {
  margin-left: auto;
  font-size: 12px;
  font-weight: 400;
  color: #999;
}

/* 订单网格 */
.order-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
  padding: 12px;
  overflow-y: auto;
  align-content: start;
}

.order-card {
  background: #fff;
  border-radius: 8px;
  padding: 14px;
  border-left: 4px solid #d9d9d9;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
  transition: box-shadow 0.2s;
}

.order-card:hover {
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
}

.order-card.status-1 { border-left-color: var(--color-warning); }
.order-card.status-2 { border-left-color: var(--color-primary); }
.order-card.status-3 { border-left-color: var(--color-success); }

.order-card.urgent {
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% { box-shadow: 0 1px 3px rgba(0,0,0,0.06); }
  50% { box-shadow: 0 0 0 3px rgba(245,166,35,0.25); }
}

.card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-light);
}

.order-no {
  font-size: 18px;
  font-weight: bold;
  color: #333;
}

.tags {
  display: flex;
  gap: 6px;
}

.tag {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
}

.tag.table {
  background: #fff7e6;
  color: var(--color-warning);
}

.tag.type {
  background: #f0f0f0;
  color: #666;
}

.time-ago {
  margin-left: auto;
  font-size: 12px;
  color: #999;
}

.time-urgent {
  color: var(--color-danger);
  font-weight: 600;
}

.items {
  margin-bottom: 8px;
}

.item-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
  border-bottom: 1px dashed #f5f5f5;
}

.item-row:last-child {
  border-bottom: none;
}

.item-name {
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.item-spec {
  font-size: 11px;
  color: #999;
  background: #f5f5f5;
  padding: 1px 6px;
  border-radius: 3px;
}

.item-qty {
  margin-left: auto;
  font-size: 14px;
  font-weight: bold;
  color: var(--color-warning);
}

.remark {
  font-size: 12px;
  color: var(--color-danger);
  background: #fef0f0;
  padding: 6px 10px;
  border-radius: 4px;
  margin-bottom: 8px;
}

.actions {
  display: flex;
  gap: 8px;
}

.btn {
  flex: 1;
  padding: 8px;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: opacity 0.2s;
}

.btn:hover { opacity: 0.85; }
.btn-start { background: var(--color-warning); color: #fff; }
.btn-ready { background: var(--color-primary); color: #fff; }
.btn-done { background: var(--color-success); color: #fff; }

/* 备菜网格 */
.prep-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 12px;
  padding: 12px;
  overflow-y: auto;
  align-content: start;
}

.prep-card {
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
  text-align: center;
  transition: transform 0.2s, box-shadow 0.2s;
}

.prep-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
}

.prep-name {
  font-size: 15px;
  font-weight: 600;
  color: #333;
  margin-bottom: 8px;
}

.prep-qty {
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: 4px;
  margin-bottom: 10px;
}

.prep-num {
  font-size: 28px;
  font-weight: bold;
  color: var(--color-primary);
}

.prep-unit {
  font-size: 14px;
  color: #999;
}

.prep-dishes {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  justify-content: center;
}

.prep-dish-tag {
  font-size: 11px;
  background: var(--color-primary-bg);
  color: var(--color-primary);
  border: 1px solid #c8e6c9;
  padding: 1px 6px;
  border-radius: 3px;
}

.empty {
  grid-column: 1 / -1;
  text-align: center;
  padding: 60px 0;
  color: #999;
  font-size: 15px;
}
</style>
