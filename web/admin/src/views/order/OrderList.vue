<template>
  <div class="order-page">
    <div class="page-header">
      <h2 class="page-title">订单列表</h2>
      <button class="btn-print" @click="handlePrintList">打印列表</button>
    </div>

    <div class="filter-tabs">
      <div class="tab-group">
        <span class="tab-label">状态</span>
        <div class="tab-buttons">
          <button
            v-for="item in statusOptions"
            :key="item.value"
            :class="['tab-btn', { active: query.status === item.value }]"
            @click="query.status = item.value; load()"
          >{{ item.label }}</button>
        </div>
      </div>
      <div class="tab-group">
        <span class="tab-label">类型</span>
        <div class="tab-buttons">
          <button
            v-for="item in typeOptions"
            :key="item.value"
            :class="['tab-btn', { active: query.order_type === item.value }]"
            @click="query.order_type = item.value; load()"
          >{{ item.label }}</button>
        </div>
      </div>
      <div class="tab-group">
        <span class="tab-label">平台</span>
        <div class="tab-buttons">
          <button
            v-for="item in platformOptions"
            :key="item.value"
            :class="['tab-btn', { active: query.platform === item.value }]"
            @click="query.platform = item.value; load()"
          >{{ item.label }}</button>
        </div>
      </div>
    </div>

    <div class="table-card">
      <el-table :data="orders" v-loading="loading" stripe>
        <el-table-column prop="order_no" label="订单号" width="200" />
        <el-table-column prop="order_type" label="类型" width="80">
          <template #default="{ row }">
            <el-tag size="small" :type="orderTypeTag(row.order_type)">{{ orderTypeText(row.order_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="platform" label="平台" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="platformTag(row.platform)">{{ platformText(row.platform) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="table_no" label="桌号" width="80" />
        <el-table-column prop="total_amount" label="金额" width="100">
          <template #default="{ row }">¥{{ row.total_amount?.toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="pay_status" label="支付" width="80">
          <template #default="{ row }">
            <el-tag :type="row.pay_status === 1 ? 'success' : 'info'" size="small">
              {{ row.pay_status === 1 ? '已付' : '未付' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="下单时间" width="180" />
        <el-table-column label="操作" width="250">
          <template #default="{ row }">
            <el-button size="small" @click="showDetail(row)">详情</el-button>
            <el-button size="small" @click="handlePrintRow(row)">打印</el-button>
            <el-button v-if="row.status === 0" size="small" type="success" @click="updateStatus(row.id, 1)">确认</el-button>
            <el-button v-if="row.status === 1" size="small" type="primary" @click="updateStatus(row.id, 2)">开始制作</el-button>
            <el-button v-if="row.status === 2" size="small" type="warning" @click="updateStatus(row.id, 3)">出餐</el-button>
            <el-button v-if="row.status === 3" size="small" type="success" @click="updateStatus(row.id, 4)">完成</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-if="total > query.page_size"
        v-model:current-page="query.page"
        v-model:page-size="query.page_size"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="load"
        class="pagination"
      />
    </div>

    <!-- 订单详情 -->
    <el-dialog v-model="detailVisible" title="订单详情" width="640px" destroy-on-close>
      <div class="detail-info">
        <div class="detail-row">
          <span class="detail-label">订单号</span>
          <span class="detail-value">{{ detail.order_no }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">类型</span>
          <span class="detail-value">{{ orderTypeText(detail.order_type) }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">平台</span>
          <span class="detail-value">{{ platformText(detail.platform) }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">桌号</span>
          <span class="detail-value">{{ detail.table_no || '-' }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">金额</span>
          <span class="detail-value highlight">¥{{ detail.total_amount?.toFixed(2) }}</span>
        </div>
        <div class="detail-row">
          <span class="detail-label">状态</span>
          <span class="detail-value">
            <el-tag :type="statusType(detail.status)" size="small">{{ statusText(detail.status) }}</el-tag>
          </span>
        </div>
        <div class="detail-row">
          <span class="detail-label">支付</span>
          <span class="detail-value">
            <el-tag :type="detail.pay_status === 1 ? 'success' : 'info'" size="small">
              {{ detail.pay_status === 1 ? '已付' : '未付' }}
            </el-tag>
          </span>
        </div>
        <div class="detail-row">
          <span class="detail-label">支付渠道</span>
          <span class="detail-value">{{ payChannelText(detail.pay_channel) }}</span>
        </div>
        <div class="detail-row" v-if="detail.remark">
          <span class="detail-label">备注</span>
          <span class="detail-value">{{ detail.remark }}</span>
        </div>
      </div>
      <div class="detail-items">
        <div class="items-title">菜品明细</div>
        <el-table :data="detail.items || []" stripe size="small">
          <el-table-column prop="dish_name" label="菜品" />
          <el-table-column prop="spec_name" label="规格" width="80" />
          <el-table-column prop="quantity" label="数量" width="60" />
          <el-table-column prop="unit_price" label="单价" width="80">
            <template #default="{ row }">¥{{ row.unit_price?.toFixed(2) }}</template>
          </el-table-column>
          <el-table-column prop="subtotal" label="小计" width="80">
            <template #default="{ row }">¥{{ row.subtotal?.toFixed(2) }}</template>
          </el-table-column>
        </el-table>
      </div>
      <template #footer>
        <el-button @click="detailVisible = false">关闭</el-button>
        <el-button type="primary" @click="handlePrintDetail">打印小票</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getOrders, getOrder, updateOrderStatus } from '@/api/order'
import { printReceipt, printReceiptPreview, printTable } from '@/utils/print'
import type { ReceiptData } from '@/utils/print'

const loading = ref(false)
const orders = ref<any[]>([])
const total = ref(0)
const detailVisible = ref(false)
const detail = ref<any>({})

const query = reactive({
  status: '',
  order_type: '',
  platform: '',
  page: 1,
  page_size: 10,
})

const statusOptions = [
  { label: '全部', value: '' },
  { label: '待确认', value: '0' },
  { label: '已确认', value: '1' },
  { label: '制作中', value: '2' },
  { label: '已出餐', value: '3' },
  { label: '已完成', value: '4' },
  { label: '已取消', value: '5' },
]

const typeOptions = [
  { label: '全部', value: '' },
  { label: '堂食', value: '1' },
  { label: '外卖', value: '2' },
  { label: '自提', value: '3' },
]

const platformOptions = [
  { label: '全部', value: '' },
  { label: '自有', value: '0' },
  { label: '美团', value: '1' },
  { label: '饿了么', value: '2' },
  { label: '抖音', value: '3' },
  { label: '京东', value: '4' },
  { label: '快手', value: '5' },
  { label: '口碑', value: '6' },
]

const statusText = (s: number) => ({ 0: '待确认', 1: '已确认', 2: '制作中', 3: '已出餐', 4: '已完成', 5: '已取消' }[s] || '未知')
const statusType = (s: number) => ({ 0: 'info', 1: 'warning', 2: '', 3: 'success', 4: 'success', 5: 'danger' }[s] || 'info')
const orderTypeText = (t: number) => ({ 1: '堂食', 2: '外卖', 3: '自提' }[t] || '未知')
const orderTypeTag = (t: number) => ({ 1: '', 2: 'warning', 3: 'success' }[t] || 'info')
const platformText = (p: number) => ({ 0: '自有', 1: '美团', 2: '饿了么', 3: '抖音', 4: '京东', 5: '快手', 6: '口碑' }[p] || '未知')
const platformTag = (p: number) => ({ 0: 'info', 1: 'danger', 2: 'primary', 3: '', 4: 'warning', 5: 'success', 6: '' }[p] || 'info')
const payChannelText = (ch: string) => ({ cash: '现金', wechat: '微信支付', alipay: '支付宝', unionpay: '银联', meituan_pay: '美团支付', douyin_pay: '抖音支付', jd_pay: '京东支付', apple_pay: 'Apple Pay' }[ch] || ch || '-')

const load = async () => {
  loading.value = true
  try {
    const params: any = { page: query.page, page_size: query.page_size }
    if (query.status !== '') params.status = Number(query.status)
    if (query.order_type !== '') params.order_type = Number(query.order_type)
    if (query.platform !== '') params.platform = Number(query.platform)
    const res: any = await getOrders(params)
    orders.value = res?.list || []
    total.value = res?.total || 0
  } finally {
    loading.value = false
  }
}

const showDetail = async (row: any) => {
  try {
    detail.value = await getOrder(row.id)
  } catch {
    detail.value = row
  }
  detailVisible.value = true
}

const updateStatus = async (id: number, status: number) => {
  try {
    await updateOrderStatus(id, status)
    ElMessage.success('状态已更新')
    load()
  } catch {}
}

const buildReceipt = (order: any): ReceiptData => ({
  shopName: 'Mode 餐厅',
  orderNo: order.order_no || '',
  tableNo: order.table_no,
  orderType: { 1: '堂食', 2: '外卖', 3: '自提' }[order.order_type] || '未知',
  platform: platformText(order.platform),
  createdAt: (order.created_at || '').replace('T', ' ').replace(/\.\d+/, ''),
  items: (order.items || []).map((item: any) => ({
    name: item.dish_name,
    spec: item.spec_name,
    quantity: item.quantity,
    unitPrice: item.unit_price,
    subtotal: item.subtotal,
  })),
  totalAmount: order.total_amount || 0,
  payChannel: order.pay_channel,
  remark: order.remark,
})

const handlePrintRow = async (row: any) => {
  try {
    const order = await getOrder(row.id)
    await printReceiptPreview(buildReceipt(order))
  } catch {
    await printReceiptPreview(buildReceipt(row))
  }
}

const handlePrintDetail = async () => {
  await printReceiptPreview(buildReceipt(detail.value))
}

const handlePrintList = () => {
  const statusMap: Record<number, string> = { 0: '待确认', 1: '已确认', 2: '制作中', 3: '已出餐', 4: '已完成', 5: '已取消' }
  const typeMap: Record<number, string> = { 1: '堂食', 2: '外卖', 3: '自提' }
  printTable({
    title: '订单列表',
    columns: [
      { label: '订单号', width: '200px' },
      { label: '类型', width: '80px' },
      { label: '桌号', width: '80px' },
      { label: '金额', width: '100px' },
      { label: '状态', width: '80px' },
      { label: '支付', width: '80px' },
      { label: '下单时间', width: '180px' },
    ],
    rows: orders.value.map((o: any) => ({
      '订单号': o.order_no,
      '类型': typeMap[o.order_type] || '未知',
      '桌号': o.table_no || '-',
      '金额': `¥${o.total_amount?.toFixed(2)}`,
      '状态': statusMap[o.status] || '未知',
      '支付': o.pay_status === 1 ? '已付' : '未付',
      '下单时间': (o.created_at || '').replace('T', ' ').replace(/\.\d+/, ''),
    })),
  })
}

onMounted(load)
</script>

<style scoped>
.order-page {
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

.btn-print {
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

.btn-print:hover {
  background: #3370ff;
  color: #fff;
  border-color: #3370ff;
}

.filter-tabs {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
}

.tab-group {
  display: flex;
  align-items: center;
  gap: 12px;
}

.tab-label {
  font-size: 13px;
  color: #8f959e;
  width: 36px;
  flex-shrink: 0;
}

.tab-buttons {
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

.table-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  padding: 16px;
}

.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}

.detail-info {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 20px;
}

.detail-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.detail-label {
  font-size: 13px;
  color: #8f959e;
  width: 60px;
  flex-shrink: 0;
}

.detail-value {
  font-size: 14px;
  color: #1f2329;
}

.detail-value.highlight {
  color: #3370ff;
  font-weight: 600;
}

.detail-items {
  border-top: 1px solid #e5e6e8;
  padding-top: 16px;
}

.items-title {
  font-size: 14px;
  font-weight: 600;
  color: #1f2329;
  margin-bottom: 12px;
}
</style>
