<template>
  <view class="order-page">
    <!-- 左侧分类 -->
    <scroll-view scroll-y class="sidebar">
      <view
        v-for="(cat, idx) in categories"
        :key="cat.id"
        class="sidebar-item"
        :class="{ active: activeCategory === idx }"
        @click="selectCategory(idx)"
      >
        <text class="sidebar-text">{{ cat.name }}</text>
      </view>
    </scroll-view>

    <!-- 右侧菜品列表 -->
    <scroll-view scroll-y class="dish-list" @scrolltolower="loadMore">
      <view v-for="dish in filteredDishes" :key="dish.id" class="dish-item">
        <view class="dish-img" @click="showSpec(dish)">
          <image v-if="dish.image" :src="resolveUrl(dish.image)" mode="aspectFill" class="img" />
          <view v-else class="img-placeholder">{{ dish.name.charAt(0) }}</view>
        </view>
        <view class="dish-info">
          <text class="dish-name">{{ dish.name }}</text>
          <text class="dish-desc" v-if="dish.description">{{ dish.description }}</text>
          <view class="dish-row">
            <text class="dish-price">¥{{ dish.base_price?.toFixed(2) }}</text>
            <view class="add-btn" @click="quickAdd(dish)">
              <text class="add-icon">+</text>
            </view>
          </view>
        </view>
      </view>
      <view v-if="filteredDishes.length === 0 && !loading" class="empty">该分类暂无菜品</view>
    </scroll-view>

    <!-- 底部购物车栏 -->
    <view class="cart-bar" v-if="cartStore.totalCount > 0">
      <view class="cart-left" @click="goCart">
        <view class="cart-icon-wrap">
          <text class="cart-icon">🛒</text>
          <view class="cart-badge">{{ cartStore.totalCount }}</view>
        </view>
        <text class="cart-total">¥{{ cartStore.totalAmount.toFixed(2) }}</text>
      </view>
      <view class="cart-right" @click="goCart">
        <text class="cart-btn-text">去结算</text>
      </view>
    </view>

    <!-- 规格选择弹窗 -->
    <view class="spec-mask" v-if="specVisible" @click="specVisible = false">
      <view class="spec-popup" @click.stop>
        <view class="spec-header">
          <text class="spec-title">{{ specDish?.name }}</text>
          <text class="spec-close" @click="specVisible = false">✕</text>
        </view>
        <view class="spec-body">
          <view v-if="specDish?.specs?.length" class="spec-group">
            <text class="spec-label">规格</text>
            <view class="spec-options">
              <view
                v-for="spec in specDish.specs"
                :key="spec.id"
                class="spec-option"
                :class="{ active: selectedSpec === spec.name }"
                @click="selectedSpec = spec.name; selectedPrice = specDish.base_price + (spec.price_diff || 0)"
              >
                <text>{{ spec.name }}</text>
              </view>
            </view>
          </view>
          <view v-if="specDish?.extras?.length" class="spec-group">
            <text class="spec-label">加料</text>
            <view class="spec-options">
              <view
                v-for="extra in specDish.extras"
                :key="extra.id"
                class="spec-option"
                :class="{ active: selectedExtras.includes(extra.name) }"
                @click="toggleExtra(extra)"
              >
                <text>{{ extra.name }} +¥{{ extra.price_diff?.toFixed(2) }}</text>
              </view>
            </view>
          </view>
          <view class="spec-qty">
            <text class="spec-label">数量</text>
            <view class="qty-control">
              <view class="qty-btn" @click="specQty = Math.max(1, specQty - 1)">-</view>
              <text class="qty-num">{{ specQty }}</text>
              <view class="qty-btn" @click="specQty++">+</view>
            </view>
          </view>
        </view>
        <view class="spec-footer">
          <text class="spec-price">¥{{ (selectedPrice * specQty).toFixed(2) }}</text>
          <button class="spec-add-btn" @click="addToCart">加入购物车</button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getCategories, getDishes } from '@/api/menu'
import { useCartStore } from '@/stores/cart'
import { resolveImageUrl } from '@/utils/request'

const cartStore = useCartStore()
const categories = ref<any[]>([])
const dishes = ref<any[]>([])
const activeCategory = ref(0)
const loading = ref(true)

const specVisible = ref(false)
const specDish = ref<any>(null)
const selectedSpec = ref('')
const selectedExtras = ref<string[]>([])
const selectedPrice = ref(0)
const specQty = ref(1)

const resolveUrl = (path: string) => resolveImageUrl(path)

const filteredDishes = computed(() => {
  const cat = categories.value[activeCategory.value]
  if (!cat) return dishes.value
  return dishes.value.filter(d => d.category_id === cat.id)
})

const selectCategory = (idx: number) => {
  activeCategory.value = idx
}

const quickAdd = (dish: any) => {
  if (dish.specs?.length > 0 || dish.extras?.length > 0) {
    showSpec(dish)
    return
  }
  cartStore.addItem({
    dishId: dish.id,
    dishName: dish.name,
    dishImage: dish.image || '',
    specName: '',
    extras: '',
    unitPrice: dish.base_price,
  })
  uni.showToast({ title: '已加入购物车', icon: 'success', duration: 800 })
}

const showSpec = async (dish: any) => {
  specDish.value = dish
  selectedSpec.value = dish.specs?.[0]?.name || ''
  selectedPrice.value = dish.base_price + (dish.specs?.[0]?.price_diff || 0)
  selectedExtras.value = []
  specQty.value = 1
  specVisible.value = true
}

const toggleExtra = (extra: any) => {
  const idx = selectedExtras.value.indexOf(extra.name)
  if (idx >= 0) {
    selectedExtras.value.splice(idx, 1)
    selectedPrice.value -= extra.price_diff || 0
  } else {
    selectedExtras.value.push(extra.name)
    selectedPrice.value += extra.price_diff || 0
  }
}

const addToCart = () => {
  cartStore.addItem({
    dishId: specDish.value.id,
    dishName: specDish.value.name,
    dishImage: specDish.value.image || '',
    specName: selectedSpec.value,
    extras: selectedExtras.value.join(','),
    unitPrice: selectedPrice.value,
  }, specQty.value)
  specVisible.value = false
  uni.showToast({ title: '已加入购物车', icon: 'success', duration: 800 })
}

const goCart = () => {
  uni.switchTab({ url: '/pages/cart/Index' })
}

const loadMore = () => {}

onMounted(async () => {
  try {
    const [cats, res]: [any, any] = await Promise.all([
      getCategories(),
      getDishes({ page: 1, page_size: 200, status: 1 }),
    ])
    categories.value = cats || []
    dishes.value = res?.list || []
  } catch {} finally {
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
.order-page {
  display: flex;
  height: 100vh;
  background: #F7F8FA;
}

.sidebar {
  width: 180rpx;
  background: #F0F1F5;
  height: 100%;
}

.sidebar-item {
  padding: 28rpx 16rpx;
  text-align: center;
  position: relative;
}

.sidebar-item.active {
  background: #fff;
}

.sidebar-item.active::before {
  content: '';
  position: absolute;
  left: 0;
  top: 20%;
  height: 60%;
  width: 6rpx;
  background: #5B7FFF;
  border-radius: 3rpx;
}

.sidebar-text {
  font-size: 26rpx;
  color: #6B6B7B;
}

.sidebar-item.active .sidebar-text {
  color: #5B7FFF;
  font-weight: 600;
}

.dish-list {
  flex: 1;
  height: 100%;
  padding: 16rpx;
  padding-bottom: 120rpx;
}

.dish-item {
  display: flex;
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  margin-bottom: 16rpx;
}

.dish-img {
  width: 180rpx;
  height: 180rpx;
  flex-shrink: 0;
  background: #F0F1F5;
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
  font-size: 48rpx;
  color: #ddd;
}

.dish-info {
  flex: 1;
  padding: 16rpx 20rpx;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.dish-name {
  font-size: 28rpx;
  font-weight: 500;
  color: #1A1A2E;
  display: block;
}

.dish-desc {
  font-size: 22rpx;
  color: #999AAA;
  margin-top: 8rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: block;
}

.dish-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 12rpx;
}

.dish-price {
  font-size: 32rpx;
  font-weight: 600;
  color: #5B7FFF;
}

.add-btn {
  width: 48rpx;
  height: 48rpx;
  background: #5B7FFF;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.add-icon {
  color: #fff;
  font-size: 36rpx;
  line-height: 1;
}

.empty {
  text-align: center;
  color: #999AAA;
  padding: 60rpx 0;
  font-size: 28rpx;
}

/* 底部购物车栏 */
.cart-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  height: 100rpx;
  background: #1A1A2E;
  display: flex;
  z-index: 100;
}

.cart-left {
  flex: 1;
  display: flex;
  align-items: center;
  padding-left: 32rpx;
  gap: 20rpx;
}

.cart-icon-wrap {
  position: relative;
}

.cart-icon {
  font-size: 44rpx;
}

.cart-badge {
  position: absolute;
  top: -10rpx;
  right: -16rpx;
  background: #5B7FFF;
  color: #fff;
  font-size: 20rpx;
  min-width: 32rpx;
  height: 32rpx;
  line-height: 32rpx;
  text-align: center;
  border-radius: 16rpx;
  padding: 0 6rpx;
}

.cart-total {
  color: #fff;
  font-size: 36rpx;
  font-weight: 600;
}

.cart-right {
  width: 240rpx;
  background: #5B7FFF;
  display: flex;
  align-items: center;
  justify-content: center;
}

.cart-btn-text {
  color: #fff;
  font-size: 30rpx;
  font-weight: 600;
}

/* 规格弹窗 */
.spec-mask {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 200;
  display: flex;
  align-items: flex-end;
}

.spec-popup {
  width: 100%;
  background: #fff;
  border-radius: 24rpx 24rpx 0 0;
  max-height: 80vh;
}

.spec-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 32rpx;
  border-bottom: 1rpx solid #EEEEF2;
}

.spec-title {
  font-size: 32rpx;
  font-weight: 600;
}

.spec-close {
  font-size: 36rpx;
  color: #999AAA;
  padding: 8rpx;
}

.spec-body {
  padding: 32rpx;
}

.spec-group {
  margin-bottom: 32rpx;
}

.spec-label {
  font-size: 28rpx;
  color: #6B6B7B;
  margin-bottom: 16rpx;
  display: block;
}

.spec-options {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}

.spec-option {
  padding: 12rpx 32rpx;
  background: #F7F8FA;
  border-radius: 8rpx;
  font-size: 26rpx;
  color: #1A1A2E;
}

.spec-option.active {
  background: #EEF2FF;
  color: #5B7FFF;
  border: 1rpx solid #5B7FFF;
}

.spec-qty {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.qty-control {
  display: flex;
  align-items: center;
  gap: 24rpx;
}

.qty-btn {
  width: 56rpx;
  height: 56rpx;
  background: #F7F8FA;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  color: #1A1A2E;
}

.qty-num {
  font-size: 32rpx;
  font-weight: 600;
  min-width: 48rpx;
  text-align: center;
}

.spec-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx 32rpx;
  border-top: 1rpx solid #EEEEF2;
  padding-bottom: calc(24rpx + env(safe-area-inset-bottom));
}

.spec-price {
  font-size: 40rpx;
  font-weight: 600;
  color: #5B7FFF;
}

.spec-add-btn {
  background: #5B7FFF;
  color: #fff;
  border: none;
  border-radius: 44rpx;
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 48rpx;
  font-size: 28rpx;
  font-weight: 600;
}
</style>
