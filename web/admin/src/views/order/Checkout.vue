<template>
  <div class="checkout-page">
    <el-row :gutter="16">
      <!-- 左侧：待结账订单 -->
      <el-col :span="14">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>待结账订单</span>
              <el-button type="primary" link @click="loadOrders">刷新</el-button>
            </div>
          </template>
          <el-table :data="orders" stripe v-loading="loading" highlight-current-row @current-change="selectOrder">
            <el-table-column prop="order_no" label="订单号" min-width="160" />
            <el-table-column label="类型" width="70">
              <template #default="{ row }">
                <el-tag size="small">{{ { 1: '堂食', 2: '外卖', 3: '自提' }[row.order_type] || '未知' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="table_no" label="桌号" width="60" />
            <el-table-column prop="total_amount" label="金额" width="100">
              <template #default="{ row }">¥{{ row.total_amount?.toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="支付状态" width="80">
              <template #default="{ row }">
                <el-tag :type="row.pay_status === 1 ? 'success' : 'warning'" size="small">
                  {{ row.pay_status === 1 ? '已付' : '未付' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="下单时间" width="160">
              <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
            </el-table-column>
          </el-table>
          <el-pagination
            v-if="total > pageSize"
            style="margin-top: 16px; justify-content: flex-end"
            :current-page="page"
            :page-size="pageSize"
            :total="total"
            layout="total, prev, pager, next"
            @current-change="p => { page = p; loadOrders() }"
          />
        </el-card>
      </el-col>

      <!-- 右侧：结账详情 -->
      <el-col :span="10">
        <el-card>
          <template #header><span>结账详情</span></template>
          <div v-if="!currentOrder" class="empty-tip">请选择左侧订单</div>
          <div v-else>
            <el-descriptions :column="1" border size="small">
              <el-descriptions-item label="订单号">{{ currentOrder.order_no }}</el-descriptions-item>
              <el-descriptions-item label="桌号">{{ currentOrder.table_no || '-' }}</el-descriptions-item>
              <el-descriptions-item label="下单时间">{{ formatTime(currentOrder.created_at) }}</el-descriptions-item>
              <el-descriptions-item label="订单金额">
                <span style="font-size: 18px; font-weight: bold; color: #e91e63">
                  ¥{{ currentOrder.total_amount?.toFixed(2) }}
                </span>
              </el-descriptions-item>
            </el-descriptions>

            <el-divider>订单明细</el-divider>
            <el-table :data="currentOrder.items || []" size="small" stripe>
              <el-table-column prop="dish_name" label="菜品" />
              <el-table-column prop="quantity" label="数量" width="60" />
              <el-table-column prop="unit_price" label="单价" width="80">
                <template #default="{ row }">¥{{ row.unit_price?.toFixed(2) }}</template>
              </el-table-column>
              <el-table-column prop="subtotal" label="小计" width="80">
                <template #default="{ row }">¥{{ row.subtotal?.toFixed(2) }}</template>
              </el-table-column>
            </el-table>

            <el-divider>支付方式</el-divider>
            <el-radio-group v-model="payChannel" style="width: 100%">
              <el-radio-button label="cash">现金</el-radio-button>
              <el-radio-button label="wechat">微信</el-radio-button>
              <el-radio-button label="alipay">支付宝</el-radio-button>
              <el-radio-button label="unionpay">银联</el-radio-button>
            </el-radio-group>
            <el-radio-group v-model="payChannel" style="width: 100%; margin-top: 8px">
              <el-radio-button label="meituan_pay">美团支付</el-radio-button>
              <el-radio-button label="douyin_pay">抖音支付</el-radio-button>
              <el-radio-button label="jd_pay">京东支付</el-radio-button>
              <el-radio-button label="apple_pay">Apple Pay</el-radio-button>
            </el-radio-group>

            <el-button
              type="success"
              size="large"
              style="width: 100%; margin-top: 16px"
              :disabled="!currentOrder || currentOrder.pay_status === 1"
              @click="handlePay"
            >
              {{ currentOrder.pay_status === 1 ? '已结账' : '确认结账' }}
            </el-button>

            <el-button
              v-if="currentOrder.pay_status === 1"
              style="width: 100%; margin-top: 8px"
              @click="handlePrint"
            >
              补打小票
            </el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getOrders, getOrder, payOrder } from '@/api/order'
import { printReceiptPreview } from '@/utils/print'
import type { ReceiptData } from '@/utils/print'

const orders = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const currentOrder = ref<any>(null)
const payChannel = ref('cash')

const formatTime = (t: string | null) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const loadOrders = async () => {
  loading.value = true
  try {
    const res: any = await getOrders({ page: page.value, page_size: pageSize })
    orders.value = res?.list || []
    total.value = res?.total || 0
  } catch {} finally {
    loading.value = false
  }
}

const selectOrder = async (row: any) => {
  if (!row) return
  try {
    const detail: any = await getOrder(row.id)
    currentOrder.value = detail
  } catch {
    currentOrder.value = row
  }
}

const buildReceipt = (order: any): ReceiptData => ({
  shopName: 'Mode 餐厅',
  orderNo: order.order_no || '',
  tableNo: order.table_no,
  orderType: { 1: '堂食', 2: '外卖', 3: '自提' }[order.order_type] || '未知',
  createdAt: (order.created_at || '').replace('T', ' ').replace(/\.\d+/, ''),
  items: (order.items || []).map((item: any) => ({
    name: item.dish_name,
    spec: item.spec_name,
    quantity: item.quantity,
    unitPrice: item.unit_price,
    subtotal: item.subtotal,
  })),
  totalAmount: order.total_amount || 0,
  payChannel: order.pay_channel || payChannel.value,
  remark: order.remark,
})

const payChannelName = (ch: string) => ({ cash: '现金', wechat: '微信', alipay: '支付宝', unionpay: '银联', meituan_pay: '美团支付', douyin_pay: '抖音支付', jd_pay: '京东支付', apple_pay: 'Apple Pay' }[ch] || ch)

const handlePay = async () => {
  if (!currentOrder.value) return
  await ElMessageBox.confirm(`确认收到 ¥${currentOrder.value.total_amount?.toFixed(2)} 的${payChannelName(payChannel.value)}付款？`, '确认结账')
  try {
    await payOrder(currentOrder.value.id, payChannel.value)
    ElMessage.success('结账成功')
    currentOrder.value.pay_status = 1
    currentOrder.value.pay_channel = payChannel.value
    loadOrders()
    // 结账成功后自动弹出打印预览
    await printReceiptPreview(buildReceipt(currentOrder.value))
  } catch {}
}

const handlePrint = async () => {
  if (!currentOrder.value) return
  try {
    const detail: any = await getOrder(currentOrder.value.id)
    await printReceiptPreview(buildReceipt(detail))
  } catch {
    await printReceiptPreview(buildReceipt(currentOrder.value))
  }
}

onMounted(() => {
  loadOrders()
})
</script>

<style scoped>
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.empty-tip {
  text-align: center;
  color: #909399;
  padding: 40px 0;
}
</style>
