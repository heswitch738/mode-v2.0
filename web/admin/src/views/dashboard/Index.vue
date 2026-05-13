<template>
  <div class="dashboard" ref="dashboardRef">
    <!-- 顶部栏 -->
    <div class="dash-header">
      <div class="header-left">
        <h2 class="dash-title">数据看板</h2>
        <span class="dash-time">{{ currentTime }}</span>
      </div>
      <div class="header-right">
        <div class="time-tabs">
          <button
            v-for="item in timeOptions"
            :key="item.value"
            :class="['tab-btn', { active: timeRange === item.value }]"
            @click="timeRange = item.value; loadAll()"
          >{{ item.label }}</button>
        </div>
        <button class="btn-fullscreen" @click="toggleFullscreen">
          {{ isFullscreen ? '退出全屏' : '全屏' }}
        </button>
      </div>
    </div>

    <!-- 核心指标 -->
    <div class="metric-grid">
      <div class="metric-card" v-for="m in metricCards" :key="m.label">
        <div class="metric-top">
          <div class="metric-icon" :style="{ background: m.bg, color: m.color }">
            <span>{{ m.icon }}</span>
          </div>
          <div class="metric-change" :class="m.changeType">
            <template v-if="m.change !== undefined">
              {{ m.change >= 0 ? '+' : '' }}{{ m.change }}%
            </template>
          </div>
        </div>
        <div class="metric-value">{{ m.value }}</div>
        <div class="metric-label">{{ m.label }}</div>
      </div>
    </div>

    <!-- 图表区 -->
    <div class="chart-grid">
      <div class="chart-card chart-main">
        <div class="chart-card-header">
          <span class="chart-title">营收趋势</span>
        </div>
        <div ref="revenueChartRef" class="chart-body"></div>
      </div>
      <div class="chart-card chart-side">
        <div class="chart-card-header">
          <span class="chart-title">订单分布</span>
        </div>
        <div ref="orderPieRef" class="chart-body"></div>
      </div>
    </div>

    <div class="chart-grid">
      <div class="chart-card">
        <div class="chart-card-header">
          <span class="chart-title">热销排行 TOP10</span>
        </div>
        <div ref="dishBarRef" class="chart-body-tall"></div>
      </div>
      <div class="chart-card">
        <div class="chart-card-header">
          <span class="chart-title">最近订单</span>
          <button class="link-btn" @click="$router.push('/order/list')">查看全部</button>
        </div>
        <div class="order-list">
          <div class="order-row order-row-header">
            <span class="col-no">订单号</span>
            <span class="col-type">类型</span>
            <span class="col-table">桌号</span>
            <span class="col-amount">金额</span>
            <span class="col-status">状态</span>
          </div>
          <div class="order-row" v-for="o in recentOrders" :key="o.id">
            <span class="col-no">{{ o.order_no }}</span>
            <span class="col-type">
              <span class="type-tag" :class="'type-' + o.order_type">{{ orderTypeText(o.order_type) }}</span>
            </span>
            <span class="col-table">{{ o.table_no || '-' }}</span>
            <span class="col-amount">¥{{ o.total_amount?.toFixed(2) }}</span>
            <span class="col-status">
              <span class="status-dot" :class="'s-' + o.status"></span>
              {{ statusText(o.status) }}
            </span>
          </div>
          <div v-if="recentOrders.length === 0" class="empty-tip">暂无订单</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick, computed } from 'vue'
import * as echarts from 'echarts'
import { getOrders, getTables, getOrderStatistics } from '@/api/order'
import { getRevenueTrend, getDishRanking, getOrderTypeBreakdown } from '@/api/data'

const timeRange = ref('today')
const currentTime = ref('')
const dashboardRef = ref<HTMLElement>()
const isFullscreen = ref(false)
let timeTimer: number | null = null

const timeOptions = [
  { label: '今日', value: 'today' },
  { label: '本周', value: 'week' },
  { label: '本月', value: 'month' },
]

const toggleFullscreen = () => {
  const el = dashboardRef.value || document.documentElement
  if (!document.fullscreenElement) {
    el.requestFullscreen()
  } else {
    document.exitFullscreen()
  }
}

const onFullscreenChange = () => {
  isFullscreen.value = !!document.fullscreenElement
}

const updateTime = () => {
  const now = new Date()
  const weekDays = ['日', '一', '二', '三', '四', '五', '六']
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  const h = String(now.getHours()).padStart(2, '0')
  const min = String(now.getMinutes()).padStart(2, '0')
  const s = String(now.getSeconds()).padStart(2, '0')
  const w = weekDays[now.getDay()]
  currentTime.value = `${y}年${m}月${d}日 星期${w} ${h}:${min}:${s}`
}

const stats = ref({
  revenue: 12580.50,
  orders: 156,
  turnoverRate: '3.2',
  totalTables: 9,
  avgPrice: 80.64,
  revenueChange: 12.5,
  ordersChange: 8.3,
  avgPriceChange: 3.8,
})

const metricCards = computed(() => [
  {
    icon: '¥', label: '营业额',
    value: '¥' + stats.value.revenue.toFixed(2),
    bg: '#eef9ee', color: '#34a853',
    change: stats.value.revenueChange, changeType: stats.value.revenueChange >= 0 ? 'up' : 'down',
  },
  {
    icon: '#', label: '订单数',
    value: String(stats.value.orders),
    bg: '#eef3ff', color: '#4a90d9',
    change: stats.value.ordersChange, changeType: stats.value.ordersChange >= 0 ? 'up' : 'down',
  },
  {
    icon: '↻', label: '翻台率',
    value: stats.value.turnoverRate,
    bg: '#fff7ed', color: '#e8850c',
    change: undefined, changeType: '',
  },
  {
    icon: '客单', label: '平均客单价',
    value: '¥' + stats.value.avgPrice.toFixed(2),
    bg: '#fef2f2', color: '#e54b4b',
    change: stats.value.avgPriceChange, changeType: stats.value.avgPriceChange >= 0 ? 'up' : 'down',
  },
])

const recentOrders = ref<any[]>([])
const topDishes = ref<any[]>([])

const statusText = (s: number) => ({ 0: '待确认', 1: '已确认', 2: '制作中', 3: '已出餐', 4: '已完成', 5: '已取消' }[s] || '未知')
const orderTypeText = (t: number) => ({ 1: '堂食', 2: '外卖', 3: '自提' }[t] || '未知')

// Charts
const revenueChartRef = ref<HTMLElement>()
const orderPieRef = ref<HTMLElement>()
const dishBarRef = ref<HTMLElement>()
let revenueChart: echarts.ECharts | null = null
let orderPie: echarts.ECharts | null = null
let dishBar: echarts.ECharts | null = null

const chartTheme = {
  textColor: '#1f2329',
  subColor: '#8f959e',
  lineColor: '#e5e6e8',
  green: '#34a853',
  greenLight: '#eef9ee',
  blue: '#4a90d9',
  orange: '#e8850c',
  red: '#e54b4b',
}

const initRevenueChart = () => {
  if (!revenueChartRef.value) return
  revenueChart = echarts.init(revenueChartRef.value)
  const hours = Array.from({ length: 12 }, (_, i) => `${(i + 8).toString().padStart(2, '0')}:00`)
  revenueChart.setOption({
    tooltip: {
      trigger: 'axis',
      backgroundColor: '#fff',
      borderColor: '#e5e6e8',
      textStyle: { color: '#1f2329', fontSize: 13 },
      formatter: (params: any) => {
        const p = params[0]
        return `<div style="font-size:12px;color:#8f959e">${p.axisValue}</div><div style="font-size:15px;font-weight:600;margin-top:4px">¥${p.value.toLocaleString()}</div>`
      },
    },
    grid: { left: 55, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: hours, axisLabel: { fontSize: 11, color: chartTheme.subColor }, axisLine: { lineStyle: { color: chartTheme.lineColor } }, axisTick: { show: false } },
    yAxis: { type: 'value', axisLabel: { formatter: '¥{value}', fontSize: 11, color: chartTheme.subColor }, splitLine: { lineStyle: { color: '#f0f0f0', type: 'dashed' } }, axisLine: { show: false }, axisTick: { show: false } },
    series: [{
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      data: [820, 1580, 2450, 3200, 2800, 1950, 3100, 4200, 3800, 2600, 1800, 950],
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(52, 168, 83, 0.15)' },
          { offset: 1, color: 'rgba(52, 168, 83, 0.02)' },
        ]),
      },
      lineStyle: { color: chartTheme.green, width: 2.5 },
      itemStyle: { color: chartTheme.green, borderColor: '#fff', borderWidth: 2 },
    }],
  })
}

const initRevenueChartWithData = (data: any[]) => {
  if (!revenueChartRef.value) return
  revenueChart = echarts.init(revenueChartRef.value)
  const dates = data.map(d => d.date).reverse()
  const amounts = data.map(d => d.total_amount).reverse()
  revenueChart.setOption({
    tooltip: {
      trigger: 'axis',
      backgroundColor: '#fff',
      borderColor: '#e5e6e8',
      textStyle: { color: '#1f2329', fontSize: 13 },
      formatter: (params: any) => {
        const p = params[0]
        return `<div style="font-size:12px;color:#8f959e">${p.axisValue}</div><div style="font-size:15px;font-weight:600;margin-top:4px">¥${p.value.toLocaleString()}</div>`
      },
    },
    grid: { left: 55, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: dates, axisLabel: { fontSize: 11, color: chartTheme.subColor }, axisLine: { lineStyle: { color: chartTheme.lineColor } }, axisTick: { show: false } },
    yAxis: { type: 'value', axisLabel: { formatter: '¥{value}', fontSize: 11, color: chartTheme.subColor }, splitLine: { lineStyle: { color: '#f0f0f0', type: 'dashed' } }, axisLine: { show: false }, axisTick: { show: false } },
    series: [{
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      data: amounts,
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(52, 168, 83, 0.15)' },
          { offset: 1, color: 'rgba(52, 168, 83, 0.02)' },
        ]),
      },
      lineStyle: { color: chartTheme.green, width: 2.5 },
      itemStyle: { color: chartTheme.green, borderColor: '#fff', borderWidth: 2 },
    }],
  })
}

const initOrderPie = (data?: any[]) => {
  if (!orderPieRef.value) return
  orderPie = echarts.init(orderPieRef.value)
  const colors = [chartTheme.blue, chartTheme.orange, chartTheme.green]
  const pieData = (data || []).map((d, i) => ({
    value: d.count,
    name: d.name,
    itemStyle: { color: colors[i % 3] },
  }))
  if (pieData.length === 0) {
    pieData.push({ value: 0, name: '暂无数据', itemStyle: { color: '#d9dce1' } })
  }
  orderPie.setOption({
    tooltip: {
      trigger: 'item',
      backgroundColor: '#fff',
      borderColor: '#e5e6e8',
      textStyle: { color: '#1f2329', fontSize: 13 },
    },
    legend: { bottom: 0, textStyle: { fontSize: 12, color: chartTheme.subColor }, itemWidth: 10, itemHeight: 10, itemGap: 20 },
    series: [{
      type: 'pie',
      radius: ['45%', '70%'],
      center: ['50%', '42%'],
      avoidLabelOverlap: true,
      itemStyle: { borderRadius: 8, borderColor: '#fff', borderWidth: 3 },
      label: { show: true, formatter: '{b}\n{d}%', fontSize: 12, color: chartTheme.subColor },
      emphasis: { scaleSize: 6 },
      data: pieData,
    }],
  })
}

const initDishBar = () => {
  if (!dishBarRef.value) return
  dishBar = echarts.init(dishBarRef.value)
  const names = topDishes.value.map(d => d.name).slice(0, 10)
  const values = topDishes.value.map(d => d.sales_count || 0).slice(0, 10)

  if (names.length === 0) {
    names.push('暂无数据')
    values.push(0)
  }

  dishBar.setOption({
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' }, backgroundColor: '#fff', borderColor: '#e5e6e8', textStyle: { color: '#1f2329' } },
    grid: { left: 80, right: 40, top: 10, bottom: 30 },
    xAxis: { type: 'value', axisLabel: { fontSize: 11, color: chartTheme.subColor }, splitLine: { lineStyle: { color: '#f0f0f0', type: 'dashed' } }, axisLine: { show: false }, axisTick: { show: false } },
    yAxis: {
      type: 'category',
      data: names.reverse(),
      axisLabel: { fontSize: 12, color: chartTheme.textColor, width: 70, overflow: 'truncate' },
      axisLine: { show: false },
      axisTick: { show: false },
    },
    series: [{
      type: 'bar',
      data: values.reverse(),
      barWidth: 20,
      itemStyle: {
        borderRadius: [0, 6, 6, 0],
        color: new echarts.graphic.LinearGradient(0, 0, 1, 0, [
          { offset: 0, color: chartTheme.blue },
          { offset: 1, color: '#7db4f0' },
        ]),
      },
      label: { show: true, position: 'right', fontSize: 11, color: chartTheme.subColor, formatter: '{c}份' },
    }],
  })
}

const initDishBarWithData = (data: any[]) => {
  if (!dishBarRef.value) return
  dishBar = echarts.init(dishBarRef.value)
  const names = data.map(d => d.dish_name)
  const values = data.map(d => d.quantity)

  dishBar.setOption({
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' }, backgroundColor: '#fff', borderColor: '#e5e6e8', textStyle: { color: '#1f2329' } },
    grid: { left: 80, right: 40, top: 10, bottom: 30 },
    xAxis: { type: 'value', axisLabel: { fontSize: 11, color: chartTheme.subColor }, splitLine: { lineStyle: { color: '#f0f0f0', type: 'dashed' } }, axisLine: { show: false }, axisTick: { show: false } },
    yAxis: {
      type: 'category',
      data: names.reverse(),
      axisLabel: { fontSize: 12, color: chartTheme.textColor, width: 70, overflow: 'truncate' },
      axisLine: { show: false },
      axisTick: { show: false },
    },
    series: [{
      type: 'bar',
      data: values.reverse(),
      barWidth: 20,
      itemStyle: {
        borderRadius: [0, 6, 6, 0],
        color: new echarts.graphic.LinearGradient(0, 0, 1, 0, [
          { offset: 0, color: chartTheme.blue },
          { offset: 1, color: '#7db4f0' },
        ]),
      },
      label: { show: true, position: 'right', fontSize: 11, color: chartTheme.subColor, formatter: '{c}份' },
    }],
  })
}

const handleResize = () => {
  revenueChart?.resize()
  orderPie?.resize()
  dishBar?.resize()
}

const loadAll = async () => {
  try {
    const overview: any = await getOrderStatistics({ period: timeRange.value })
    if (overview) {
      stats.value.revenue = overview.total_amount || 0
      stats.value.orders = overview.order_count || 0
      stats.value.avgPrice = overview.avg_amount || 0
      stats.value.turnoverRate = overview.turnover_rate?.toFixed(1) || '0'
    }
  } catch {}

  try {
    const tables: any = await getTables()
    stats.value.totalTables = (tables || []).length
  } catch {}

  try {
    const orders: any = await getOrders({ page: 1, page_size: 5 })
    recentOrders.value = orders?.list || []
  } catch {}

  try {
    const trend: any = await getRevenueTrend({ period: timeRange.value, days: 14 })
    if (trend && trend.length > 0) {
      await nextTick()
      initRevenueChartWithData(trend)
    }
  } catch {
    await nextTick()
    initRevenueChart()
  }

  try {
    const dishes: any = await getDishRanking({ period: timeRange.value, limit: 10 })
    if (dishes && dishes.length > 0) {
      topDishes.value = dishes
      await nextTick()
      initDishBarWithData(dishes)
    } else {
      await nextTick()
      initDishBar()
    }
  } catch {
    await nextTick()
    initDishBar()
  }

  try {
    const orderTypes: any = await getOrderTypeBreakdown({ period: timeRange.value })
    await nextTick()
    if (orderTypes && orderTypes.length > 0) {
      initOrderPie(orderTypes)
    } else {
      initOrderPie()
    }
  } catch {
    await nextTick()
    initOrderPie()
  }
}

onMounted(() => {
  updateTime()
  timeTimer = window.setInterval(updateTime, 1000)
  loadAll()
  window.addEventListener('resize', handleResize)
  document.addEventListener('fullscreenchange', onFullscreenChange)
})

onBeforeUnmount(() => {
  if (timeTimer) clearInterval(timeTimer)
  window.removeEventListener('resize', handleResize)
  document.removeEventListener('fullscreenchange', onFullscreenChange)
  revenueChart?.dispose()
  orderPie?.dispose()
  dishBar?.dispose()
})
</script>

<style scoped>
.dashboard {
  min-height: 100%;
  background: #f7f8fa;
}

.dashboard:fullscreen {
  min-height: 100vh;
  padding: 24px;
  background: #f7f8fa;
  overflow-y: auto;
}

/* Header */
.dash-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}
.header-left {
  display: flex;
  align-items: baseline;
  gap: 16px;
}
.dash-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #1f2329;
}
.dash-time {
  font-size: 13px;
  color: #8f959e;
  font-variant-numeric: tabular-nums;
}
.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

/* Time Tabs */
.time-tabs {
  display: flex;
  background: #fff;
  border-radius: 8px;
  padding: 3px;
  border: 1px solid #e5e6e8;
}
.tab-btn {
  padding: 5px 16px;
  border: none;
  background: transparent;
  border-radius: 6px;
  font-size: 13px;
  color: #646a73;
  cursor: pointer;
  transition: all 0.2s;
}
.tab-btn.active {
  background: #3370ff;
  color: #fff;
  font-weight: 500;
}
.tab-btn:hover:not(.active) {
  background: #f0f1f5;
}

/* Fullscreen Button */
.btn-fullscreen {
  height: 32px;
  padding: 0 14px;
  background: #fff;
  color: #646a73;
  border: 1px solid #e5e6e8;
  border-radius: 8px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
}
.btn-fullscreen:hover {
  background: #3370ff;
  color: #fff;
  border-color: #3370ff;
}

/* Metric Grid */
.metric-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 16px;
}
.metric-card {
  background: #fff;
  border-radius: 10px;
  padding: 18px;
  border: 1.5px solid #e5e6e8;
  transition: box-shadow 0.2s;
  min-height: 110px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
.metric-card:hover {
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.06);
}
.metric-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
}
.metric-icon {
  width: 42px;
  height: 42px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 19px;
  font-weight: 700;
}
.metric-change {
  font-size: 12px;
  font-weight: 500;
  padding: 2px 8px;
  border-radius: 4px;
}
.metric-change.up {
  color: #34a853;
  background: #eef9ee;
}
.metric-change.down {
  color: #e54b4b;
  background: #fef2f2;
}
.metric-value {
  font-size: 22px;
  font-weight: 600;
  color: #1f2329;
  margin-bottom: 4px;
  font-variant-numeric: tabular-nums;
}
.metric-label {
  font-size: 13px;
  color: #8f959e;
}

/* Chart Grid */
.chart-grid {
  display: grid;
  grid-template-columns: 14fr 10fr;
  gap: 16px;
  margin-bottom: 16px;
}
.chart-grid:last-child {
  grid-template-columns: 1fr 1fr;
}
.chart-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  overflow: hidden;
}
.chart-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px 0;
}
.chart-title {
  font-size: 15px;
  font-weight: 600;
  color: #1f2329;
}
.link-btn {
  background: none;
  border: none;
  color: #3370ff;
  font-size: 13px;
  cursor: pointer;
  padding: 0;
}
.link-btn:hover {
  text-decoration: underline;
}
.chart-body {
  height: 300px;
  padding: 10px 10px 0;
}
.chart-body-tall {
  height: 340px;
  padding: 10px 10px 0;
}

/* Order List */
.order-list {
  padding: 12px 20px 16px;
}
.order-row {
  display: flex;
  align-items: center;
  padding: 10px 0;
  font-size: 13px;
  color: #1f2329;
  border-bottom: 1px solid #f0f1f5;
}
.order-row:last-child {
  border-bottom: none;
}
.order-row-header {
  font-size: 12px;
  color: #8f959e;
  font-weight: 500;
  padding-bottom: 8px;
}
.col-no { flex: 2; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.col-type { flex: 1; }
.col-table { flex: 0.6; }
.col-amount { flex: 1; font-weight: 500; }
.col-status { flex: 1; display: flex; align-items: center; gap: 6px; }

.type-tag {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 4px;
  font-size: 12px;
}
.type-1 { background: #eef3ff; color: #4a90d9; }
.type-2 { background: #fff7ed; color: #e8850c; }
.type-3 { background: #eef9ee; color: #34a853; }

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  display: inline-block;
}
.s-0 { background: #8f959e; }
.s-1 { background: #e8850c; }
.s-2 { background: #3370ff; }
.s-3 { background: #34a853; }
.s-4 { background: #34a853; }
.s-5 { background: #e54b4b; }

.empty-tip {
  text-align: center;
  padding: 40px 0;
  color: #8f959e;
  font-size: 13px;
}
</style>
