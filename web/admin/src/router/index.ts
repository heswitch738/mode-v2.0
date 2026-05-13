import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
  },
  {
    path: '/signage/display',
    name: 'SignageDisplay',
    component: () => import('@/views/signage/Display.vue'),
  },
  {
    path: '/dashboard/screen',
    name: 'DashboardScreen',
    component: () => import('@/views/dashboard/Screen.vue'),
  },
  {
    path: '/',
    component: () => import('@/components/Layout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/Index.vue'),
        meta: { title: '数据看板' },
      },
      {
        path: 'menu/dishes',
        name: 'Dishes',
        component: () => import('@/views/menu/Dishes.vue'),
        meta: { title: '点餐管理' },
      },
      {
        path: 'order',
        name: 'Order',
        redirect: '/order/list',
        meta: { title: '订单管理' },
        children: [
          {
            path: 'list',
            name: 'OrderList',
            component: () => import('@/views/order/OrderList.vue'),
            meta: { title: '订单列表' },
          },
          {
            path: 'tables',
            name: 'Tables',
            component: () => import('@/views/order/Tables.vue'),
            meta: { title: '桌台管理' },
          },
          {
            path: 'merge',
            name: 'Merge',
            component: () => import('@/views/order/Merge.vue'),
            meta: { title: '桌台合并' },
          },
          {
            path: 'checkout',
            name: 'Checkout',
            component: () => import('@/views/order/Checkout.vue'),
            meta: { title: '结账管理' },
          },
          {
            path: 'trace',
            name: 'OrderTrace',
            component: () => import('@/views/order/OrderTrace.vue'),
            meta: { title: '订单溯源' },
          },
        ],
      },
      {
        path: 'inventory',
        name: 'Inventory',
        redirect: '/inventory/stocks',
        meta: { title: '库存管理' },
        children: [
          {
            path: 'ingredients',
            name: 'Ingredients',
            component: () => import('@/views/inventory/Ingredients.vue'),
            meta: { title: '原料管理' },
          },
          {
            path: 'stocks',
            name: 'Stocks',
            component: () => import('@/views/inventory/Stocks.vue'),
            meta: { title: '库存管理' },
          },
          {
            path: 'warning',
            name: 'StockWarning',
            component: () => import('@/views/inventory/Warning.vue'),
            meta: { title: '库存预警' },
          },
          {
            path: 'stock-logs',
            name: 'StockLogs',
            component: () => import('@/views/inventory/StockLogs.vue'),
            meta: { title: '库存流水' },
          },
          {
            path: 'purchase-orders',
            name: 'PurchaseOrders',
            component: () => import('@/views/inventory/PurchaseOrders.vue'),
            meta: { title: '采购管理' },
          },
        ],
      },
      {
        path: 'kitchen',
        name: 'Kitchen',
        component: () => import('@/views/kitchen/Index.vue'),
        meta: { title: '厨房显示' },
      },
      {
        path: 'member',
        name: 'Member',
        component: () => import('@/views/member/Index.vue'),
        meta: { title: '会员管理' },
      },
      {
        path: 'signage',
        name: 'Signage',
        component: () => import('@/views/signage/SignList.vue'),
        meta: { title: '营销展板' },
      },
      {
        path: 'staff',
        name: 'Staff',
        component: () => import('@/views/staff/Index.vue'),
        meta: { title: '员工管理' },
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('@/views/settings/Index.vue'),
        meta: { title: '门店设置' },
      },
      {
        path: 'finance',
        name: 'Finance',
        redirect: '/finance/revenue',
        meta: { title: '财务管理' },
        children: [
          {
            path: 'revenue',
            name: 'Revenue',
            component: () => import('@/views/finance/Revenue.vue'),
            meta: { title: '营收分析' },
          },
          {
            path: 'expenses',
            name: 'Expenses',
            component: () => import('@/views/finance/Expenses.vue'),
            meta: { title: '支出管理' },
          },
          {
            path: 'invoices',
            name: 'Invoices',
            component: () => import('@/views/finance/Invoice.vue'),
            meta: { title: '票据管理' },
          },
        ],
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  const userInfo = localStorage.getItem('userInfo')
  if (to.path !== '/login' && to.path !== '/signage/display' && to.path !== '/dashboard/screen' && (!token || !userInfo)) {
    next('/login')
  } else {
    next()
  }
})

export default router
