<template>
  <div class="purchase-orders-page">
    <div class="page-header">
      <h2 class="page-title">采购管理</h2>
      <button class="btn-primary" @click="openCreateDialog">新建采购单</button>
    </div>

    <div class="filter-tabs">
      <div class="tab-group">
        <span class="tab-label">状态</span>
        <div class="tab-buttons">
          <button
            v-for="item in statusOptions"
            :key="item.value"
            :class="['tab-btn', { active: filterStatus === item.value }]"
            @click="filterStatus = item.value; loadOrders()"
          >{{ item.label }}</button>
        </div>
      </div>
    </div>

    <div class="table-card">

      <el-table :data="orders" stripe v-loading="loading">
        <el-table-column prop="order_no" label="采购单号" min-width="160" />
        <el-table-column prop="supplier" label="供应商" width="120" />
        <el-table-column prop="total_amount" label="金额" width="100">
          <template #default="{ row }">¥{{ row.total_amount?.toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusTag(row.status)" size="small">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="operator" label="操作人" width="80" />
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="viewDetail(row)">详情</el-button>
            <el-button v-if="row.status === 0" type="success" link size="small" @click="handleAudit(row, true)">审核</el-button>
            <el-button v-if="row.status === 0" type="danger" link size="small" @click="handleAudit(row, false)">驳回</el-button>
            <el-button type="info" link size="small" @click="handlePrint(row)">打印</el-button>
          </template>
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
    </div>

    <!-- 新建采购单弹窗 -->
    <el-dialog v-model="createVisible" title="新建采购单" width="800px" destroy-on-close>
      <el-form :model="createForm" label-width="80px">
        <el-form-item label="供应商">
          <el-input v-model="createForm.supplier" placeholder="供应商名称" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="createForm.remark" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="采购明细">
          <div style="width: 100%">
            <div v-for="(item, idx) in createForm.items" :key="idx" style="display: flex; gap: 12px; margin-bottom: 8px; align-items: center">
              <el-select v-model="item.ingredient_id" placeholder="选择原料" style="flex: 3">
                <el-option v-for="ing in ingredients" :key="ing.id" :label="`${ing.name} (${ing.unit})`" :value="ing.id" />
              </el-select>
              <div style="flex: 2; display: flex; align-items: center; gap: 4px">
                <el-input-number v-model="item.quantity" :min="0.01" :precision="2" controls-position="right" style="width: 100%" />
                <span class="unit-label">{{ getIngUnit(item.ingredient_id) || '单位' }}</span>
              </div>
              <div style="flex: 2; display: flex; align-items: center; gap: 4px">
                <el-input-number v-model="item.unit_price" :min="0.01" :precision="2" controls-position="right" style="width: 100%" />
                <span class="unit-label">¥/{{ getIngUnit(item.ingredient_id) || '单位' }}</span>
              </div>
              <el-button type="danger" link @click="createForm.items.splice(idx, 1)" style="flex-shrink: 0">删除</el-button>
            </div>
            <el-button type="primary" link @click="createForm.items.push({ ingredient_id: 0, quantity: 1, unit_price: 0 })">
              + 添加原料
            </el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreate">创建</el-button>
      </template>
    </el-dialog>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailVisible" title="采购单详情" width="600px">
      <el-descriptions :column="2" border size="small" v-if="detailData">
        <el-descriptions-item label="采购单号">{{ detailData.order_no }}</el-descriptions-item>
        <el-descriptions-item label="供应商">{{ detailData.supplier || '-' }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ statusText(detailData.status) }}</el-descriptions-item>
        <el-descriptions-item label="总金额">¥{{ detailData.total_amount?.toFixed(2) }}</el-descriptions-item>
        <el-descriptions-item label="备注" :span="2">{{ detailData.remark || '-' }}</el-descriptions-item>
      </el-descriptions>
      <el-table :data="detailData?.items || []" size="small" stripe style="margin-top: 16px">
        <el-table-column label="原料" min-width="120">
          <template #default="{ row }">{{ row.ingredient?.name || `原料#${row.ingredient_id}` }}</template>
        </el-table-column>
        <el-table-column label="数量" width="100">
          <template #default="{ row }">{{ row.quantity }} {{ row.ingredient?.unit || '' }}</template>
        </el-table-column>
        <el-table-column label="单价" width="80">
          <template #default="{ row }">¥{{ row.unit_price?.toFixed(2) }}/{{ row.ingredient?.unit || '' }}</template>
        </el-table-column>
        <el-table-column prop="subtotal" label="小计" width="100">
          <template #default="{ row }">¥{{ row.subtotal?.toFixed(2) }}</template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="detailVisible = false">关闭</el-button>
        <el-button type="primary" @click="handlePrint(detailData)">打印清单</el-button>
      </template>
    </el-dialog>

  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getPurchaseOrders, getPurchaseOrder, createPurchaseOrder, auditPurchaseOrder } from '@/api/inventory'
import { getIngredients } from '@/api/inventory'

const orders = ref<any[]>([])
const ingredients = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const filterStatus = ref('')

const statusOptions = [
  { label: '全部', value: '' },
  { label: '待审核', value: '0' },
  { label: '已审核', value: '1' },
  { label: '已入库', value: '2' },
  { label: '已取消', value: '3' },
]

const createVisible = ref(false)
const detailVisible = ref(false)
const detailData = ref<any>(null)

const createForm = reactive({
  supplier: '',
  remark: '',
  items: [{ ingredient_id: 0, quantity: 1, unit_price: 0 }] as { ingredient_id: number; quantity: number; unit_price: number }[],
})

const formatTime = (t: string | null) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const statusText = (s: number) => ({ 0: '待审核', 1: '已审核', 2: '已入库', 3: '已取消' }[s] || '未知')
const statusTag = (s: number) => ({ 0: 'warning', 1: 'primary', 2: 'success', 3: 'info' }[s] || '')
const getIngUnit = (id: number) => ingredients.value.find((i: any) => i.id === id)?.unit || ''

const loadOrders = async () => {
  loading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize }
    if (filterStatus.value !== '') params.status = Number(filterStatus.value)
    const res: any = await getPurchaseOrders(params)
    orders.value = res?.list || []
    total.value = res?.total || 0
  } catch {} finally {
    loading.value = false
  }
}

const loadIngredients = async () => {
  try {
    ingredients.value = (await getIngredients()) || []
  } catch {}
}

const openCreateDialog = () => {
  createForm.supplier = ''
  createForm.remark = ''
  createForm.items = [{ ingredient_id: 0, quantity: 1, unit_price: 0 }]
  createVisible.value = true
}

const handleCreate = async () => {
  const validItems = createForm.items.filter(i => i.ingredient_id > 0 && i.quantity > 0)
  if (validItems.length === 0) {
    ElMessage.warning('请添加至少一项采购原料')
    return
  }
  try {
    await createPurchaseOrder({ supplier: createForm.supplier, remark: createForm.remark, items: validItems })
    ElMessage.success('采购单已创建')
    createVisible.value = false
    loadOrders()
  } catch {}
}

const viewDetail = async (row: any) => {
  try {
    detailData.value = await getPurchaseOrder(row.id)
    detailVisible.value = true
  } catch {}
}

const handleAudit = async (row: any, approved: boolean) => {
  const action = approved ? '审核通过' : '驳回'
  await ElMessageBox.confirm(`确认${action}采购单 ${row.order_no}？`, '确认')
  try {
    await auditPurchaseOrder(row.id, approved)
    ElMessage.success(`已${action}`)
    loadOrders()
  } catch {}
}

const handlePrint = async (row: any) => {
  let data = row
  if (!data.items) {
    try {
      data = await getPurchaseOrder(row.id)
    } catch { return }
  }
  const itemsHtml = (data.items || []).map((item: any, idx: number) =>
    `<tr><td>${idx + 1}</td><td>${item.ingredient?.name || `原料#${item.ingredient_id}`}</td><td>${item.quantity} ${item.ingredient?.unit || ''}</td><td>¥${item.unit_price?.toFixed(2) || '0.00'}/${item.ingredient?.unit || ''}</td><td>¥${item.subtotal?.toFixed(2) || '0.00'}</td></tr>`
  ).join('')
  const html = `<!DOCTYPE html><html><head><meta charset="utf-8"><title>采购单 - ${data.order_no}</title>
<style>
  body { font-family: 'PingFang SC', '苹方', 'Microsoft YaHei', sans-serif; padding: 40px; color: #333; }
  h2 { text-align: center; margin-bottom: 4px; }
  .sub { text-align: center; color: #666; font-size: 13px; margin-bottom: 20px; }
  .info { margin-bottom: 16px; font-size: 14px; }
  .info span { margin-right: 24px; }
  table { width: 100%; border-collapse: collapse; margin-top: 12px; }
  th, td { border: 1px solid #ccc; padding: 6px 10px; text-align: left; font-size: 13px; }
  th { background: #f5f5f5; }
  .footer { margin-top: 24px; font-size: 13px; color: #666; }
  @media print { body { padding: 20px; } }
</style></head><body>
<h2>采购清单</h2>
<div class="sub">${data.order_no}</div>
<div class="info">
  <span>供应商: ${data.supplier || '-'}</span>
  <span>状态: ${statusText(data.status)}</span>
  <span>总金额: ¥${data.total_amount?.toFixed(2) || '0.00'}</span>
</div>
<div class="info"><span>备注: ${data.remark || '-'}</span></div>
<table><thead><tr><th>#</th><th>原料名称</th><th>数量</th><th>单价</th><th>小计</th></tr></thead><tbody>${itemsHtml}</tbody></table>
<div class="footer">打印时间: ${new Date().toLocaleString('zh-CN')}</div>
<script>window.print();<\/script></body></html>`
  const win = window.open('', '_blank')
  if (win) {
    win.document.write(html)
    win.document.close()
  }
}

onMounted(() => {
  loadIngredients()
  loadOrders()
})
</script>

<style scoped>
.purchase-orders-page {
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

.unit-label {
  color: #909399;
  font-size: 12px;
  white-space: nowrap;
  min-width: 28px;
}
</style>
