// #ifdef MP-WEIXIN
const BASE_URL = 'http://localhost:8080/api'
// #endif
// #ifndef MP-WEIXIN
const BASE_URL = '/api'
// #endif

interface ApiResponse<T = any> {
  code: number
  msg: string
  data: T
}

export function request<T = any>(options: UniApp.RequestOptions): Promise<T> {
  return new Promise((resolve, reject) => {
    const token = uni.getStorageSync('token')
    uni.request({
      ...options,
      url: BASE_URL + options.url,
      header: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...options.header,
      },
      success: (res) => {
        const data = res.data as ApiResponse<T>
        if (data.code === 0) {
          resolve(data.data)
        } else if (res.statusCode === 401 || data.code === 401) {
          uni.removeStorageSync('token')
          uni.removeStorageSync('userInfo')
          uni.navigateTo({ url: '/pages/login/Index' })
          reject(new Error(data.msg || '请先登录'))
        } else {
          uni.showToast({ title: data.msg || '请求失败', icon: 'none' })
          reject(new Error(data.msg))
        }
      },
      fail: (err) => {
        uni.showToast({ title: '网络错误', icon: 'none' })
        reject(err)
      },
    })
  })
}

// #ifdef MP-WEIXIN
const IMG_BASE = 'http://localhost:8080'
// #endif
// #ifndef MP-WEIXIN
const IMG_BASE = ''
// #endif

export function resolveImageUrl(path: string): string {
  if (!path) return ''
  if (path.startsWith('http')) return path
  return IMG_BASE + path
}
