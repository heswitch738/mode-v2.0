import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { customerLogin, getCustomerProfile, wxLogin, wxPhone } from '@/api/member'

export const useUserStore = defineStore('user', () => {
  const token = ref('')
  const memberId = ref(0)
  const name = ref('')
  const phone = ref('')
  const level = ref(1)
  const points = ref(0)
  const balance = ref(0)

  const isLoggedIn = computed(() => !!token.value)

  const levelText = computed(() => {
    const map: Record<number, string> = { 1: '普通会员', 2: '银卡会员', 3: '金卡会员', 4: '钻石会员' }
    return map[level.value] || '普通会员'
  })

  function loadFromStorage() {
    token.value = uni.getStorageSync('token') || ''
    const info = uni.getStorageSync('userInfo')
    if (info) {
      memberId.value = info.member_id || 0
      name.value = info.name || ''
      phone.value = info.phone || ''
      level.value = info.level || 1
      points.value = info.points || 0
      balance.value = info.balance || 0
    }
  }

  async function login(phoneNum: string) {
    const res: any = await customerLogin({ phone: phoneNum })
    token.value = res.token
    memberId.value = res.member_id
    name.value = res.name
    phone.value = res.phone
    level.value = res.level
    points.value = res.points
    balance.value = res.balance
    uni.setStorageSync('token', res.token)
    uni.setStorageSync('userInfo', {
      member_id: res.member_id,
      name: res.name,
      phone: res.phone,
      level: res.level,
      points: res.points,
      balance: res.balance,
    })
    return res
  }

  async function refreshProfile() {
    try {
      const res: any = await getCustomerProfile()
      name.value = res.name
      phone.value = res.phone
      level.value = res.level
      points.value = res.points
      balance.value = res.balance
      uni.setStorageSync('userInfo', {
        member_id: res.id,
        name: res.name,
        phone: res.phone,
        level: res.level,
        points: res.points,
        balance: res.balance,
      })
    } catch {}
  }

  function logout() {
    token.value = ''
    memberId.value = 0
    name.value = ''
    phone.value = ''
    level.value = 1
    points.value = 0
    balance.value = 0
    uni.removeStorageSync('token')
    uni.removeStorageSync('userInfo')
  }

  // 微信小程序：先 wx.login 拿 code，再通过 getPhoneNumber 获取手机号
  async function wxLoginStep1(): Promise<string> {
    return new Promise((resolve, reject) => {
      uni.login({
        provider: 'weixin',
        success: (res) => {
          if (res.code) {
            resolve(res.code)
          } else {
            reject(new Error('微信登录失败'))
          }
        },
        fail: () => reject(new Error('微信登录失败')),
      })
    })
  }

  async function wxBindPhone(code: string, encryptedData: string, iv: string) {
    // 先用 code 换 openid
    const loginRes: any = await wxLogin({ code })
    // 再用 openid + 加密数据获取手机号
    const phoneRes: any = await wxPhone({
      openid: loginRes.openid,
      code,
      encrypted_data: encryptedData,
      iv,
    })
    // 存储登录信息
    token.value = phoneRes.token
    memberId.value = phoneRes.member_id
    name.value = phoneRes.name
    phone.value = phoneRes.phone
    level.value = phoneRes.level
    points.value = phoneRes.points
    balance.value = phoneRes.balance
    uni.setStorageSync('token', phoneRes.token)
    uni.setStorageSync('userInfo', {
      member_id: phoneRes.member_id,
      name: phoneRes.name,
      phone: phoneRes.phone,
      level: phoneRes.level,
      points: phoneRes.points,
      balance: phoneRes.balance,
    })
    return phoneRes
  }

  return {
    token, memberId, name, phone, level, points, balance,
    isLoggedIn, levelText,
    loadFromStorage, login, refreshProfile, logout,
    wxLoginStep1, wxBindPhone,
  }
})
