<template>
  <div class="display-page" v-if="sign">
    <!-- 图片轮播模板 -->
    <div v-if="sign.template_type === 'image_carousel'" class="carousel-container">
      <transition name="fade" mode="out-in">
        <div :key="currentIndex" class="slide">
          <img
            v-if="currentSlide?.image_url"
            :src="currentSlide.image_url"
            class="slide-img"
            @error="onImgError"
          />
          <div v-if="currentSlide?.title || currentSlide?.content" class="slide-overlay">
            <h2 v-if="currentSlide.title">{{ currentSlide.title }}</h2>
            <p v-if="currentSlide.content">{{ currentSlide.content }}</p>
          </div>
        </div>
      </transition>
    </div>

    <!-- 图文混排模板 -->
    <div v-else-if="sign.template_type === 'text_image'" class="text-image-container">
      <transition name="fade" mode="out-in">
        <div :key="currentIndex" class="text-image-slide">
          <div class="text-side">
            <h1 v-if="currentSlide?.title">{{ currentSlide.title }}</h1>
            <p v-if="currentSlide?.content">{{ currentSlide.content }}</p>
          </div>
          <div class="image-side">
            <img
              v-if="currentSlide?.image_url"
              :src="currentSlide.image_url"
              class="side-img"
              @error="onImgError"
            />
          </div>
        </div>
      </transition>
    </div>

    <!-- 底部指示器 -->
    <div v-if="sign.template_type !== 'menu' && slides.length > 1" class="indicators">
      <span
        v-for="(_, idx) in slides"
        :key="idx"
        class="dot"
        :class="{ active: idx === currentIndex }"
        @click="currentIndex = idx"
      />
    </div>
  </div>

  <!-- 加载/错误状态 -->
  <div v-else-if="error" class="error-page">
    <p>{{ error }}</p>
  </div>
  <div v-else class="loading-page">
    <p>加载中...</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { getDisplaySign } from '@/api/signage'

const route = useRoute()

const sign = ref<any>(null)
const slides = ref<any[]>([])
const currentIndex = ref(0)
const error = ref('')
let timer: number | null = null

const currentSlide = computed(() => slides.value[currentIndex.value] || null)

const onImgError = (e: Event) => {
  const img = e.target as HTMLImageElement
  img.style.display = 'none'
}

const loadSign = async () => {
  const id = Number(route.query.id)
  if (!id) {
    error.value = '缺少招牌ID'
    return
  }
  try {
    const res: any = await getDisplaySign(id)
    sign.value = res
    slides.value = (res.slides || []).filter((s: any) => s.status === 1)
    if (slides.value.length > 0) {
      startTimer()
    }
  } catch {
    error.value = '加载失败'
  }
}

const startTimer = () => {
  stopTimer()
  const duration = currentSlide.value?.duration || sign.value?.refresh_interval || 5
  timer = window.setTimeout(() => {
    currentIndex.value = (currentIndex.value + 1) % slides.value.length
    startTimer()
  }, duration * 1000)
}

const stopTimer = () => {
  if (timer) {
    clearTimeout(timer)
    timer = null
  }
}

onMounted(() => {
  loadSign()
})

onBeforeUnmount(() => {
  stopTimer()
})
</script>

<style scoped>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

.display-page {
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  background: #000;
  position: relative;
}

/* 图片轮播 */
.carousel-container {
  width: 100%;
  height: 100%;
}

.slide {
  width: 100%;
  height: 100%;
  position: relative;
}

.slide-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.slide-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 40px 60px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.7));
  color: #fff;
}

.slide-overlay h2 {
  font-size: 36px;
  margin-bottom: 12px;
}

.slide-overlay p {
  font-size: 20px;
  opacity: 0.9;
}

/* 图文混排 */
.text-image-container {
  width: 100%;
  height: 100%;
}

.text-image-slide {
  width: 100%;
  height: 100%;
  display: flex;
}

.text-side {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 60px;
  background: #fff;
}

.text-side h1 {
  font-size: 42px;
  color: #1a1a2e;
  margin-bottom: 20px;
}

.text-side p {
  font-size: 22px;
  color: #6b6b7b;
  line-height: 1.6;
}

.image-side {
  flex: 1;
  overflow: hidden;
}

.side-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

/* 指示器 */
.indicators {
  position: absolute;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  gap: 10px;
}

.dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.4);
  cursor: pointer;
  transition: all 0.3s;
}

.dot.active {
  background: #fff;
  transform: scale(1.3);
}

/* 过渡动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.6s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* 加载/错误 */
.loading-page,
.error-page {
  width: 100vw;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #000;
  color: #fff;
  font-size: 20px;
}
</style>
