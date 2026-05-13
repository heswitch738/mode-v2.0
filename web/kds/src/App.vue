<template>
  <div class="kds">
    <!-- 顶部栏 -->
    <header class="header">
      <div class="title">Mode 厨房显示系统</div>
      <div class="info">
        <span class="time">{{ currentTime }}</span>
        <span class="status">
          待处理: <strong>{{ pendingCount }}</strong>
        </span>
        <button class="btn-fullscreen" @click="toggleFullscreen">
          {{ isFullscreen ? '退出全屏' : '全屏' }}
        </button>
      </div>
    </header>

    <!-- 订单卡片网格 -->
    <main class="order-grid">
      <div
        v-for="order in orders"
        :key="order.id"
        :class="['order-card', `status-${order.status}`, { 'urgent': isUrgent(order) }]"
      >
        <!-- 订单头 -->
        <div class="card-header">
          <div class="order-info">
            <span class="order-no">{{ order.order_no?.slice(-6) }}</span>
            <span class="table-no" v-if="order.table_no">{{ order.table_no }}号桌</span>
            <span class="order-type">{{ orderTypeText(order.order_type) }}</span>
          </div>
          <div class="time-ago">{{ timeAgo(order.created_at) }}</div>
        </div>

        <!-- 菜品列表 -->
        <div class="items">
          <div v-for="item in order.items" :key="item.id" class="item">
            <span class="item-name">{{ item.dish_name }}</span>
            <span class="item-spec" v-if="item.spec_name">{{ item.spec_name }}</span>
            <span class="item-qty">x{{ item.quantity }}</span>
          </div>
        </div>

        <!-- 备注 -->
        <div v-if="order.remark" class="remark">
          备注: {{ order.remark }}
        </div>

        <!-- 操作按钮 -->
        <div class="actions">
          <button
            v-if="order.status === 1"
            class="btn btn-start"
            @click="updateStatus(order.id, 2)"
          >
            开始制作
          </button>
          <button
            v-if="order.status === 2"
            class="btn btn-ready"
            @click="updateStatus(order.id, 3)"
          >
            出餐完成
          </button>
          <button
            v-if="order.status === 3"
            class="btn btn-done"
            @click="updateStatus(order.id, 4)"
          >
            已取餐
          </button>
        </div>
      </div>

      <div v-if="orders.length === 0" class="empty">
        暂无待处理订单
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import axios from 'axios'

interface OrderItem {
  id: number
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

const orders = ref<Order[]>([])
const currentTime = ref('')
const isFullscreen = ref(false)
let timer: number | null = null
let refreshTimer: number | null = null

const toggleFullscreen = () => {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen()
  } else {
    document.exitFullscreen()
  }
}

const onFullscreenChange = () => {
  isFullscreen.value = !!document.fullscreenElement
}

const pendingCount = computed(() => orders.value.filter(o => o.status <= 2).length)

const orderTypeText = (type: number) => ['', '堂食', '外卖', '自提'][type] || ''

const timeAgo = (dateStr: string) => {
  const diff = Date.now() - new Date(dateStr).getTime()
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return '刚刚'
  if (mins < 60) return `${mins}分钟前`
  return `${Math.floor(mins / 60)}小时前`
}

const isUrgent = (order: Order) => {
  const diff = Date.now() - new Date(order.created_at).getTime()
  return diff > 15 * 60000 && order.status < 3 // 超过15分钟未出餐
}

const updateTime = () => {
  currentTime.value = new Date().toLocaleTimeString('zh-CN')
}

const loadOrders = async () => {
  try {
    const res = await axios.get('/api/order/orders', {
      params: { status: 1, page_size: 50 },
      headers: { Authorization: `Bearer ${localStorage.getItem('token')}` },
    })
    const res2 = await axios.get('/api/order/orders', {
      params: { status: 2, page_size: 50 },
      headers: { Authorization: `Bearer ${localStorage.getItem('token')}` },
    })
    const res3 = await axios.get('/api/order/orders', {
      params: { status: 3, page_size: 50 },
      headers: { Authorization: `Bearer ${localStorage.getItem('token')}` },
    })

    const all = [
      ...(res.data?.data?.list || []),
      ...(res2.data?.data?.list || []),
      ...(res3.data?.data?.list || []),
    ]
    orders.value = all.sort((a: Order, b: Order) =>
      new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
    )
  } catch (err) {
    console.error('Failed to load orders:', err)
  }
}

const updateStatus = async (id: number, status: number) => {
  try {
    await axios.put(`/api/order/orders/${id}/status`, { status }, {
      headers: { Authorization: `Bearer ${localStorage.getItem('token')}` },
    })
    loadOrders()
  } catch (err) {
    console.error('Failed to update status:', err)
  }
}

onMounted(() => {
  updateTime()
  timer = window.setInterval(updateTime, 1000)
  refreshTimer = window.setInterval(loadOrders, 5000) // 每5秒刷新
  loadOrders()
  document.addEventListener('fullscreenchange', onFullscreenChange)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
  if (refreshTimer) clearInterval(refreshTimer)
  document.removeEventListener('fullscreenchange', onFullscreenChange)
})
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB',
    'Microsoft YaHei', sans-serif;
  background-color: #1a1a2e;
  color: #fff;
  overflow: hidden;
}

.kds {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  background-color: #16213e;
  border-bottom: 2px solid #0f3460;
}

.title {
  font-size: 24px;
  font-weight: bold;
  color: #e94560;
}

.info {
  display: flex;
  gap: 24px;
  align-items: center;
}

.time {
  font-size: 20px;
  color: #a0a0a0;
}

.status strong {
  color: #e94560;
  font-size: 24px;
}

.btn-fullscreen {
  padding: 6px 16px;
  background-color: #0f3460;
  color: #a0a0a0;
  border: 1px solid #a0a0a0;
  border-radius: 6px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-fullscreen:hover {
  background-color: #e94560;
  color: #fff;
  border-color: #e94560;
}

.order-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
  padding: 16px;
  overflow-y: auto;
}

.order-card {
  background-color: #16213e;
  border-radius: 12px;
  padding: 16px;
  border-left: 4px solid #0f3460;
  transition: all 0.3s;
}

.order-card.status-1 {
  border-left-color: #e94560;
}

.order-card.status-2 {
  border-left-color: #f5a623;
}

.order-card.status-3 {
  border-left-color: #4cd964;
}

.order-card.urgent {
  animation: pulse 1s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.order-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.order-no {
  font-size: 18px;
  font-weight: bold;
  color: #e94560;
}

.table-no {
  font-size: 14px;
  color: #f5a623;
  background-color: rgba(245, 166, 35, 0.15);
  padding: 2px 8px;
  border-radius: 4px;
}

.order-type {
  font-size: 12px;
  color: #a0a0a0;
  background-color: rgba(255, 255, 255, 0.1);
  padding: 2px 8px;
  border-radius: 4px;
}

.time-ago {
  font-size: 12px;
  color: #a0a0a0;
}

.items {
  margin-bottom: 12px;
}

.item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.item-name {
  flex: 1;
  font-size: 16px;
}

.item-spec {
  font-size: 12px;
  color: #a0a0a0;
}

.item-qty {
  font-size: 16px;
  font-weight: bold;
  color: #f5a623;
}

.remark {
  font-size: 12px;
  color: #e94560;
  margin-bottom: 12px;
  padding: 6px 8px;
  background-color: rgba(233, 69, 96, 0.1);
  border-radius: 4px;
}

.actions {
  display: flex;
  gap: 8px;
}

.btn {
  flex: 1;
  padding: 10px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: bold;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-start {
  background-color: #f5a623;
  color: #000;
}

.btn-ready {
  background-color: #4cd964;
  color: #000;
}

.btn-done {
  background-color: #0f3460;
  color: #fff;
}

.btn:hover {
  transform: scale(1.02);
  opacity: 0.9;
}

.empty {
  grid-column: 1 / -1;
  text-align: center;
  padding: 60px;
  color: #a0a0a0;
  font-size: 18px;
}
</style>
