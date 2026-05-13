<template>
  <el-container class="layout-container">
    <!-- 侧边栏 -->
    <el-aside :width="isCollapse ? '64px' : '220px'" class="aside">
      <!-- Logo 区域 -->
      <div class="sidebar-header">
        <span class="logo-icon">M</span>
        <span v-show="!isCollapse" class="logo-text">mode</span>
      </div>

      <!-- 导航菜单 -->
      <el-menu
        :default-active="activeMenu"
        :collapse="isCollapse"
        :collapse-transition="false"
        router
        class="sidebar-menu"
      >
        <!-- 运营 -->
        <template v-if="hasGroupAccess(menuGroups.operations)">
          <div v-show="!isCollapse" class="menu-group-title">运营</div>
          <template v-for="item in menuGroups.operations" :key="item.index">
            <el-menu-item v-if="hasMenuAccess(item.index)" :index="item.index">
              <el-icon><component :is="item.icon" /></el-icon>
              <template #title>{{ item.title }}</template>
            </el-menu-item>
          </template>
        </template>

        <!-- 库存 -->
        <template v-if="hasGroupAccess(menuGroups.inventory)">
          <div v-show="!isCollapse" class="menu-group-title">库存</div>
          <template v-for="item in menuGroups.inventory" :key="item.index">
            <el-menu-item v-if="hasMenuAccess(item.index)" :index="item.index">
              <el-icon><component :is="item.icon" /></el-icon>
              <template #title>{{ item.title }}</template>
            </el-menu-item>
          </template>
        </template>

        <!-- 财务 -->
        <template v-if="hasGroupAccess(menuGroups.finance)">
          <div v-show="!isCollapse" class="menu-group-title">财务</div>
          <template v-for="item in menuGroups.finance" :key="item.index">
            <el-menu-item v-if="hasMenuAccess(item.index)" :index="item.index">
              <el-icon><component :is="item.icon" /></el-icon>
              <template #title>{{ item.title }}</template>
            </el-menu-item>
          </template>
        </template>

        <!-- 门店 -->
        <template v-if="hasGroupAccess(menuGroups.other)">
          <div v-show="!isCollapse" class="menu-group-title">门店</div>
          <template v-for="item in menuGroups.other" :key="item.index">
            <el-menu-item v-if="hasMenuAccess(item.index)" :index="item.index">
              <el-icon><component :is="item.icon" /></el-icon>
              <template #title>{{ item.title }}</template>
            </el-menu-item>
          </template>
        </template>
      </el-menu>

      <!-- 折叠按钮 -->
      <div class="collapse-btn" @click="isCollapse = !isCollapse">
        <el-icon><Fold v-if="!isCollapse" /><Expand v-else /></el-icon>
      </div>
    </el-aside>

    <el-container class="right-container">
      <!-- 顶部信息栏 -->
      <el-header class="header">
        <div class="header-left">
          <span class="page-title">{{ currentPageTitle }}</span>
        </div>
        <div class="header-right">
          <el-badge :value="unreadCount" :hidden="unreadCount === 0" :max="99" class="notify-badge">
            <el-icon class="notify-icon" @click="showNotifications"><Bell /></el-icon>
          </el-badge>
          <el-divider direction="vertical" />
          <span class="user-role">{{ roleLabel }}</span>
          <el-dropdown trigger="click">
            <div class="user-info">
              <el-avatar :size="28" class="user-avatar">{{ userName.charAt(0) }}</el-avatar>
              <span class="user-name">{{ userName }}</span>
              <el-icon class="user-arrow"><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="handleSwitchAccount">切换账号</el-dropdown-item>
                <el-dropdown-item @click="handleLogout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <!-- 主内容区 -->
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>

    <!-- 通知抽屉 -->
    <el-drawer v-model="notifyDrawerVisible" title="消息通知" size="360px">
      <div style="display: flex; justify-content: space-between; margin-bottom: 12px">
        <el-button type="primary" link size="small" @click="handleMarkAllRead">全部已读</el-button>
      </div>
      <div v-if="notifications.length === 0" style="text-align: center; color: #909399; padding: 40px 0">暂无通知</div>
      <div v-for="n in notifications" :key="n.id" class="notify-item" :class="{ unread: n.is_read === 0 }" @click="handleReadNotify(n)">
        <div class="notify-title">{{ n.title }}</div>
        <div class="notify-content">{{ n.content }}</div>
        <div class="notify-time">{{ formatTime(n.created_at) }}</div>
      </div>
    </el-drawer>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowDown, DataBoard, Grid, Monitor, ForkSpoon,
  Document, Wallet, Box, DataAnalysis,
  User, Setting, Platform, UserFilled, Bell,
  Fold, Expand, Money, TrendCharts, Search,
  Tickets,
} from '@element-plus/icons-vue'
import { getUserInfo, logout, hasMenuAccess, roleLabels } from '@/utils/auth'
import { getNotifications, getUnreadCount, markRead, markAllRead } from '@/api/notify'

const route = useRoute()
const router = useRouter()
const isCollapse = ref(false)

const userInfo = computed(() => getUserInfo())
const userName = computed(() => userInfo.value?.real_name || userInfo.value?.username || '未登录')
const roleLabel = computed(() => roleLabels[userInfo.value?.role || ''] || '')

const activeMenu = computed(() => route.path)

// 当前页面标题
const pageTitles: Record<string, string> = {
  '/dashboard': '数据看板',
  '/order/tables': '桌台管理',
  '/kitchen': '厨房显示',
  '/menu/dishes': '点餐管理',
  '/order/list': '订单管理',
  '/order/checkout': '结账管理',
  '/order/trace': '订单溯源',
  '/inventory/stocks': '库存管理',
  '/inventory/stock-logs': '库存流水',
  '/inventory/purchase-orders': '采购管理',
  '/member': '会员管理',
  '/signage': '营销展板',
  '/staff': '员工管理',
  '/settings': '门店设置',
  '/finance/revenue': '营收分析',
  '/finance/expenses': '支出管理',
  '/finance/invoices': '票据管理',
}
const currentPageTitle = computed(() => pageTitles[route.path] || '')

// 侧边栏菜单分组
const menuGroups = {
  operations: [
    { index: '/dashboard', icon: DataBoard, title: '数据看板' },
    { index: '/order/tables', icon: Grid, title: '桌台管理' },
    { index: '/kitchen', icon: Monitor, title: '厨房显示' },
    { index: '/menu/dishes', icon: ForkSpoon, title: '点餐管理' },
    { index: '/order/list', icon: Document, title: '订单管理' },
    { index: '/order/trace', icon: Search, title: '订单溯源' },
    { index: '/order/checkout', icon: Wallet, title: '结账管理' },
  ],
  inventory: [
    { index: '/inventory/stocks', icon: Box, title: '库存管理' },
    { index: '/inventory/stock-logs', icon: DataAnalysis, title: '库存流水' },
    { index: '/inventory/purchase-orders', icon: Box, title: '采购管理' },
  ],
  finance: [
    { index: '/finance/revenue', icon: TrendCharts, title: '营收分析' },
    { index: '/finance/expenses', icon: Money, title: '支出管理' },
    { index: '/finance/invoices', icon: Tickets, title: '票据管理' },
  ],
  other: [
    { index: '/member', icon: UserFilled, title: '会员管理' },
    { index: '/signage', icon: Platform, title: '营销展板' },
    { index: '/staff', icon: User, title: '员工管理' },
    { index: '/settings', icon: Setting, title: '门店设置' },
  ],
}

const hasGroupAccess = (items: { index: string }[]) => items.some(item => hasMenuAccess(item.index))

const handleSwitchAccount = () => {
  logout()
}

const handleLogout = () => {
  logout()
}

// 通知相关
const unreadCount = ref(0)
const notifyDrawerVisible = ref(false)
const notifications = ref<any[]>([])
let notifyTimer: number | null = null

const formatTime = (t: string | null) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const loadUnreadCount = async () => {
  try {
    const res: any = await getUnreadCount()
    unreadCount.value = res?.count || 0
  } catch {}
}

const showNotifications = async () => {
  notifyDrawerVisible.value = true
  try {
    const res: any = await getNotifications({ page: 1, page_size: 50 })
    notifications.value = res?.list || []
  } catch {}
}

const handleReadNotify = async (n: any) => {
  if (n.is_read === 0) {
    try {
      await markRead(n.id)
      n.is_read = 1
      unreadCount.value = Math.max(0, unreadCount.value - 1)
    } catch {}
  }
}

const handleMarkAllRead = async () => {
  try {
    await markAllRead()
    notifications.value.forEach(n => n.is_read = 0)
    unreadCount.value = 0
  } catch {}
}

onMounted(() => {
  loadUnreadCount()
  notifyTimer = window.setInterval(loadUnreadCount, 60000)
})

onBeforeUnmount(() => {
  if (notifyTimer) clearInterval(notifyTimer)
})
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

/* 侧边栏 */
.aside {
  background: #fff;
  border-right: 1px solid #e5e6e8;
  display: flex;
  flex-direction: column;
  transition: width 0.3s;
  overflow: hidden;
}

.sidebar-header {
  height: 56px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 16px;
  border-bottom: 1px solid #f0f1f5;
  flex-shrink: 0;
}

.logo-icon {
  width: 32px;
  height: 32px;
  min-width: 32px;
  background: #3370ff;
  color: #fff;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: bold;
}

.logo-text {
  font-size: 18px;
  font-weight: 700;
  color: #1f2329;
  white-space: nowrap;
  letter-spacing: 1px;
}

.sidebar-menu {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  border-right: none;
  padding: 4px 0;
}

.menu-group-title {
  font-size: 11px;
  font-weight: 600;
  color: #8f959e;
  text-transform: uppercase;
  letter-spacing: 1px;
  padding: 16px 20px 6px;
  user-select: none;
}

:deep(.sidebar-menu .el-menu-item) {
  height: 40px;
  line-height: 40px;
  font-size: 13px;
  margin: 2px 8px;
  border-radius: 8px;
  padding: 0 16px !important;
  color: #646a73;
}

:deep(.sidebar-menu .el-menu-item:hover) {
  background: #f0f1f5 !important;
  color: #1f2329;
}

:deep(.sidebar-menu .el-menu-item.is-active) {
  background: #eef3ff !important;
  color: #3370ff !important;
  font-weight: 600;
}

/* 折叠状态 */
:deep(.sidebar-menu.el-menu--collapse) {
  padding: 4px 0;
}

:deep(.sidebar-menu.el-menu--collapse .el-menu-item) {
  margin: 2px 4px;
  padding: 0 !important;
  height: 40px;
  width: calc(100% - 8px);
  display: flex;
  align-items: center;
  justify-content: center;
}

:deep(.sidebar-menu.el-menu--collapse .el-menu-item .el-menu-tooltip__trigger) {
  padding: 0 !important;
  justify-content: center;
  position: relative;
}

:deep(.sidebar-menu.el-menu--collapse .el-menu-item .el-icon) {
  margin: 0;
  width: auto;
}

:deep(.sidebar-menu.el-menu--collapse .el-menu-item:hover) {
  background: #f0f1f5 !important;
}

:deep(.sidebar-menu.el-menu--collapse .el-menu-item.is-active) {
  background: #eef3ff !important;
}

/* 折叠按钮 */
.collapse-btn {
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: #8f959e;
  border-top: 1px solid #f0f1f5;
  flex-shrink: 0;
  transition: all 0.2s;
}

.collapse-btn:hover {
  color: #3370ff;
  background: #eef3ff;
}

/* 右侧容器 */
.right-container {
  flex: 1;
  overflow: hidden;
  flex-direction: column;
}

/* 顶部栏 */
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #e5e6e8;
  padding: 0 24px;
  height: 56px;
}

.page-title {
  font-size: 16px;
  font-weight: 600;
  color: #1f2329;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-right .el-divider--vertical {
  margin: 0 4px;
  border-left-color: #e5e6e8;
}

.notify-badge {
  cursor: pointer;
}

.notify-icon {
  font-size: 20px;
  cursor: pointer;
  color: #8f959e;
  transition: color 0.2s;
}

.notify-icon:hover {
  color: #3370ff;
}

.user-role {
  font-size: 12px;
  background: #eef3ff;
  color: #3370ff;
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 500;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 8px;
  transition: background 0.2s;
}

.user-info:hover {
  background: #f0f1f5;
}

.user-avatar {
  background: #3370ff;
  color: #fff;
  font-size: 13px;
  font-weight: 600;
}

.user-name {
  font-size: 14px;
  color: #1f2329;
}

.user-arrow {
  font-size: 12px;
  color: #8f959e;
}

/* 主内容区 */
.main {
  background-color: #f7f8fa;
  padding: 20px;
  overflow-y: auto;
}

/* 通知 */
.notify-item {
  padding: 12px;
  border-bottom: 1px solid #f0f1f5;
  cursor: pointer;
  transition: background 0.15s;
}

.notify-item:hover {
  background: #f7f8fa;
}

.notify-item.unread {
  background: #eef3ff;
}

.notify-title {
  font-weight: 500;
  font-size: 14px;
  color: #1f2329;
  margin-bottom: 4px;
}

.notify-content {
  font-size: 13px;
  color: #646a73;
  margin-bottom: 4px;
}

.notify-time {
  font-size: 12px;
  color: #8f959e;
}
</style>
