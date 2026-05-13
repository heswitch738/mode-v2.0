<template>
  <view class="login-page">
    <view class="logo-area">
      <view class="logo">M</view>
      <text class="app-name">Mode 餐厅</text>
      <text class="app-slogan">美味从这里开始</text>
    </view>

    <view class="form-area">
      <!-- #ifdef MP-WEIXIN -->
      <button
        class="btn-wx"
        open-type="getPhoneNumber"
        @getphonenumber="onGetPhoneNumber"
        :loading="wxLoading"
      >
        微信一键登录
      </button>
      <!-- #endif -->

      <!-- #ifndef MP-WEIXIN -->
      <view class="input-group">
        <text class="label">手机号</text>
        <input
          v-model="phone"
          type="number"
          maxlength="11"
          placeholder="请输入手机号"
          class="input"
        />
      </view>
      <button class="btn-login" :loading="loading" @click="handleLogin">登录</button>
      <!-- #endif -->

      <text class="hint">登录即表示同意《用户协议》和《隐私政策》</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const phone = ref('')
const loading = ref(false)
const wxLoading = ref(false)
const wxCode = ref('')

// #ifdef MP-WEIXIN
// 预先获取 wx.login code
const initWxLogin = async () => {
  try {
    wxCode.value = await userStore.wxLoginStep1()
  } catch {}
}
initWxLogin()
// #endif

// #ifdef MP-WEIXIN
const onGetPhoneNumber = async (e: any) => {
  if (!e.detail || e.detail.errMsg !== 'getPhoneNumber:ok') {
    uni.showToast({ title: '需要授权手机号才能登录', icon: 'none' })
    return
  }
  wxLoading.value = true
  try {
    // 如果 code 过期，重新获取
    if (!wxCode.value) {
      wxCode.value = await userStore.wxLoginStep1()
    }
    await userStore.wxBindPhone(wxCode.value, e.detail.encryptedData, e.detail.iv)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => {
      uni.navigateBack()
    }, 1000)
  } catch (err: any) {
    uni.showToast({ title: err.message || '登录失败', icon: 'none' })
    // 重新获取 code 以备重试
    try { wxCode.value = await userStore.wxLoginStep1() } catch {}
  } finally {
    wxLoading.value = false
  }
}
// #endif

// #ifndef MP-WEIXIN
const handleLogin = async () => {
  if (!phone.value || phone.value.length !== 11) {
    uni.showToast({ title: '请输入正确的手机号', icon: 'none' })
    return
  }
  loading.value = true
  try {
    await userStore.login(phone.value)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => {
      uni.navigateBack()
    }, 1000)
  } catch (e: any) {
    uni.showToast({ title: e.message || '登录失败', icon: 'none' })
  } finally {
    loading.value = false
  }
}
// #endif
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  background: #fff;
  padding: 0 48rpx;
}

.logo-area {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 200rpx;
  margin-bottom: 80rpx;
}

.logo {
  width: 160rpx;
  height: 160rpx;
  background: linear-gradient(135deg, #5B7FFF, #8DA4FF);
  color: #fff;
  border-radius: 40rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 72rpx;
  font-weight: bold;
  margin-bottom: 24rpx;
}

.app-name {
  font-size: 40rpx;
  font-weight: 600;
  color: #1A1A2E;
}

.app-slogan {
  font-size: 26rpx;
  color: #999AAA;
  margin-top: 8rpx;
}

.form-area {
  padding: 0 24rpx;
}

.input-group {
  margin-bottom: 40rpx;
}

.label {
  font-size: 28rpx;
  color: #6B6B7B;
  margin-bottom: 16rpx;
  display: block;
}

.input {
  height: 88rpx;
  border: 2rpx solid #EEEEF2;
  border-radius: 16rpx;
  padding: 0 24rpx;
  font-size: 32rpx;
}

.btn-login {
  background: #5B7FFF;
  color: #fff;
  border: none;
  border-radius: 44rpx;
  height: 88rpx;
  line-height: 88rpx;
  font-size: 32rpx;
  font-weight: 600;
  margin-top: 24rpx;
}

.btn-wx {
  background: #07C160;
  color: #fff;
  border: none;
  border-radius: 44rpx;
  height: 88rpx;
  line-height: 88rpx;
  font-size: 32rpx;
  font-weight: 600;
}

.hint {
  display: block;
  text-align: center;
  font-size: 22rpx;
  color: #B4B4BE;
  margin-top: 40rpx;
}
</style>
