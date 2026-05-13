<template>
  <view class="home-page">
    <!-- Banner -->
    <view class="banner">
      <view class="banner-content">
        <text class="banner-title">Mode 餐厅</text>
        <text class="banner-desc">美味从这里开始</text>
      </view>
    </view>

    <!-- 分类导航 -->
    <view class="section">
      <text class="section-title">菜品分类</text>
      <scroll-view scroll-x class="category-scroll">
        <view class="category-list">
          <view
            v-for="cat in categories"
            :key="cat.id"
            class="category-item"
            @click="goOrder(cat.id)"
          >
            <view class="cat-icon">{{ cat.name.charAt(0) }}</view>
            <text class="cat-name">{{ cat.name }}</text>
          </view>
        </view>
      </scroll-view>
    </view>

    <!-- 热销菜品 -->
    <view class="section">
      <text class="section-title">热销推荐</text>
      <view class="dish-grid">
        <view v-for="dish in hotDishes" :key="dish.id" class="dish-card" @click="goOrder()">
          <view class="dish-img">
            <image v-if="dish.image" :src="resolveUrl(dish.image)" mode="aspectFill" class="img" />
            <view v-else class="img-placeholder">{{ dish.name.charAt(0) }}</view>
          </view>
          <view class="dish-info">
            <text class="dish-name">{{ dish.name }}</text>
            <view class="dish-bottom">
              <text class="dish-price">¥{{ dish.base_price?.toFixed(2) }}</text>
              <text class="dish-sales">月售{{ dish.sales_count || 0 }}</text>
            </view>
          </view>
        </view>
      </view>
      <view v-if="hotDishes.length === 0 && !loading" class="empty">暂无菜品</view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getCategories, getDishes } from '@/api/menu'
import { resolveImageUrl } from '@/utils/request'

const categories = ref<any[]>([])
const hotDishes = ref<any[]>([])
const loading = ref(true)

const resolveUrl = (path: string) => resolveImageUrl(path)

const goOrder = (categoryId?: number) => {
  uni.switchTab({ url: '/pages/order/Index' })
}

onMounted(async () => {
  try {
    const [cats, dishes]: [any, any] = await Promise.all([
      getCategories(),
      getDishes({ page: 1, page_size: 8, status: 1 }),
    ])
    categories.value = cats || []
    hotDishes.value = dishes?.list || []
  } catch {} finally {
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
.home-page {
  min-height: 100vh;
  background: #F7F8FA;
}

.banner {
  height: 300rpx;
  background: linear-gradient(135deg, #5B7FFF, #8DA4FF);
  display: flex;
  align-items: center;
  padding: 0 48rpx;
}

.banner-content {
  color: #fff;
}

.banner-title {
  font-size: 48rpx;
  font-weight: bold;
  display: block;
  margin-bottom: 12rpx;
}

.banner-desc {
  font-size: 28rpx;
  opacity: 0.9;
}

.section {
  padding: 24rpx;
}

.section-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #1A1A2E;
  margin-bottom: 20rpx;
  display: block;
}

.category-scroll {
  white-space: nowrap;
}

.category-list {
  display: inline-flex;
  gap: 24rpx;
  padding-bottom: 8rpx;
}

.category-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
}

.cat-icon {
  width: 96rpx;
  height: 96rpx;
  background: #fff;
  border-radius: 24rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 36rpx;
  color: #5B7FFF;
  font-weight: 600;
  box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.06);
}

.cat-name {
  font-size: 24rpx;
  color: #6B6B7B;
}

.dish-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16rpx;
}

.dish-card {
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
}

.dish-img {
  height: 200rpx;
  background: #f8f8f8;
}

.img {
  width: 100%;
  height: 100%;
}

.img-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 56rpx;
  color: #ddd;
}

.dish-info {
  padding: 16rpx;
}

.dish-name {
  font-size: 28rpx;
  font-weight: 500;
  color: #1A1A2E;
  display: block;
  margin-bottom: 8rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dish-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.dish-price {
  font-size: 32rpx;
  font-weight: 600;
  color: #5B7FFF;
}

.dish-sales {
  font-size: 22rpx;
  color: #999AAA;
}

.empty {
  text-align: center;
  color: #999AAA;
  padding: 60rpx 0;
  font-size: 28rpx;
}
</style>
