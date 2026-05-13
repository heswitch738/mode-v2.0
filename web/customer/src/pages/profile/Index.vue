<template>
  <view class="profile-page">
    <!-- 未登录 -->
    <view v-if="!userStore.isLoggedIn" class="login-prompt">
      <view class="avatar-placeholder">
        <text class="avatar-icon">👤</text>
      </view>
      <text class="login-text">登录后查看更多信息</text>
      <button class="login-btn" @click="goLogin">立即登录</button>
    </view>

    <!-- 已登录 -->
    <template v-else>
      <!-- 会员卡 -->
      <view class="member-card">
        <view class="member-top">
          <view class="avatar">
            <text class="avatar-letter">{{ (userStore.name || '顾').charAt(0) }}</text>
          </view>
          <view class="member-info">
            <text class="member-name">{{ userStore.name }}</text>
            <text class="member-phone">{{ userStore.phone }}</text>
          </view>
          <view class="member-level">
            <text class="level-text">{{ userStore.levelText }}</text>
          </view>
        </view>
        <view class="member-stats">
          <view class="stat-item">
            <text class="stat-num">{{ userStore.points }}</text>
            <text class="stat-label">积分</text>
          </view>
          <view class="stat-divider" />
          <view class="stat-item">
            <text class="stat-num">¥{{ userStore.balance.toFixed(2) }}</text>
            <text class="stat-label">余额</text>
          </view>
        </view>
      </view>

      <!-- 菜单列表 -->
      <view class="menu-list">
        <view class="menu-item" @click="goOrders">
          <text class="menu-icon">📋</text>
          <text class="menu-text">我的订单</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @click="goPoints">
          <text class="menu-icon">⭐</text>
          <text class="menu-text">我的积分</text>
          <text class="menu-arrow">›</text>
        </view>
        <view class="menu-item" @click="goAbout">
          <text class="menu-icon">ℹ️</text>
          <text class="menu-text">关于我们</text>
          <text class="menu-arrow">›</text>
        </view>
      </view>

      <!-- 退出 -->
      <view class="logout-area">
        <button class="logout-btn" @click="handleLogout">退出登录</button>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

const goLogin = () => {
  uni.navigateTo({ url: '/pages/login/Index' })
}

const goOrders = () => {
  uni.switchTab({ url: '/pages/orders/Index' })
}

const goPoints = () => {
  uni.showToast({ title: '积分功能开发中', icon: 'none' })
}

const goAbout = () => {
  uni.showToast({ title: 'Mode 餐厅 v1.0', icon: 'none' })
}

const handleLogout = () => {
  uni.showModal({
    title: '提示',
    content: '确定退出登录？',
    success: (res) => {
      if (res.confirm) {
        userStore.logout()
        uni.showToast({ title: '已退出', icon: 'success' })
      }
    },
  })
}

onMounted(() => {
  if (userStore.isLoggedIn) {
    userStore.refreshProfile()
  }
})
</script>

<style lang="scss" scoped>
.profile-page {
  min-height: 100vh;
  background: #F7F8FA;
}

.login-prompt {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 200rpx;
}

.avatar-placeholder {
  width: 160rpx;
  height: 160rpx;
  background: #E5E5EA;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 24rpx;
}

.avatar-icon {
  font-size: 72rpx;
}

.login-text {
  font-size: 28rpx;
  color: #999AAA;
  margin-bottom: 40rpx;
}

.login-btn {
  background: #5B7FFF;
  color: #fff;
  border: none;
  border-radius: 44rpx;
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 80rpx;
  font-size: 28rpx;
}

/* 会员卡 */
.member-card {
  margin: 24rpx;
  background: linear-gradient(135deg, #5B7FFF, #8DA4FF);
  border-radius: 24rpx;
  padding: 32rpx;
  color: #fff;
}

.member-top {
  display: flex;
  align-items: center;
  margin-bottom: 32rpx;
}

.avatar {
  width: 96rpx;
  height: 96rpx;
  background: rgba(255, 255, 255, 0.3);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20rpx;
}

.avatar-letter {
  font-size: 40rpx;
  font-weight: 600;
}

.member-info {
  flex: 1;
}

.member-name {
  font-size: 32rpx;
  font-weight: 600;
  display: block;
}

.member-phone {
  font-size: 26rpx;
  opacity: 0.8;
  margin-top: 4rpx;
  display: block;
}

.member-level {
  background: rgba(255, 255, 255, 0.25);
  padding: 8rpx 20rpx;
  border-radius: 20rpx;
}

.level-text {
  font-size: 24rpx;
}

.member-stats {
  display: flex;
  align-items: center;
}

.stat-item {
  flex: 1;
  text-align: center;
}

.stat-num {
  font-size: 36rpx;
  font-weight: 600;
  display: block;
}

.stat-label {
  font-size: 24rpx;
  opacity: 0.8;
  margin-top: 4rpx;
  display: block;
}

.stat-divider {
  width: 1rpx;
  height: 48rpx;
  background: rgba(255, 255, 255, 0.3);
}

/* 菜单 */
.menu-list {
  background: #fff;
  border-radius: 16rpx;
  margin: 24rpx;
  overflow: hidden;
}

.menu-item {
  display: flex;
  align-items: center;
  padding: 28rpx 24rpx;
  border-bottom: 1rpx solid #F7F8FA;
}

.menu-item:last-child {
  border-bottom: none;
}

.menu-icon {
  font-size: 36rpx;
  margin-right: 20rpx;
}

.menu-text {
  flex: 1;
  font-size: 30rpx;
  color: #1A1A2E;
}

.menu-arrow {
  font-size: 36rpx;
  color: #ccc;
}

/* 退出 */
.logout-area {
  padding: 40rpx 24rpx;
}

.logout-btn {
  background: #fff;
  color: #FF453A;
  border: 1rpx solid #FF453A;
  border-radius: 44rpx;
  height: 80rpx;
  line-height: 80rpx;
  font-size: 28rpx;
}
</style>
