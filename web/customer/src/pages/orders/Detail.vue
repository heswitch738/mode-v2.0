<template>
  <view class="detail-page">
    <view v-if="order" class="content">
      <!-- 状态 -->
      <view class="status-card" :class="'bg-status-' + order.status">
        <text class="status-text">{{ statusText(order.status) }}</text>
        <text class="status-desc">{{ statusDesc(order.status) }}</text>
      </view>

      <!-- 订单信息 -->
      <view class="card">
        <text class="card-title">订单信息</text>
        <view class="info-row">
          <text class="info-label">订单号</text>
          <text class="info-value">{{ order.order_no }}</text>
        </view>
        <view class="info-row">
          <text class="info-label">下单时间</text>
          <text class="info-value">{{ formatTime(order.created_at) }}</text>
        </view>
        <view class="info-row">
          <text class="info-label">用餐方式</text>
          <text class="info-value">{{ orderTypeText(order.order_type) }}</text>
        </view>
        <view class="info-row" v-if="order.table_no">
          <text class="info-label">桌号</text>
          <text class="info-value">{{ order.table_no }}</text>
        </view>
        <view class="info-row" v-if="order.remark">
          <text class="info-label">备注</text>
          <text class="info-value">{{ order.remark }}</text>
        </view>
      </view>

      <!-- 菜品列表 -->
      <view class="card">
        <text class="card-title">菜品明细</text>
        <view v-for="item in order.items" :key="item.id" class="item-row">
          <view class="item-info">
            <text class="item-name">{{ item.dish_name }}</text>
            <text class="item-spec" v-if="item.spec_name">{{ item.spec_name }}</text>
          </view>
          <view class="item-right">
            <text class="item-qty">x{{ item.quantity }}</text>
            <text class="item-price">¥{{ item.subtotal?.toFixed(2) }}</text>
          </view>
        </view>
      </view>

      <!-- 金额 -->
      <view class="card">
        <view class="amount-row">
          <text class="amount-label">菜品合计</text>
          <text class="amount-value">¥{{ order.total_amount?.toFixed(2) }}</text>
        </view>
        <view class="amount-row total">
          <text class="amount-label">实付金额</text>
          <text class="amount-value price">¥{{ (order.pay_amount || order.total_amount)?.toFixed(2) }}</text>
        </view>
        <view class="pay-status">
          <text :class="order.pay_status === 1 ? 'paid' : 'unpaid'">
            {{ order.pay_status === 1 ? '已支付' : '未支付' }}
          </text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getOrder } from '@/api/order'

const order = ref<any>(null)

const statusText = (s: number) => {
  const map: Record<number, string> = { 0: '待确认', 1: '已确认', 2: '制作中', 3: '已出餐', 4: '已完成', 5: '已取消' }
  return map[s] || '未知'
}

const statusDesc = (s: number) => {
  const map: Record<number, string> = { 0: '商家正在确认您的订单', 1: '商家已确认，即将开始制作', 2: '菜品正在制作中，请耐心等待', 3: '菜品已出餐，请取餐', 4: '订单已完成', 5: '订单已取消' }
  return map[s] || ''
}

const orderTypeText = (t: number) => ({ 1: '堂食', 2: '外卖', 3: '自提' }[t] || '未知')

const formatTime = (t: string) => {
  if (!t) return ''
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

onMounted(async () => {
  const pages = getCurrentPages()
  const page = pages[pages.length - 1] as any
  const id = page?.options?.id
  if (id) {
    try {
      order.value = await getOrder(Number(id))
    } catch {
      uni.showToast({ title: '加载失败', icon: 'none' })
    }
  }
})
</script>

<style lang="scss" scoped>
.detail-page {
  min-height: 100vh;
  background: #F7F8FA;
}

.status-card {
  padding: 40rpx 32rpx;
  color: #fff;
}

.bg-status-0 { background: linear-gradient(135deg, #FF9F0A, #FFD066); }
.bg-status-1 { background: linear-gradient(135deg, #5B7FFF, #8DA4FF); }
.bg-status-2 { background: linear-gradient(135deg, #5B7FFF, #8DA4FF); }
.bg-status-3 { background: linear-gradient(135deg, #34C759, #6FE08A); }
.bg-status-4 { background: linear-gradient(135deg, #34C759, #6FE08A); }
.bg-status-5 { background: linear-gradient(135deg, #AEAEB2, #C7C7CC); }

.status-text {
  font-size: 40rpx;
  font-weight: 600;
  display: block;
  margin-bottom: 8rpx;
}

.status-desc {
  font-size: 26rpx;
  opacity: 0.9;
}

.card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin: 16rpx;
}

.card-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #1A1A2E;
  margin-bottom: 20rpx;
  display: block;
}

.info-row {
  display: flex;
  justify-content: space-between;
  padding: 8rpx 0;
}

.info-label {
  font-size: 28rpx;
  color: #999AAA;
}

.info-value {
  font-size: 28rpx;
  color: #1A1A2E;
}

.item-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 12rpx 0;
  border-bottom: 1rpx solid #F7F8FA;
}

.item-row:last-child {
  border-bottom: none;
}

.item-info {
  flex: 1;
}

.item-name {
  font-size: 28rpx;
  color: #1A1A2E;
  display: block;
}

.item-spec {
  font-size: 22rpx;
  color: #999AAA;
  display: block;
  margin-top: 4rpx;
}

.item-right {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.item-qty {
  font-size: 26rpx;
  color: #999AAA;
}

.item-price {
  font-size: 28rpx;
  color: #1A1A2E;
  min-width: 100rpx;
  text-align: right;
}

.amount-row {
  display: flex;
  justify-content: space-between;
  padding: 8rpx 0;
}

.amount-row.total {
  padding-top: 16rpx;
  margin-top: 8rpx;
  border-top: 1rpx solid #F7F8FA;
}

.amount-label {
  font-size: 28rpx;
  color: #6B6B7B;
}

.amount-value {
  font-size: 28rpx;
  color: #1A1A2E;
}

.amount-value.price {
  font-size: 36rpx;
  font-weight: 600;
  color: #5B7FFF;
}

.pay-status {
  margin-top: 16rpx;
  text-align: right;
}

.paid {
  color: #34C759;
  font-size: 26rpx;
}

.unpaid {
  color: #FF9F0A;
  font-size: 26rpx;
}
</style>
