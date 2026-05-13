<template>
  <div class="revenue-page">
    <!-- 顶部栏 -->
    <div class="page-header">
      <div class="header-left">
        <h2 class="page-title">营收分析</h2>
      </div>
      <div class="header-right">
        <div class="date-tabs">
          <button
            v-for="item in dateOptions"
            :key="item.value"
            :class="['tab-btn', { active: dateRange === item.value }]"
            @click="dateRange = item.value; loadAll()"
          >{{ item.label }}</button>
        </div>
        <button class="btn-export" @click="exportReport">导出报表</button>
      </div>
    </div>

    <!-- 核心指标 -->
    <div class="metric-grid">
      <div class="metric-card" v-for="m in metricCards" :key="m.label">
        <div class="metric-top">
          <div class="metric-icon" :style="{ background: m.bg, color: m.color }">
            <span>{{ m.icon }}</span>
          </div>
        </div>
        <div class="metric-value">{{ m.value }}</div>
        <div class="metric-label">{{ m.label }}</div>
      </div>
    </div>

    <!-- 趋势图 -->
    <div class="chart-grid">
      <div class="chart-card chart-full">
        <div class="chart-card-header">
          <span class="chart-title">营收趋势</span>
        </div>
        <div ref="trendChartRef" class="chart-body-tall"></div>
      </div>
    </div>

    <!-- 支出分类 -->
    <div class="chart-grid">
      <div class="chart-card chart-side">
        <div class="chart-card-header">
          <span class="chart-title">支出分类</span>
        </div>
        <div ref="pieChartRef" class="chart-body"></div>
      </div>
      <div class="chart-card chart-main">
        <div class="chart-card-header">
          <span class="chart-title">支出明细</span>
        </div>
        <div class="expense-table">
          <div class="expense-row expense-row-header">
            <span class="col-category">类别</span>
            <span class="col-amount">金额</span>
            <span class="col-ratio">占比</span>
          </div>
          <div class="expense-row" v-for="item in expenseCategories" :key="item.category">
            <span class="col-category">
              <span class="category-dot" :style="{ background: getCategoryColor(item.category) }"></span>
              {{ item.category }}
            </span>
            <span class="col-amount">¥{{ item.amount.toFixed(2) }}</span>
            <span class="col-ratio">
              <div class="ratio-bar">
                <div class="ratio-fill" :style="{ width: item.ratio + '%', background: getCategoryColor(item.category) }"></div>
              </div>
              <span class="ratio-text">{{ item.ratio.toFixed(1) }}%</span>
            </span>
          </div>
          <div v-if="expenseCategories.length === 0" class="empty-tip">暂无支出数据</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getRevenueOverview, getRevenueTrend, getExpenseCategory } from '@/api/finance'

const now = new Date()
const today = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`

const dateRange = ref('month')

const dateOptions = [
  { label: '今日', value: 'today' },
  { label: '本周', value: 'week' },
  { label: '本月', value: 'month' },
  { label: '本年', value: 'year' },
]

const overview = reactive({
  income: 0,
  expense: 0,
  profit: 0,
  order_count: 0,
  avg_order: 0,
  top_expense: '',
})

const expenseCategories = ref<any[]>([])
const trendData = ref<any[]>([])

const getDateRange = () => {
  const d = new Date()
  let start = ''
  switch (dateRange.value) {
    case 'today':
      start = today
      break
    case 'week':
      d.setDate(d.getDate() - d.getDay())
      start = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
      break
    case 'month':
      start = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-01`
      break
    case 'year':
      start = `${d.getFullYear()}-01-01`
      break
  }
  return [start, today]
}

const metricCards = computed(() => [
  { label: '总收入', value: `¥${overview.income.toFixed(2)}`, icon: '¥', bg: '#eef9ee', color: '#34a853' },
  { label: '总支出', value: `¥${overview.expense.toFixed(2)}`, icon: '-', bg: '#fef2f2', color: '#e54b4b' },
  { label: '净利润', value: `¥${overview.profit.toFixed(2)}`, icon: '=', bg: '#eff3ff', color: '#3370ff' },
  { label: '订单数', value: String(overview.order_count), icon: '#', bg: '#fff7ed', color: '#e8850c' },
  { label: '客单价', value: `¥${overview.avg_order.toFixed(2)}`, icon: '¥', bg: '#f5f3ff', color: '#7c3aed' },
])

const categoryColors: Record<string, string> = {
  '食材采购': '#3370ff',
  '人工': '#e8850c',
  '房租': '#34a853',
  '水电': '#e54b4b',
  '设备': '#7c3aed',
  '营销': '#0ea5e9',
  '其他': '#8f959e',
}

const getCategoryColor = (category: string) => categoryColors[category] || '#8f959e'

const trendChartRef = ref<HTMLElement>()
const pieChartRef = ref<HTMLElement>()
let trendChart: echarts.ECharts | null = null
let pieChart: echarts.ECharts | null = null

const loadOverview = async () => {
  try {
    const range = getDateRange()
    const res: any = await getRevenueOverview({
      start_date: range[0],
      end_date: range[1],
    })
    Object.assign(overview, res)
  } catch {}
}

const loadTrend = async () => {
  try {
    const range = getDateRange()
    const res: any = await getRevenueTrend({
      start_date: range[0],
      end_date: range[1],
    })
    const data = res || []
    trendData.value = data
    if (trendChart) {
      trendChart.setOption({
        xAxis: { data: data.map((d: any) => d.date) },
        series: [
          { data: data.map((d: any) => d.income) },
          { data: data.map((d: any) => d.expense) },
          { data: data.map((d: any) => d.profit) },
        ],
      })
    }
  } catch {}
}

const loadCategory = async () => {
  try {
    const range = getDateRange()
    const res: any = await getExpenseCategory({
      start_date: range[0],
      end_date: range[1],
    })
    expenseCategories.value = res || []
    if (pieChart) {
      pieChart.setOption({
        series: [{
          data: (res || []).map((d: any) => ({ name: d.category, value: d.amount })),
        }],
      })
    }
  } catch {}
}

const loadAll = () => {
  loadOverview()
  loadTrend()
  loadCategory()
}

const exportReport = () => {
  const lines: string[] = []
  const bom = '﻿'
  const range = getDateRange()
  const rangeStr = `${range[0]} 至 ${range[1]}`

  lines.push('营收分析报表')
  lines.push(`统计周期,${rangeStr}`)
  lines.push('')
  lines.push('一、概览')
  lines.push(`总收入,¥${overview.income.toFixed(2)}`)
  lines.push(`总支出,¥${overview.expense.toFixed(2)}`)
  lines.push(`净利润,¥${overview.profit.toFixed(2)}`)
  lines.push(`订单数,${overview.order_count}`)
  lines.push(`客单价,¥${overview.avg_order.toFixed(2)}`)
  lines.push('')

  lines.push('二、营收趋势')
  lines.push('日期,收入,支出,利润')
  for (const d of trendData.value) {
    lines.push(`${d.date},${d.income},${d.expense},${d.profit}`)
  }
  lines.push('')

  lines.push('三、支出分类')
  lines.push('类别,金额,占比')
  for (const c of expenseCategories.value) {
    lines.push(`${c.category},${c.amount},${c.ratio.toFixed(1)}%`)
  }

  const blob = new Blob([bom + lines.join('\n')], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `营收报表_${rangeStr}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

const initCharts = () => {
  if (trendChartRef.value) {
    trendChart = echarts.init(trendChartRef.value)
    trendChart.setOption({
      tooltip: { trigger: 'axis' },
      legend: { data: ['收入', '支出', '利润'], top: 4 },
      grid: { left: 60, right: 20, top: 40, bottom: 30 },
      xAxis: { type: 'category', data: [], axisLine: { lineStyle: { color: '#e5e6e8' } }, axisLabel: { color: '#8f959e' } },
      yAxis: { type: 'value', axisLine: { show: false }, splitLine: { lineStyle: { color: '#f0f1f5' } }, axisLabel: { color: '#8f959e' } },
      series: [
        { name: '收入', type: 'line', smooth: true, data: [], itemStyle: { color: '#34a853' },
          areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(52,168,83,0.2)' },
            { offset: 1, color: 'rgba(52,168,83,0.01)' },
          ]) } },
        { name: '支出', type: 'line', smooth: true, data: [], itemStyle: { color: '#e54b4b' },
          areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(229,75,75,0.2)' },
            { offset: 1, color: 'rgba(229,75,75,0.01)' },
          ]) } },
        { name: '利润', type: 'line', smooth: true, data: [], itemStyle: { color: '#3370ff' },
          areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(51,112,255,0.2)' },
            { offset: 1, color: 'rgba(51,112,255,0.01)' },
          ]) } },
      ],
    })
  }

  if (pieChartRef.value) {
    pieChart = echarts.init(pieChartRef.value)
    pieChart.setOption({
      tooltip: { trigger: 'item', formatter: '{b}: ¥{c} ({d}%)' },
      legend: { bottom: 0, textStyle: { color: '#646a73' } },
      series: [{
        type: 'pie',
        radius: ['40%', '70%'],
        center: ['50%', '45%'],
        data: [],
        label: { formatter: '{b}\n¥{c}', color: '#1f2329' },
        emphasis: { itemStyle: { shadowBlur: 10, shadowOffsetX: 0, shadowColor: 'rgba(0,0,0,0.1)' } },
      }],
    })
  }
}

const handleResize = () => {
  trendChart?.resize()
  pieChart?.resize()
}

onMounted(async () => {
  await nextTick()
  initCharts()
  loadAll()
  window.addEventListener('resize', handleResize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  pieChart?.dispose()
})
</script>

<style scoped>
.revenue-page {
  min-height: 100%;
  background: #f7f8fa;
}

/* Header */
.page-header {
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

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #1f2329;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

/* Tabs */
.date-tabs {
  display: flex;
  background: #fff;
  border-radius: 8px;
  padding: 3px;
  border: 1px solid #e5e6e8;
}

.tab-btn {
  padding: 5px 14px;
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

/* Export Button */
.btn-export {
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

.btn-export:hover {
  background: #3370ff;
  color: #fff;
  border-color: #3370ff;
}

/* Metric Grid */
.metric-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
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
  grid-template-columns: 1fr;
  gap: 16px;
  margin-bottom: 16px;
}

.chart-grid:nth-child(4) {
  grid-template-columns: 10fr 14fr;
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
  padding: 16px 20px 12px;
}

.chart-title {
  font-size: 15px;
  font-weight: 600;
  color: #1f2329;
}

.chart-body {
  height: 320px;
  padding: 0 12px 12px;
}

.chart-body-tall {
  height: 360px;
  padding: 0 12px 12px;
}

/* Expense Table */
.expense-table {
  padding: 0 16px 16px;
}

.expense-row {
  display: flex;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #f0f1f5;
}

.expense-row:last-child {
  border-bottom: none;
}

.expense-row-header {
  font-size: 13px;
  color: #8f959e;
  font-weight: 500;
  border-bottom: 1px solid #e5e6e8;
}

.col-category {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #1f2329;
}

.category-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.col-amount {
  width: 120px;
  text-align: right;
  font-size: 14px;
  font-weight: 500;
  color: #1f2329;
  font-variant-numeric: tabular-nums;
}

.col-ratio {
  width: 200px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding-left: 16px;
}

.ratio-bar {
  flex: 1;
  height: 6px;
  background: #f0f1f5;
  border-radius: 3px;
  overflow: hidden;
}

.ratio-fill {
  height: 100%;
  border-radius: 3px;
  transition: width 0.3s;
}

.ratio-text {
  width: 45px;
  text-align: right;
  font-size: 13px;
  color: #8f959e;
  font-variant-numeric: tabular-nums;
}

.empty-tip {
  text-align: center;
  color: #8f959e;
  padding: 40px 0;
  font-size: 14px;
}
</style>
