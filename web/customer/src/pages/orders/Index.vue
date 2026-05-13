<template>
  <view class="orders-page">
    <!-- 状态 Tab -->
    <view class="tabs">
      <view
        v-for="tab in tabs"
        :key="tab.value"
        class="tab-item"
        :class="{ active: activeTab === tab.value }"
        @click="switchTab(tab.value)"
      >
        <text>{{ tab.label }}</text>
      </view>
    </view>

    <!-- 订单列表 -->
    <scroll-view scroll-y class="order-list" @scrolltolower="loadMore" refresher-enabled @refresherrefresh="onRefresh" :refresher-triggered="refreshing">
      <view v-for="order in orders" :key="order.id" class="order-card" @click="goDetail(order.id)">
        <view class="order-header">
          <text class="order-no">{{ order.order_no }}</text>
          <text class="order-status" :class="'status-' + order.status">{{ statusText(order.status) }}</text>
        </view>
        <view class="order-items">
          <view v-for="item in (order.items || []).slice(0, 3)" :key="item.id" class="order-item-row">
            <text class="item-name">{{ item.dish_name }}</text>
            <text class="item-qty">x{{ item.quantity }}</text>
          </view>
          <text v-if="(order.items || []).length > 3" class="more-items">等{{ order.items.length }}件菜品</text>
        </view>
        <view class="order-footer">
          <text class="order-time">{{ formatTime(order.created_at) }}</text>
          <text class="order-amount">¥{{ order.total_amount?.toFixed(2) }}</text>
        </view>
      </view>
      <view v-if="orders.length === 0 && !loading" class="empty">
        <text class="empty-text">暂无订单</text>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getOrders } from '@/api/order'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const orders = ref<any[]>([])
const activeTab = ref(-1)
const loading = ref(false)
const refreshing = ref(false)
const page = ref(1)

const tabs = [
  { label: '全部', value: -1 },
  { label: '待付款', value: 0 },
  { label: '进行中', value: 1 },
  { label: '已完成', value: 4 },
]

const statusText = (s: number) => {
  const map: Record<number, string> = { 0: '待确认', 1: '已确认', 2: '制作中', 3: '已出餐', 4: '已完成', 5: '已取消' }
  return map[s] || '未知'
}

const formatTime = (t: string) => {
  if (!t) return ''
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const loadOrders = async (reset = false) => {
  if (!userStore.isLoggedIn) return
  if (reset) {
    page.value = 1
    orders.value = []
  }
  loading.value = true
  try {
    const params: any = { page: page.value, page_size: 20 }
    if (activeTab.value >= 0) params.status = activeTab.value
    const res: any = await getOrders(params)
    if (reset) {
      orders.value = res?.list || []
    } else {
      orders.value.push(...(res?.list || []))
    }
  } catch {} finally {
    loading.value = false
    refreshing.value = false
  }
}

const switchTab = (val: number) => {
  activeTab.value = val
  loadOrders(true)
}

const onRefresh = () => {
  refreshing.value = true
  loadOrders(true)
}

const loadMore = () => {
  page.value++
  loadOrders()
}

const goDetail = (id: number) => {
  uni.navigateTo({ url: `/pages/orders/Detail?id=${id}` })
}

onMounted(() => {
  if (userStore.isLoggedIn) {
    loadOrders(true)
  }
})
</script>

<style lang="scss" scoped>
.orders-page {
  min-height: 100vh;
  background: #F7F8FA;
  display: flex;
  flex-direction: column;
}

.tabs {
  display: flex;
  background: #fff;
  padding: 0 16rpx;
  border-bottom: 1rpx solid #EEEEF2;
}

.tab-item {
  flex: 1;
  text-align: center;
  padding: 24rpx 0;
  font-size: 28rpx;
  color: #6B6B7B;
  position: relative;
}

.tab-item.active {
  color: #5B7FFF;
  font-weight: 600;
}

.tab-item.active::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 30%;
  right: 30%;
  height: 4rpx;
  background: #5B7FFF;
  border-radius: 2rpx;
}

.order-list {
  flex: 1;
  padding: 16rpx;
}

.order-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16rpx;
}

.order-no {
  font-size: 26rpx;
  color: #999AAA;
}

.order-status {
  font-size: 26rpx;
  font-weight: 500;
}

.status-0 { color: #FF9F0A; }
.status-1 { color: #5B7FFF; }
.status-2 { color: #5B7FFF; }
.status-3 { color: #34C759; }
.status-4 { color: #34C759; }
.status-5 { color: #999AAA; }

.order-items {
  margin-bottom: 16rpx;
}

.order-item-row {
  display: flex;
  justify-content: space-between;
  padding: 4rpx 0;
}

.item-name {
  font-size: 28rpx;
  color: #1A1A2E;
}

.item-qty {
  font-size: 26rpx;
  color: #999AAA;
}

.more-items {
  font-size: 24rpx;
  color: #999AAA;
  margin-top: 4rpx;
  display: block;
}

.order-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: 16rpx;
  border-top: 1rpx solid #F7F8FA;
}

.order-time {
  font-size: 24rpx;
  color: #999AAA;
}

.order-amount {
  font-size: 32rpx;
  font-weight: 600;
  color: #5B7FFF;
}

.empty {
  text-align: center;
  padding: 100rpx 0;
}

.empty-text {
  font-size: 28rpx;
  color: #999AAA;
}
</style>
