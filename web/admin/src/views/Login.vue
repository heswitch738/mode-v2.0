<template>
  <div class="login-page">
    <!-- 动态背景 -->
    <div class="bg-shapes">
      <div class="shape shape-1"></div>
      <div class="shape shape-2"></div>
      <div class="shape shape-3"></div>
    </div>

    <div class="login-wrapper" :class="{ 'show': visible }">
      <!-- 左侧品牌区 -->
      <div class="brand-panel">
        <div class="brand-content">
          <div class="brand-logo">
            <span class="logo-icon">M</span>
            <span class="logo-text">mode</span>
          </div>
          <h1 class="brand-title">智能餐饮<br/>管理平台</h1>
          <p class="brand-desc">高效管理 · 数据驱动 · 智慧运营</p>
          <div class="brand-features">
            <div class="feature-item" v-for="(f, i) in features" :key="i" :style="{ animationDelay: `${0.6 + i * 0.15}s` }">
              <span class="feature-icon">{{ f.icon }}</span>
              <span class="feature-text">{{ f.text }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧表单区 -->
      <div class="form-panel">
        <div class="form-content">
          <div class="form-header">
            <h2>{{ activeTab === 'login' ? '欢迎回来' : '员工注册' }}</h2>
            <p>{{ activeTab === 'login' ? '登录您的账号以继续' : '注册新员工账号' }}</p>
          </div>

          <!-- Tab 切换 -->
          <div class="tab-switch">
            <button :class="['tab-btn', { active: activeTab === 'login' }]" @click="activeTab = 'login'">登录</button>
            <button :class="['tab-btn', { active: activeTab === 'register' }]" @click="activeTab = 'register'">注册</button>
            <div class="tab-slider" :class="{ 'slide-right': activeTab === 'register' }"></div>
          </div>

          <!-- 表单区域固定高度 -->
          <div class="form-body-wrapper">
            <!-- 登录表单 -->
            <div v-show="activeTab === 'login'" class="form-body">
              <div class="input-group" :class="{ 'focus': focusField === 'username' }">
                <label>用户名</label>
                <div class="input-wrapper">
                  <span class="input-icon">👤</span>
                  <input
                    v-model="loginForm.username"
                    placeholder="请输入用户名"
                    @focus="focusField = 'username'"
                    @blur="focusField = ''"
                    @keyup.enter="handleLogin"
                  />
                </div>
              </div>

              <div class="input-group" :class="{ 'focus': focusField === 'password' }">
                <label>密码</label>
                <div class="input-wrapper">
                  <span class="input-icon">🔒</span>
                  <input
                    v-model="loginForm.password"
                    :type="showPassword ? 'text' : 'password'"
                    placeholder="请输入密码"
                    @focus="focusField = 'password'"
                    @blur="focusField = ''"
                    @keyup.enter="handleLogin"
                  />
                  <span class="toggle-pwd" @click="showPassword = !showPassword">
                    {{ showPassword ? '👁' : '👁‍🗨' }}
                  </span>
                </div>
              </div>

              <div class="input-group captcha-group" :class="{ 'focus': focusField === 'captcha' }">
                <label>验证码</label>
                <div class="captcha-row">
                  <div class="input-wrapper captcha-input">
                    <span class="input-icon">🔑</span>
                    <input
                      v-model="loginForm.captcha_code"
                      placeholder="请输入验证码"
                      @focus="focusField = 'captcha'"
                      @blur="focusField = ''"
                      @keyup.enter="handleLogin"
                      maxlength="4"
                    />
                  </div>
                  <div class="captcha-img" @click="refreshCaptcha('login')">
                    <img v-if="captchaImg.login" :src="captchaImg.login" alt="验证码" />
                    <span v-else class="captcha-loading">加载中</span>
                  </div>
                </div>
              </div>

              <button class="submit-btn" :class="{ 'loading': loading }" @click="handleLogin" :disabled="loading">
                <span v-if="!loading">登 录</span>
                <span v-else class="btn-loading">
                  <span class="spinner"></span>
                  登录中...
                </span>
              </button>
            </div>

            <!-- 注册表单 -->
            <div v-show="activeTab === 'register'" class="form-body">
              <div class="input-group" :class="{ 'focus': focusField === 'reg_username' }">
                <label>用户名</label>
                <div class="input-wrapper">
                  <span class="input-icon">👤</span>
                  <input
                    v-model="regForm.username"
                    placeholder="至少3个字符"
                    @focus="focusField = 'reg_username'"
                    @blur="focusField = ''"
                  />
                </div>
              </div>

              <div class="input-group" :class="{ 'focus': focusField === 'reg_realname' }">
                <label>姓名</label>
                <div class="input-wrapper">
                  <span class="input-icon">📝</span>
                  <input
                    v-model="regForm.real_name"
                    placeholder="真实姓名"
                    @focus="focusField = 'reg_realname'"
                    @blur="focusField = ''"
                  />
                </div>
              </div>

              <div class="input-group" :class="{ 'focus': focusField === 'reg_phone' }">
                <label>手机号</label>
                <div class="input-wrapper">
                  <span class="input-icon">📱</span>
                  <input
                    v-model="regForm.phone"
                    placeholder="手机号码"
                    @focus="focusField = 'reg_phone'"
                    @blur="focusField = ''"
                  />
                </div>
              </div>

              <div class="input-group" :class="{ 'focus': focusField === 'reg_password' }">
                <label>密码</label>
                <div class="input-wrapper">
                  <span class="input-icon">🔒</span>
                  <input
                    v-model="regForm.password"
                    :type="showRegPassword ? 'text' : 'password'"
                    placeholder="至少6位"
                    @focus="focusField = 'reg_password'"
                    @blur="focusField = ''"
                    @keyup.enter="handleRegister"
                  />
                  <span class="toggle-pwd" @click="showRegPassword = !showRegPassword">
                    {{ showRegPassword ? '👁' : '👁‍🗨' }}
                  </span>
                </div>
              </div>

              <div class="input-group captcha-group" :class="{ 'focus': focusField === 'reg_captcha' }">
                <label>验证码</label>
                <div class="captcha-row">
                  <div class="input-wrapper captcha-input">
                    <span class="input-icon">🔑</span>
                    <input
                      v-model="regForm.captcha_code"
                      placeholder="请输入验证码"
                      @focus="focusField = 'reg_captcha'"
                      @blur="focusField = ''"
                      @keyup.enter="handleRegister"
                      maxlength="4"
                    />
                  </div>
                  <div class="captcha-img" @click="refreshCaptcha('register')">
                    <img v-if="captchaImg.register" :src="captchaImg.register" alt="验证码" />
                    <span v-else class="captcha-loading">加载中</span>
                  </div>
                </div>
              </div>

              <button class="submit-btn" :class="{ 'loading': regLoading }" @click="handleRegister" :disabled="regLoading">
                <span v-if="!regLoading">注 册</span>
                <span v-else class="btn-loading">
                  <span class="spinner"></span>
                  注册中...
                </span>
              </button>
            </div>
          </div>

          <!-- 测试账号 -->
          <div class="test-section">
            <div class="divider"><span>测试账号</span></div>
            <div class="account-tags">
              <span v-for="a in testAccounts" :key="a.username" class="account-tag" @click="fillAccount(a)">
                {{ a.label }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { getCaptcha, getAllPermissions } from '@/api/user'
import axios from 'axios'
import { setToken, setUserInfo, setRolePermissions } from '@/utils/auth'

const router = useRouter()
const visible = ref(false)
const activeTab = ref<'login' | 'register'>('login')
const focusField = ref('')
const loading = ref(false)
const regLoading = ref(false)
const showPassword = ref(false)
const showRegPassword = ref(false)

const loginForm = reactive({ username: '', password: '', captcha_id: '', captcha_code: '' })
const regForm = reactive({ username: '', password: '', real_name: '', phone: '', captcha_id: '', captcha_code: '' })

const captchaImg = reactive<Record<string, string>>({ login: '', register: '' })

const refreshCaptcha = async (type: 'login' | 'register') => {
  try {
    const res: any = await getCaptcha()
    if (res?.captcha_id && res?.image) {
      if (type === 'login') {
        loginForm.captcha_id = res.captcha_id
        loginForm.captcha_code = ''
      } else {
        regForm.captcha_id = res.captcha_id
        regForm.captcha_code = ''
      }
      captchaImg[type] = res.image
    }
  } catch {}
}

const features = [
  { icon: '📊', text: '实时数据看板，经营一目了然' },
  { icon: '🍽', text: '智能点餐出餐，高效协同' },
  { icon: '📦', text: '库存自动预警，减少浪费' },
  { icon: '👥', text: '多角色权限，安全可控' },
]

const testAccounts = [
  { label: '管理员', username: 'admin', password: 'admin123' },
  { label: '店长', username: 'manager', password: 'manager123' },
  { label: '收银员', username: 'cashier', password: 'cashier123' },
  { label: '厨师', username: 'kitchen', password: 'kitchen123' },
  { label: '服务员', username: 'waiter', password: 'waiter123' },
]

const fillAccount = (a: { username: string; password: string }) => {
  activeTab.value = 'login'
  loginForm.username = a.username
  loginForm.password = a.password
}

const handleLogin = async () => {
  if (!loginForm.username || !loginForm.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  if (!loginForm.captcha_code) {
    ElMessage.warning('请输入验证码')
    return
  }
  loading.value = true
  try {
    const res = await axios.post('/api/user/login', {
      username: loginForm.username,
      password: loginForm.password,
      captcha_id: loginForm.captcha_id,
      captcha_code: loginForm.captcha_code,
    })
    if (res.data.code === 0) {
      const data = res.data.data
      setToken(data.token)
      setUserInfo({
        user_id: data.user_id,
        shop_id: data.shop_id,
        role: data.role,
        real_name: data.real_name,
        username: data.username,
      })
      // 加载权限配置
      try {
        const permRes: any = await getAllPermissions()
        if (permRes && typeof permRes === 'object') {
          setRolePermissions(permRes)
        }
      } catch {}
      ElMessage.success(`欢迎回来，${data.real_name || data.username}`)
      router.push('/')
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (err: any) {
    ElMessage.error(err.response?.data?.msg || '登录失败')
    refreshCaptcha('login')
  } finally {
    loading.value = false
  }
}

const handleRegister = async () => {
  if (!regForm.username || !regForm.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  if (regForm.username.length < 3) {
    ElMessage.warning('用户名至少3个字符')
    return
  }
  if (regForm.password.length < 6) {
    ElMessage.warning('密码至少6位')
    return
  }
  if (!regForm.captcha_code) {
    ElMessage.warning('请输入验证码')
    return
  }
  regLoading.value = true
  try {
    const res = await axios.post('/api/user/register', {
      username: regForm.username,
      password: regForm.password,
      real_name: regForm.real_name,
      phone: regForm.phone,
      captcha_id: regForm.captcha_id,
      captcha_code: regForm.captcha_code,
    })
    if (res.data.code === 0) {
      ElMessage.success('注册成功，请登录')
      loginForm.username = regForm.username
      loginForm.password = ''
      activeTab.value = 'login'
      regForm.username = ''
      regForm.password = ''
      regForm.real_name = ''
      regForm.phone = ''
    } else {
      ElMessage.error(res.data.msg)
    }
  } catch (err: any) {
    ElMessage.error(err.response?.data?.msg || '注册失败')
    refreshCaptcha('register')
  } finally {
    regLoading.value = false
  }
}

onMounted(() => {
  setTimeout(() => { visible.value = true }, 100)
  refreshCaptcha('login')
  refreshCaptcha('register')
})
</script>

<style scoped>
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f0f2f5;
  overflow: hidden;
  position: relative;
}

/* 动态背景 */
.bg-shapes {
  position: absolute;
  inset: 0;
  overflow: hidden;
  z-index: 0;
}

.shape {
  position: absolute;
  border-radius: 50%;
  filter: blur(100px);
}

.shape-1 {
  width: 600px; height: 600px;
  background: rgba(67, 160, 71, 0.08);
  top: -200px; left: -150px;
  animation: float1 20s ease-in-out infinite;
}

.shape-2 {
  width: 500px; height: 500px;
  background: rgba(102, 187, 106, 0.06);
  bottom: -150px; right: -100px;
  animation: float2 25s ease-in-out infinite;
}

.shape-3 {
  width: 400px; height: 400px;
  background: rgba(129, 199, 132, 0.06);
  top: 40%; left: 60%;
  animation: float3 18s ease-in-out infinite;
}

@keyframes float1 {
  0%, 100% { transform: translate(0, 0) scale(1); }
  33% { transform: translate(40px, -30px) scale(1.05); }
  66% { transform: translate(-20px, 20px) scale(0.95); }
}

@keyframes float2 {
  0%, 100% { transform: translate(0, 0) scale(1); }
  33% { transform: translate(-30px, 40px) scale(1.03); }
  66% { transform: translate(25px, -25px) scale(0.97); }
}

@keyframes float3 {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50% { transform: translate(30px, -40px) scale(1.05); }
}

/* 登录容器 */
.login-wrapper {
  display: flex;
  width: 880px;
  min-height: 540px;
  border-radius: 20px;
  overflow: hidden;
  box-shadow: 0 8px 40px rgba(0, 0, 0, 0.08), 0 0 0 1px rgba(0, 0, 0, 0.04);
  z-index: 1;
  opacity: 0;
  transform: translateY(20px) scale(0.98);
  transition: all 0.7s cubic-bezier(0.16, 1, 0.3, 1);
}

.login-wrapper.show {
  opacity: 1;
  transform: translateY(0) scale(1);
}

/* 左侧品牌 */
.brand-panel {
  width: 360px;
  background: linear-gradient(160deg, #388e3c 0%, #43a047 50%, #66bb6a 100%);
  padding: 44px 32px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  position: relative;
  overflow: hidden;
  flex-shrink: 0;
}

.brand-panel::before {
  content: '';
  position: absolute;
  inset: 0;
  background: url("data:image/svg+xml,%3Csvg width='60' height='60' viewBox='0 0 60 60' xmlns='http://www.w3.org/2000/svg'%3E%3Cg fill='none' fill-rule='evenodd'%3E%3Cg fill='%23ffffff' fill-opacity='0.05'%3E%3Cpath d='M36 34v-4h-2v4h-4v2h4v4h2v-4h4v-2h-4zm0-30V0h-2v4h-4v2h4v4h2V6h4V4h-4zM6 34v-4H4v4H0v2h4v4h2v-4h4v-2H6zM6 4V0H4v4H0v2h4v4h2V6h4V4H6z'/%3E%3C/g%3E%3C/g%3E%3C/svg%3E");
}

.brand-content {
  position: relative;
  z-index: 1;
}

.brand-logo {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 28px;
}

.brand-logo .logo-icon {
  width: 40px;
  height: 40px;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(10px);
  color: #fff;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  font-weight: bold;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.brand-logo .logo-text {
  color: #fff;
  font-size: 26px;
  font-weight: 700;
  letter-spacing: 2px;
}

.brand-title {
  color: #fff;
  font-size: 22px;
  font-weight: 700;
  margin: 0 0 8px;
  line-height: 1.5;
}

.brand-desc {
  color: rgba(255, 255, 255, 0.7);
  font-size: 13px;
  margin: 0 0 32px;
  letter-spacing: 3px;
}

.brand-features {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 10px;
  opacity: 0;
  animation: slideInLeft 0.5s ease forwards;
}

.feature-icon {
  font-size: 18px;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.15);
  border-radius: 8px;
}

.feature-text {
  color: rgba(255, 255, 255, 0.9);
  font-size: 13px;
}

@keyframes slideInLeft {
  from { opacity: 0; transform: translateX(-16px); }
  to { opacity: 1; transform: translateX(0); }
}

/* 右侧表单 */
.form-panel {
  flex: 1;
  background: #fff;
  padding: 32px 36px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.form-content {
  max-width: 340px;
  margin: 0 auto;
  width: 100%;
  display: flex;
  flex-direction: column;
}

.form-header {
  margin-bottom: 20px;
}

.form-header h2 {
  font-size: 22px;
  font-weight: 700;
  color: #1f2329;
  margin: 0 0 4px;
}

.form-header p {
  font-size: 13px;
  color: #8f959e;
  margin: 0;
}

/* Tab 切换 */
.tab-switch {
  display: flex;
  position: relative;
  background: #f0f1f5;
  border-radius: 10px;
  padding: 3px;
  margin-bottom: 22px;
  flex-shrink: 0;
}

.tab-btn {
  flex: 1;
  padding: 9px;
  border: none;
  background: transparent;
  font-size: 13px;
  font-weight: 600;
  color: #8f959e;
  cursor: pointer;
  position: relative;
  z-index: 1;
  transition: color 0.3s;
  border-radius: 8px;
}

.tab-btn.active {
  color: #43a047;
}

.tab-slider {
  position: absolute;
  top: 3px;
  left: 3px;
  width: calc(50% - 3px);
  height: calc(100% - 6px);
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
  transition: transform 0.35s cubic-bezier(0.16, 1, 0.3, 1);
}

.tab-slider.slide-right {
  transform: translateX(100%);
}

/* 表单区域 */
.form-body-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.form-body {
  display: flex;
  flex-direction: column;
}

/* 输入框 */
.input-group {
  margin-bottom: 14px;
}

.input-group label {
  display: block;
  font-size: 12px;
  font-weight: 600;
  color: #646a73;
  margin-bottom: 6px;
  transition: color 0.3s;
}

.input-group.focus label {
  color: #43a047;
}

.input-wrapper {
  display: flex;
  align-items: center;
  background: #f7f8fa;
  border: 2px solid transparent;
  border-radius: 10px;
  padding: 0 14px;
  transition: all 0.3s;
  height: 44px;
}

.input-group.focus .input-wrapper {
  background: #fff;
  border-color: #66bb6a;
  box-shadow: 0 0 0 3px rgba(67, 160, 71, 0.1);
}

.input-icon {
  font-size: 15px;
  margin-right: 10px;
  opacity: 0.4;
  transition: opacity 0.3s;
}

.input-group.focus .input-icon {
  opacity: 1;
}

.input-wrapper input {
  flex: 1;
  border: none;
  background: transparent;
  font-size: 14px;
  color: #1f2329;
  outline: none;
  height: 100%;
}

.input-wrapper input::placeholder {
  color: #b0b4ba;
}

.toggle-pwd {
  cursor: pointer;
  font-size: 15px;
  opacity: 0.35;
  transition: opacity 0.2s;
  user-select: none;
}

.toggle-pwd:hover {
  opacity: 0.7;
}

/* 验证码 */
.captcha-group {
  margin-bottom: 14px;
}

.captcha-row {
  display: flex;
  gap: 10px;
  align-items: stretch;
}

.captcha-input {
  flex: 1;
}

.captcha-img {
  width: 120px;
  height: 44px;
  border-radius: 10px;
  overflow: hidden;
  cursor: pointer;
  background: #f7f8fa;
  border: 2px solid #e5e6e8;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: border-color 0.3s;
  flex-shrink: 0;
}

.captcha-img:hover {
  border-color: #66bb6a;
}

.captcha-img img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.captcha-loading {
  font-size: 11px;
  color: #b0b4ba;
}

/* 提交按钮 */
.submit-btn {
  width: 100%;
  height: 46px;
  border: none;
  border-radius: 10px;
  background: #43a047;
  color: #fff;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s;
  position: relative;
  overflow: hidden;
  margin-top: 6px;
  letter-spacing: 4px;
  flex-shrink: 0;
}

.submit-btn::before {
  content: '';
  position: absolute;
  inset: 0;
  background: #66bb6a;
  opacity: 0;
  transition: opacity 0.3s;
}

.submit-btn:hover::before {
  opacity: 1;
}

.submit-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 6px 20px rgba(67, 160, 71, 0.3);
}

.submit-btn:active {
  transform: translateY(0);
}

.submit-btn span {
  position: relative;
  z-index: 1;
}

.submit-btn.loading {
  opacity: 0.8;
  cursor: not-allowed;
}

.btn-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.spinner {
  width: 16px;
  height: 16px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* 测试账号 */
.test-section {
  margin-top: 16px;
  flex-shrink: 0;
}

.divider {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 12px;
}

.divider::before,
.divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: #e5e6e8;
}

.divider span {
  font-size: 11px;
  color: #b0b4ba;
  white-space: nowrap;
}

.account-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  justify-content: center;
}

.account-tag {
  font-size: 11px;
  color: #43a047;
  background: #e8f5e9;
  border: 1px solid #c8e6c9;
  padding: 4px 12px;
  border-radius: 16px;
  cursor: pointer;
  transition: all 0.2s;
}

.account-tag:hover {
  background: #43a047;
  color: #fff;
  border-color: #43a047;
  transform: translateY(-1px);
}

/* 响应式 */
@media (max-width: 768px) {
  .login-wrapper {
    flex-direction: column;
    width: 92%;
    height: auto;
    max-height: 95vh;
    overflow-y: auto;
  }

  .brand-panel {
    width: 100%;
    padding: 24px 20px;
  }

  .form-panel {
    padding: 24px 20px;
  }
}
</style>
