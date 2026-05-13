<template>
  <div class="screen-dashboard" ref="screenRef">
    <div class="screen-header">
      <div class="header-left">
        <h2 class="page-title">数据看板</h2>
        <span class="current-time">{{ currentTime }}</span>
      </div>
      <div class="header-right">
        <div class="tab-buttons">
          <button
            :class="['tab-btn', { active: timeRange === 'today' }]"
            @click="timeRange = 'today'; loadAll()"
          >今日</button>
          <button
            :class="['tab-btn', { active: timeRange === 'week' }]"
            @click="timeRange = 'week'; loadAll()"
          >本周</button>
          <button
            :class="['tab-btn', { active: timeRange === 'month' }]"
            @click="timeRange = 'month'; loadAll()"
          >本月</button>
        </div>
        <button class="btn-fullscreen" @click="toggleFullscreen">
          {{ isFullscreen ? '退出全屏' : '全屏' }}
        </button>
      </div>
    </div>

    <!-- 数据卡片 -->
    <el-row :gutter="16" class="stat-cards">
      <el-col :span="6">
        <el-card shadow="never">
          <div class="stat-icon" style="background: #e8f5e9"><span style="color: #4caf50">¥</span></div>
          <div class="stat-info">
            <div class="stat-label">营业额</div>
            <div class="stat-value">¥{{ stats.revenue.toFixed(2) }}</div>
            <div class="stat-compare" :class="stats.revenueChange >= 0 ? 'up' : 'down'">
              {{ stats.revenueChange >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.revenueChange) }}%
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="never">
          <div class="stat-icon" style="background: #e8f5e9"><span style="color: #43a047">#</span></div>
          <div class="stat-info">
            <div class="stat-label">订单数</div>
            <div class="stat-value">{{ stats.orders }}</div>
            <div class="stat-compare" :class="stats.ordersChange >= 0 ? 'up' : 'down'">
              {{ stats.ordersChange >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.ordersChange) }}%
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="never">
          <div class="stat-icon" style="background: #fff3e0"><span style="color: #ff9800">↻</span></div>
          <div class="stat-info">
            <div class="stat-label">翻台率</div>
            <div class="stat-value">{{ stats.turnoverRate }}</div>
            <div class="stat-compare">共 {{ stats.totalTables }} 桌</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="never">
          <div class="stat-icon" style="background: #fce4ec"><span style="color: #e91e63">客单</span></div>
          <div class="stat-info">
            <div class="stat-label">平均客单价</div>
            <div class="stat-value">¥{{ stats.avgPrice.toFixed(2) }}</div>
            <div class="stat-compare" :class="stats.avgPriceChange >= 0 ? 'up' : 'down'">
              {{ stats.avgPriceChange >= 0 ? '↑' : '↓' }} {{ Math.abs(stats.avgPriceChange) }}%
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 图表区 -->
    <el-row :gutter="16" class="chart-row">
      <el-col :span="14">
        <el-card shadow="never">
          <template #header><span>营收趋势</span></template>
          <div ref="revenueChartRef" style="height: 340px"></div>
        </el-card>
      </el-col>
      <el-col :span="10">
        <el-card shadow="never">
          <template #header><span>订单分布</span></template>
          <div ref="orderPieRef" style="height: 340px"></div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" class="chart-row">
      <el-col :span="12">
        <el-card shadow="never">
          <template #header><span>热销排行 TOP10</span></template>
          <div ref="dishBarRef" style="height: 360px"></div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card shadow="never">
          <template #header>
            <div class="card-header">
              <span>最近订单</span>
            </div>
          </template>
          <el-table :data="recentOrders" stripe size="small" style="width: 100%">
            <el-table-column prop="order_no" label="订单号" min-width="150" />
            <el-table-column label="类型" width="70">
              <template #default="{ row }">
                <el-tag size="small" :type="orderTypeTag(row.order_type)">{{ orderTypeText(row.order_type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="table_no" label="桌号" width="60" />
            <el-table-column prop="total_amount" label="金额" width="80">
              <template #default="{ row }">¥{{ row.total_amount?.toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="statusType(row.status)" size="small">{{ statusText(row.status) }}</el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getOrders, getTables, getOrderStatistics } from '@/api/order'
import { getRevenueTrend, getDishRanking } from '@/api/data'

const timeRange = ref('today')
const currentTime = ref('')
const screenRef = ref<HTMLElement>()
const isFullscreen = ref(false)
let timeTimer: number | null = null

const toggleFullscreen = () => {
  const el = screenRef.value || document.documentElement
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
  turnoverRate: 3.2,
  totalTables: 9,
  avgPrice: 80.64,
  revenueChange: 12.5,
  ordersChange: 8.3,
  avgPriceChange: 3.8,
})

const recentOrders = ref<any[]>([])
const topDishes = ref<any[]>([])

const statusText = (s: number) => ({ 0: '待确认', 1: '已确认', 2: '制作中', 3: '已出餐', 4: '已完成', 5: '已取消' }[s] || '未知')
const statusType = (s: number) => ({ 0: 'info', 1: 'warning', 2: '', 3: 'success', 4: 'success', 5: 'danger' }[s] || 'info')
const orderTypeText = (t: number) => ({ 1: '堂食', 2: '外卖', 3: '自提' }[t] || '未知')
const orderTypeTag = (t: number) => ({ 1: '', 2: 'warning', 3: 'success' }[t] || 'info')

const revenueChartRef = ref<HTMLElement>()
const orderPieRef = ref<HTMLElement>()
const dishBarRef = ref<HTMLElement>()
let revenueChart: echarts.ECharts | null = null
let orderPie: echarts.ECharts | null = null
let dishBar: echarts.ECharts | null = null

const initRevenueChart = () => {
  if (!revenueChartRef.value) return
  revenueChart = echarts.init(revenueChartRef.value)
  const hours = Array.from({ length: 12 }, (_, i) => `${(i + 8).toString().padStart(2, '0')}:00`)
  revenueChart.setOption({
    tooltip: { trigger: 'axis', formatter: '{b}<br/>营收: ¥{c}' },
    grid: { left: 50, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: hours, axisLabel: { fontSize: 11 } },
    yAxis: { type: 'value', axisLabel: { formatter: '¥{value}', fontSize: 11 } },
    series: [{
      type: 'line', smooth: true, symbol: 'circle', symbolSize: 6,
      data: [820, 1580, 2450, 3200, 2800, 1950, 3100, 4200, 3800, 2600, 1800, 950],
      areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: 'rgba(67,160,71,0.3)' }, { offset: 1, color: 'rgba(67,160,71,0.05)' }]) },
      lineStyle: { color: '#43a047', width: 2 }, itemStyle: { color: '#43a047' },
    }],
  })
}

const initRevenueChartWithData = (data: any[]) => {
  if (!revenueChartRef.value) return
  revenueChart = echarts.init(revenueChartRef.value)
  const dates = data.map(d => d.date).reverse()
  const amounts = data.map(d => d.total_amount).reverse()
  revenueChart.setOption({
    tooltip: { trigger: 'axis', formatter: '{b}<br/>营收: ¥{c}' },
    grid: { left: 50, right: 20, top: 20, bottom: 30 },
    xAxis: { type: 'category', data: dates, axisLabel: { fontSize: 11 } },
    yAxis: { type: 'value', axisLabel: { formatter: '¥{value}', fontSize: 11 } },
    series: [{
      type: 'line', smooth: true, symbol: 'circle', symbolSize: 6,
      data: amounts,
      areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: 'rgba(67,160,71,0.3)' }, { offset: 1, color: 'rgba(67,160,71,0.05)' }]) },
      lineStyle: { color: '#43a047', width: 2 }, itemStyle: { color: '#43a047' },
    }],
  })
}

const initOrderPie = () => {
  if (!orderPieRef.value) return
  orderPie = echarts.init(orderPieRef.value)
  orderPie.setOption({
    tooltip: { trigger: 'item', formatter: '{b}: {c}单 ({d}%)' },
    legend: { bottom: 0, textStyle: { fontSize: 12 } },
    series: [{
      type: 'pie', radius: ['40%', '65%'], center: ['50%', '45%'],
      avoidLabelOverlap: true, itemStyle: { borderRadius: 6, borderColor: '#fff', borderWidth: 2 },
      label: { show: true, formatter: '{b}\n{d}%', fontSize: 12 },
      data: [
        { value: 68, name: '堂食', itemStyle: { color: '#43a047' } },
        { value: 45, name: '外卖', itemStyle: { color: '#f5a623' } },
        { value: 23, name: '自提', itemStyle: { color: '#81c784' } },
      ],
    }],
  })
}

const initDishBar = () => {
  if (!dishBarRef.value) return
  dishBar = echarts.init(dishBarRef.value)
  const names = topDishes.value.map(d => d.name).slice(0, 10)
  const values = topDishes.value.map(d => d.sales_count || 0).slice(0, 10)
  if (names.length === 0) { names.push('暂无数据'); values.push(0) }
  dishBar.setOption({
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    grid: { left: 80, right: 30, top: 10, bottom: 30 },
    xAxis: { type: 'value', axisLabel: { fontSize: 11 } },
    yAxis: { type: 'category', data: names.reverse(), axisLabel: { fontSize: 11, width: 70, overflow: 'truncate' } },
    series: [{
      type: 'bar', data: values.reverse(), barWidth: 18,
      itemStyle: { borderRadius: [0, 4, 4, 0], color: new echarts.graphic.LinearGradient(0, 0, 1, 0, [{ offset: 0, color: '#43a047' }, { offset: 1, color: '#81c784' }]) },
      label: { show: true, position: 'right', fontSize: 11, formatter: '{c}份' },
    }],
  })
}

const initDishBarWithData = (data: any[]) => {
  if (!dishBarRef.value) return
  dishBar = echarts.init(dishBarRef.value)
  const names = data.map(d => d.dish_name)
  const values = data.map(d => d.quantity)
  dishBar.setOption({
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    grid: { left: 80, right: 30, top: 10, bottom: 30 },
    xAxis: { type: 'value', axisLabel: { fontSize: 11 } },
    yAxis: { type: 'category', data: names.reverse(), axisLabel: { fontSize: 11, width: 70, overflow: 'truncate' } },
    series: [{
      type: 'bar', data: values.reverse(), barWidth: 18,
      itemStyle: { borderRadius: [0, 4, 4, 0], color: new echarts.graphic.LinearGradient(0, 0, 1, 0, [{ offset: 0, color: '#43a047' }, { offset: 1, color: '#81c784' }]) },
      label: { show: true, position: 'right', fontSize: 11, formatter: '{c}份' },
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
    if (trend && trend.length > 0) { await nextTick(); initRevenueChartWithData(trend) }
  } catch { await nextTick(); initRevenueChart() }

  try {
    const dishes: any = await getDishRanking({ period: timeRange.value, limit: 10 })
    if (dishes && dishes.length > 0) { topDishes.value = dishes; await nextTick(); initDishBarWithData(dishes) }
    else { await nextTick(); initDishBar() }
  } catch { await nextTick(); initDishBar() }

  await nextTick()
  initOrderPie()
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
* { margin: 0; padding: 0; box-sizing: border-box; }

.screen-dashboard {
  width: 100vw;
  min-height: 100vh;
  background: #f7f8fa;
  padding: 20px;
  overflow-y: auto;
}

.screen-dashboard:fullscreen {
  min-height: 100vh;
}

.screen-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.screen-header .header-left {
  display: flex;
  align-items: baseline;
  gap: 16px;
}

.page-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  color: #1f2329;
}

.current-time {
  font-size: 14px;
  color: #8f959e;
  font-variant-numeric: tabular-nums;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.tab-buttons {
  display: flex;
  background: #fff;
  border-radius: 8px;
  padding: 3px;
  border: 1px solid #e5e6e8;
}

.tab-btn {
  padding: 6px 16px;
  border: none;
  background: transparent;
  border-radius: 6px;
  font-size: 13px;
  color: #646a73;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
}

.tab-btn.active {
  background: #3370ff;
  color: #fff;
  font-weight: 500;
}

.tab-btn:hover:not(.active) {
  background: #f0f1f5;
}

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

.stat-cards .el-card {
  border-radius: 12px;
  border: 1.5px solid #e5e6e8;
}

.stat-cards .el-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px;
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: bold;
  flex-shrink: 0;
}

.stat-info { flex: 1; }
.stat-label { font-size: 13px; color: #8f959e; margin-bottom: 4px; }
.stat-value { font-size: 24px; font-weight: bold; color: #1f2329; }
.stat-compare { font-size: 12px; margin-top: 4px; }
.stat-compare.up { color: #67c23a; }
.stat-compare.down { color: #f56c6c; }

.chart-row { margin-top: 16px; }

.chart-row .el-card {
  border-radius: 12px;
  border: 1.5px solid #e5e6e8;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
</style>
