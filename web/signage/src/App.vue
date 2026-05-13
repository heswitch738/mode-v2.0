<template>
  <div class="signage-display" :class="signData?.template_type">
    <!-- 加载中 -->
    <div v-if="loading" class="loading">
      <div class="spinner"></div>
      <span>加载中...</span>
    </div>

    <!-- 错误 -->
    <div v-else-if="error" class="error">
      <span>{{ error }}</span>
    </div>

    <!-- 图片轮播模板 -->
    <template v-else-if="signData?.template_type === 'image_carousel'">
      <div class="carousel">
        <transition-group name="fade">
          <div
            v-for="(slide, index) in activeSlides"
            :key="slide.id"
            v-show="currentIndex % activeSlides.length === index"
            class="carousel-slide"
          >
            <img v-if="slide.image_url" :src="slide.image_url" class="carousel-img" />
            <div class="carousel-overlay" v-if="slide.title || slide.content">
              <h2 v-if="slide.title">{{ slide.title }}</h2>
              <p v-if="slide.content">{{ slide.content }}</p>
            </div>
          </div>
        </transition-group>
        <!-- 指示器 -->
        <div class="carousel-dots">
          <span
            v-for="(slide, index) in activeSlides"
            :key="slide.id"
            :class="{ active: currentIndex % activeSlides.length === index }"
          ></span>
        </div>
      </div>
    </template>

    <!-- 图文混排模板 -->
    <template v-else-if="signData?.template_type === 'text_image'">
      <div class="text-image">
        <transition-group name="slide-up">
          <div
            v-for="(slide, index) in activeSlides"
            :key="slide.id"
            v-show="currentIndex % activeSlides.length === index"
            class="text-card"
          >
            <div class="text-content">
              <h1 v-if="slide.title">{{ slide.title }}</h1>
              <p v-if="slide.content" class="main-text">{{ slide.content }}</p>
            </div>
            <img v-if="slide.image_url" :src="slide.image_url" class="text-img" />
          </div>
        </transition-group>
      </div>
    </template>

    <!-- 菜单展示模板 -->
    <template v-else-if="signData?.template_type === 'menu'">
      <div class="menu-display">
        <div class="menu-header">
          <h1>今日菜单</h1>
        </div>
        <div class="menu-grid">
          <div v-for="cat in menuData" :key="cat.name" class="menu-category">
            <h2 class="cat-name">{{ cat.name }}</h2>
            <div class="cat-items">
              <div v-for="dish in cat.dishes" :key="dish.id" class="menu-item">
                <span class="dish-name">{{ dish.name }}</span>
                <span class="dish-price">¥{{ dish.base_price?.toFixed(2) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- 底部信息栏 -->
    <div class="footer-bar" v-if="signData">
      <span class="sign-name">{{ signData.name }}</span>
      <span class="current-time">{{ currentTime }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import axios from 'axios'

interface Slide {
  id: number
  title: string
  content: string
  image_url: string
  link_url: string
  duration: number
  sort: number
  status: number
}

interface SignData {
  id: number
  name: string
  template_type: string
  category_id: number
  refresh_interval: number
  slides: Slide[]
}

interface Dish {
  id: number
  name: string
  base_price: number
  category_id: number
}

interface Category {
  id: number
  name: string
}

const signData = ref<SignData | null>(null)
const menuData = ref<{ name: string; dishes: Dish[] }[]>([])
const loading = ref(true)
const error = ref('')
const currentIndex = ref(0)
const currentTime = ref('')
let slideTimer: number | null = null
let refreshTimer: number | null = null
let clockTimer: number | null = null

const activeSlides = computed(() => {
  return (signData.value?.slides || []).filter(s => s.status === 1).sort((a, b) => a.sort - b.sort)
})

const getSignId = () => {
  const params = new URLSearchParams(window.location.search)
  return parseInt(params.get('id') || '1')
}

const loadSign = async (isRefresh = false) => {
  try {
    const id = getSignId()
    const res = await axios.get(`/api/signage/display/${id}`)
    const data = res.data?.data || res.data
    signData.value = data

    if (data?.template_type === 'menu') {
      await loadMenu(data.category_id)
    }

    if (!isRefresh) {
      startSlideTimer()
    }
  } catch (err: any) {
    error.value = '加载失败: ' + (err.message || '未知错误')
  } finally {
    loading.value = false
  }
}

const loadMenu = async (categoryId: number) => {
  try {
    // 加载分类
    const catRes = await axios.get('/api/menu/categories')
    const categories: Category[] = catRes.data?.data || catRes.data || []

    // 加载菜品
    const dishRes = await axios.get('/api/menu/dishes', { params: { page_size: 100 } })
    const dishes: Dish[] = dishRes.data?.data?.list || dishRes.data?.list || []

    // 按分类分组
    const filtered = categoryId > 0 ? categories.filter(c => c.id === categoryId) : categories
    menuData.value = filtered.map(cat => ({
      name: cat.name,
      dishes: dishes.filter(d => d.category_id === cat.id),
    })).filter(g => g.dishes.length > 0)
  } catch (err) {
    console.error('Failed to load menu:', err)
  }
}

const startSlideTimer = () => {
  if (slideTimer) clearTimeout(slideTimer)
  const slides = activeSlides.value
  if (slides.length <= 1) return

  const duration = slides[currentIndex.value % slides.length]?.duration || 5
  slideTimer = window.setTimeout(() => {
    currentIndex.value++
    startSlideTimer()
  }, duration * 1000)
}

const updateTime = () => {
  currentTime.value = new Date().toLocaleString('zh-CN', {
    year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit',
  })
}

onMounted(() => {
  updateTime()
  clockTimer = window.setInterval(updateTime, 1000)
  loadSign()
  // 定期刷新数据
  refreshTimer = window.setInterval(() => loadSign(true), 30000)
})

onUnmounted(() => {
  if (slideTimer) clearTimeout(slideTimer)
  if (refreshTimer) clearInterval(refreshTimer)
  if (clockTimer) clearInterval(clockTimer)
})
</script>

<style>
/* 全局样式 */
.signage-display {
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  font-family: 'PingFang SC', 'Microsoft YaHei', sans-serif;
  position: relative;
}

/* 加载和错误 */
.loading, .error {
  width: 100vw;
  height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: #1a1a2e;
  color: #fff;
  font-size: 24px;
}

.spinner {
  width: 48px;
  height: 48px;
  border: 4px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
  margin-bottom: 16px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.error { color: #ff6b6b; }

/* ========== 图片轮播 ========== */
.carousel {
  width: 100vw;
  height: 100vh;
  position: relative;
  background: #000;
}

.carousel-slide {
  position: absolute;
  inset: 0;
}

.carousel-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.carousel-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 60px 40px 40px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.7));
}

.carousel-overlay h2 {
  font-size: 48px;
  color: #fff;
  margin-bottom: 12px;
  text-shadow: 0 2px 8px rgba(0, 0, 0, 0.5);
}

.carousel-overlay p {
  font-size: 28px;
  color: #ddd;
}

.carousel-dots {
  position: absolute;
  bottom: 30px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  gap: 10px;
  z-index: 10;
}

.carousel-dots span {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.4);
  transition: all 0.3s;
}

.carousel-dots span.active {
  background: #fff;
  transform: scale(1.3);
}

/* ========== 图文混排 ========== */
.text-image {
  width: 100vw;
  height: 100vh;
  background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.text-card {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px;
  gap: 60px;
}

.text-content {
  flex: 1;
  max-width: 600px;
}

.text-content h1 {
  font-size: 64px;
  color: #e94560;
  margin-bottom: 24px;
  line-height: 1.2;
}

.text-content .main-text {
  font-size: 32px;
  color: #ddd;
  line-height: 1.6;
}

.text-img {
  max-width: 45%;
  max-height: 70vh;
  object-fit: contain;
  border-radius: 16px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
}

/* ========== 菜单展示 ========== */
.menu-display {
  width: 100vw;
  height: 100vh;
  background: linear-gradient(135deg, #0f0c29 0%, #302b63 50%, #24243e 100%);
  padding: 40px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.menu-header {
  text-align: center;
  margin-bottom: 30px;
}

.menu-header h1 {
  font-size: 48px;
  color: #ffd700;
  text-shadow: 0 2px 10px rgba(255, 215, 0, 0.3);
}

.menu-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 30px;
  overflow-y: auto;
}

.menu-category {
  background: rgba(255, 255, 255, 0.05);
  border-radius: 16px;
  padding: 24px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.cat-name {
  font-size: 28px;
  color: #ffd700;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid rgba(255, 215, 0, 0.2);
}

.menu-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px dashed rgba(255, 255, 255, 0.05);
}

.dish-name {
  font-size: 22px;
  color: #fff;
}

.dish-price {
  font-size: 24px;
  color: #e94560;
  font-weight: bold;
}

/* ========== 底部信息栏 ========== */
.footer-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  height: 40px;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  z-index: 100;
}

.sign-name {
  color: rgba(255, 255, 255, 0.6);
  font-size: 14px;
}

.current-time {
  color: rgba(255, 255, 255, 0.6);
  font-size: 14px;
}

/* ========== 过渡动画 ========== */
.fade-enter-active, .fade-leave-active {
  transition: opacity 1s ease;
}
.fade-enter-from, .fade-leave-to {
  opacity: 0;
}

.slide-up-enter-active, .slide-up-leave-active {
  transition: all 0.8s ease;
}
.slide-up-enter-from {
  opacity: 0;
  transform: translateY(30px);
}
.slide-up-leave-to {
  opacity: 0;
  transform: translateY(-30px);
}
</style>
