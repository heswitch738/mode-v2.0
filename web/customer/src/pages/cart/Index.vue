<template>
  <view class="cart-page">
    <view v-if="cartStore.items.length === 0" class="empty-state">
      <text class="empty-icon">🛒</text>
      <text class="empty-text">购物车是空的</text>
      <button class="empty-btn" @click="goOrder">去点餐</button>
    </view>

    <template v-else>
      <!-- 订单类型 -->
      <view class="card">
        <text class="card-title">用餐方式</text>
        <view class="type-list">
          <view
            v-for="t in orderTypes"
            :key="t.value"
            class="type-item"
            :class="{ active: cartStore.orderType === t.value }"
            @click="cartStore.orderType = t.value"
          >
            <text>{{ t.label }}</text>
          </view>
        </view>
        <view v-if="cartStore.orderType === 1" class="table-input">
          <text class="input-label">桌号</text>
          <input v-model="cartStore.tableNo" placeholder="请输入桌号" class="input" />
        </view>
      </view>

      <!-- 购物车列表 -->
      <view class="card">
        <text class="card-title">已选菜品</text>
        <view v-for="(item, idx) in cartStore.items" :key="idx" class="cart-item">
          <view class="item-info">
            <text class="item-name">{{ item.dishName }}</text>
            <text class="item-spec" v-if="item.specName">{{ item.specName }}</text>
            <text class="item-spec" v-if="item.extras">加料: {{ item.extras }}</text>
          </view>
          <view class="item-right">
            <text class="item-price">¥{{ (item.unitPrice * item.quantity).toFixed(2) }}</text>
            <view class="qty-control">
              <view class="qty-btn" @click="cartStore.updateQuantity(idx, item.quantity - 1)">-</view>
              <text class="qty-num">{{ item.quantity }}</text>
              <view class="qty-btn" @click="cartStore.updateQuantity(idx, item.quantity + 1)">+</view>
            </view>
          </view>
        </view>
      </view>

      <!-- 备注 -->
      <view class="card">
        <text class="card-title">备注</text>
        <textarea
          v-model="cartStore.remark"
          placeholder="有什么特殊要求请告诉我们"
          class="remark-input"
          maxlength="200"
        />
      </view>

      <!-- 底部结算 -->
      <view class="checkout-bar">
        <view class="checkout-left">
          <text class="checkout-label">合计</text>
          <text class="checkout-price">¥{{ cartStore.totalAmount.toFixed(2) }}</text>
        </view>
        <button class="checkout-btn" :loading="submitting" @click="submitOrder">提交订单</button>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useCartStore } from '@/stores/cart'
import { useUserStore } from '@/stores/user'
import { createOrder } from '@/api/order'
import { createPayment } from '@/api/pay'

const cartStore = useCartStore()
const userStore = useUserStore()
const submitting = ref(false)

const orderTypes = [
  { label: '堂食', value: 1 },
  { label: '外卖', value: 2 },
  { label: '自提', value: 3 },
]

const goOrder = () => {
  uni.switchTab({ url: '/pages/order/Index' })
}

const submitOrder = async () => {
  if (!userStore.isLoggedIn) {
    uni.navigateTo({ url: '/pages/login/Index' })
    return
  }
  if (cartStore.items.length === 0) {
    uni.showToast({ title: '购物车为空', icon: 'none' })
    return
  }
  if (cartStore.orderType === 1 && !cartStore.tableNo) {
    uni.showToast({ title: '请输入桌号', icon: 'none' })
    return
  }

  submitting.value = true
  try {
    const order: any = await createOrder({
      order_type: cartStore.orderType,
      table_no: cartStore.tableNo,
      remark: cartStore.remark,
      items: cartStore.items.map(item => ({
        dish_id: item.dishId,
        dish_name: item.dishName,
        dish_image: item.dishImage,
        spec_name: item.specName,
        extras: item.extras,
        quantity: item.quantity,
        unit_price: item.unitPrice,
      })),
    })

    // 自动支付
    try {
      await createPayment({
        order_no: order.order_no,
        amount: order.total_amount,
        channel: 'wechat',
      })
    } catch {}

    cartStore.clearCart()
    uni.showToast({ title: '下单成功', icon: 'success' })
    setTimeout(() => {
      uni.switchTab({ url: '/pages/orders/Index' })
    }, 1500)
  } catch (e: any) {
    uni.showToast({ title: e.message || '下单失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}
</script>

<style lang="scss" scoped>
.cart-page {
  min-height: 100vh;
  background: #F7F8FA;
  padding: 16rpx;
  padding-bottom: 140rpx;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 200rpx;
}

.empty-icon {
  font-size: 100rpx;
  margin-bottom: 24rpx;
}

.empty-text {
  font-size: 30rpx;
  color: #999AAA;
  margin-bottom: 40rpx;
}

.empty-btn {
  background: #5B7FFF;
  color: #fff;
  border: none;
  border-radius: 44rpx;
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 64rpx;
  font-size: 28rpx;
}

.card {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
}

.card-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #1A1A2E;
  margin-bottom: 20rpx;
  display: block;
}

.type-list {
  display: flex;
  gap: 16rpx;
  margin-bottom: 20rpx;
}

.type-item {
  flex: 1;
  height: 72rpx;
  background: #F7F8FA;
  border-radius: 12rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  color: #6B6B7B;
}

.type-item.active {
  background: #EEF2FF;
  color: #5B7FFF;
  font-weight: 600;
}

.table-input {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.input-label {
  font-size: 28rpx;
  color: #6B6B7B;
  white-space: nowrap;
}

.input {
  flex: 1;
  height: 72rpx;
  background: #F7F8FA;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 28rpx;
}

.cart-item {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #F7F8FA;
}

.cart-item:last-child {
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
  margin-top: 4rpx;
  display: block;
}

.item-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8rpx;
}

.item-price {
  font-size: 28rpx;
  font-weight: 600;
  color: #5B7FFF;
}

.qty-control {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.qty-btn {
  width: 48rpx;
  height: 48rpx;
  background: #F7F8FA;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28rpx;
  color: #1A1A2E;
}

.qty-num {
  font-size: 28rpx;
  font-weight: 600;
  min-width: 40rpx;
  text-align: center;
}

.remark-input {
  width: 100%;
  height: 120rpx;
  background: #F7F8FA;
  border-radius: 12rpx;
  padding: 16rpx 24rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}

.checkout-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  height: 110rpx;
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24rpx;
  box-shadow: 0 -4rpx 12rpx rgba(0, 0, 0, 0.06);
  padding-bottom: env(safe-area-inset-bottom);
}

.checkout-left {
  display: flex;
  align-items: baseline;
  gap: 8rpx;
}

.checkout-label {
  font-size: 28rpx;
  color: #6B6B7B;
}

.checkout-price {
  font-size: 40rpx;
  font-weight: 600;
  color: #5B7FFF;
}

.checkout-btn {
  background: #5B7FFF;
  color: #fff;
  border: none;
  border-radius: 44rpx;
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 64rpx;
  font-size: 30rpx;
  font-weight: 600;
}
</style>
