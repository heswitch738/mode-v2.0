<template>
  <div class="trace-page">
    <div class="page-header">
      <h2 class="page-title">订单溯源</h2>
    </div>

    <div class="table-card">
      <div class="search-row">
        <el-input v-model="orderNo" placeholder="请输入订单号" clearable style="width: 300px" @keyup.enter="search" />
        <button class="btn-primary" :loading="searching" @click="search">查询</button>
      </div>

    <template v-if="order">
      <el-descriptions :column="3" border style="margin-bottom: 24px">
        <el-descriptions-item label="订单号">{{ order.order_no }}</el-descriptions-item>
        <el-descriptions-item label="类型">{{ orderTypeText(order.order_type) }}</el-descriptions-item>
        <el-descriptions-item label="桌号">{{ order.table_no || '-' }}</el-descriptions-item>
        <el-descriptions-item label="金额">¥{{ order.total_amount?.toFixed(2) }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="statusType(order.status)" size="small">{{ statusText(order.status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="支付">
          <el-tag :type="order.pay_status === 1 ? 'success' : 'info'" size="small">
            {{ order.pay_status === 1 ? '已付' : '未付' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="下单时间">{{ formatTime(order.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ order.remark || '-' }}</el-descriptions-item>
      </el-descriptions>

      <h3 style="margin-bottom: 16px; font-size: 15px; color: #303133">操作记录</h3>

      <el-timeline v-if="logs.length > 0">
        <el-timeline-item
          v-for="log in logs"
          :key="log.id"
          :timestamp="formatTime(log.created_at)"
          :color="actionColor(log.action)"
          placement="top"
        >
          <el-card shadow="never" style="padding: 0">
            <div style="display: flex; align-items: center; gap: 12px">
              <el-tag :type="actionTagType(log.action)" size="small">{{ actionText(log.action) }}</el-tag>
              <span style="font-size: 13px; color: #606266">{{ log.remark || '-' }}</span>
            </div>
            <div style="margin-top: 8px; font-size: 12px; color: #909399">
              操作人: {{ log.operator || 'system' }}
            </div>
          </el-card>
        </el-timeline-item>
      </el-timeline>

      <el-empty v-else description="暂无操作记录" />
    </template>

    <el-empty v-else-if="searched" description="未找到该订单" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getOrders, getOrderLogs } from '@/api/order'

const orderNo = ref('')
const searching = ref(false)
const searched = ref(false)
const order = ref<any>(null)
const logs = ref<any[]>([])

const statusText = (s: number) => ({ 0: '待确认', 1: '已确认', 2: '制作中', 3: '已出餐', 4: '已完成', 5: '已取消' }[s] || '未知')
const statusType = (s: number) => ({ 0: 'info', 1: 'warning', 2: '', 3: 'success', 4: 'success', 5: 'danger' }[s] || 'info')
const orderTypeText = (t: number) => ({ 1: '堂食', 2: '外卖', 3: '自提' }[t] || '未知')

const actionText = (a: string) => ({
  created: '创建订单',
  paid: '订单支付',
  confirmed: '确认订单',
  cooking: '开始制作',
  ready: '已出餐',
  completed: '订单完成',
  cancelled: '订单取消',
}[a] || a)

const actionColor = (a: string) => ({
  created: '#409eff',
  paid: '#67c23a',
  confirmed: '#e6a23c',
  cooking: '#409eff',
  ready: '#67c23a',
  completed: '#67c23a',
  cancelled: '#f56c6c',
}[a] || '#909399')

const actionTagType = (a: string): '' | 'success' | 'warning' | 'danger' | 'info' => ({
  created: '',
  paid: 'success',
  confirmed: 'warning',
  cooking: '',
  ready: 'success',
  completed: 'success',
  cancelled: 'danger',
}[a] || 'info')

const formatTime = (t: string | null) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const search = async () => {
  if (!orderNo.value.trim()) {
    ElMessage.warning('请输入订单号')
    return
  }
  searching.value = true
  searched.value = false
  order.value = null
  logs.value = []

  try {
    const res: any = await getOrders({ page: 1, page_size: 1 })
    const list = res?.list || []
    const found = list.find((o: any) => o.order_no === orderNo.value.trim())
    if (found) {
      order.value = found
      const logRes: any = await getOrderLogs(found.id)
      logs.value = Array.isArray(logRes) ? logRes : []
    } else {
      // 尝试用所有状态搜索
      for (const status of [0, 1, 2, 3, 4, 5]) {
        const r: any = await getOrders({ status, page: 1, page_size: 100 })
        const match = (r?.list || []).find((o: any) => o.order_no === orderNo.value.trim())
        if (match) {
          order.value = match
          const logRes: any = await getOrderLogs(match.id)
          logs.value = Array.isArray(logRes) ? logRes : []
          break
        }
      }
    }
    searched.value = true
  } catch {
    ElMessage.error('查询失败')
  } finally {
    searching.value = false
  }
}
</script>

<style scoped>
.trace-page {
  min-height: 100%;
  background: #f7f8fa;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #1f2329;
}

.btn-primary {
  height: 32px;
  padding: 0 14px;
  background: #3370ff;
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-primary:hover {
  background: #2860e1;
}

.table-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  padding: 16px;
}

.search-row {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 24px;
}
</style>
