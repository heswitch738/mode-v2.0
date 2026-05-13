<template>
  <div class="stocks-page">
    <div class="page-header">
      <h2 class="page-title">库存查询</h2>
      <div class="header-actions">
        <button class="btn-outline" @click="handlePrintReport">打印报表</button>
        <button class="btn-outline" @click="showNewIngredient">新建原料</button>
        <button class="btn-success" @click="showPoReceive">采购入库</button>
        <button class="btn-primary" @click="showStockIn">手动入库</button>
      </div>
    </div>

    <div class="table-card">

    <el-table :data="stocks" v-loading="loading" stripe>
      <el-table-column prop="ingredient.name" label="原料" width="120" />
      <el-table-column prop="ingredient.unit" label="单位" width="60" />
      <el-table-column prop="ingredient.category" label="分类" width="80" />
      <el-table-column prop="quantity" label="当前库存" width="100">
        <template #default="{ row }">
          <span :class="{ 'warning-text': row.quantity <= row.warning_line && row.warning_line > 0 }">
            {{ row.quantity }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="warning_line" label="预警线" width="80" />
      <el-table-column prop="cost_price" label="进价" width="80">
        <template #default="{ row }">¥{{ row.cost_price?.toFixed(2) }}</template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag v-if="row.quantity <= row.warning_line && row.warning_line > 0" type="danger" size="small">低库存</el-tag>
          <el-tag v-else type="success" size="small">正常</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="260">
        <template #default="{ row }">
          <el-button size="small" type="warning" @click="showAdjustDialog(row)">盘点</el-button>
          <el-button size="small" type="info" @click="showWarningLineDialog(row)">预警线</el-button>
          <el-popconfirm title="确定删除该库存记录？" @confirm="handleDeleteStock(row)">
            <template #reference>
              <el-button size="small" type="danger">删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <!-- 入库弹窗 -->
    <el-dialog v-model="stockInVisible" title="手动入库" width="400">
      <el-form :model="stockInForm" label-width="60px">
        <el-form-item label="原料">
          <el-select v-model="stockInForm.ingredient_id" placeholder="选择原料" filterable>
            <el-option v-for="ing in ingredients" :key="ing.id" :label="ing.name" :value="ing.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="数量">
          <el-input-number v-model="stockInForm.quantity" :min="0.01" :precision="2" />
        </el-form-item>
        <el-form-item label="单价">
          <el-input-number v-model="stockInForm.cost_price" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="日期">
          <el-date-picker v-model="stockInForm.date" type="date" value-format="YYYY-MM-DD" placeholder="入库日期" style="width: 100%" />
        </el-form-item>
        <el-form-item label="原因">
          <el-input v-model="stockInForm.reason" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="stockInVisible = false">取消</el-button>
        <el-button type="primary" @click="handleStockIn">确定</el-button>
      </template>
    </el-dialog>

    <!-- 盘点弹窗 -->
    <el-dialog v-model="adjustVisible" title="盘点调整" width="400">
      <el-form :model="adjustForm" label-width="80px">
        <el-form-item label="原料">
          <span>{{ adjustForm.ingredient_name }}</span>
        </el-form-item>
        <el-form-item label="当前库存">
          <span>{{ adjustForm.current_qty }}</span>
        </el-form-item>
        <el-form-item label="实际库存">
          <el-input-number v-model="adjustForm.new_quantity" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="原因">
          <el-input v-model="adjustForm.reason" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="adjustVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAdjust">确定</el-button>
      </template>
    </el-dialog>

    <!-- 预警线弹窗 -->
    <el-dialog v-model="warningLineVisible" title="设置预警线" width="360">
      <el-form :model="warningLineForm" label-width="60px">
        <el-form-item label="原料">
          <span>{{ warningLineForm.ingredient_name }}</span>
        </el-form-item>
        <el-form-item label="预警线">
          <el-input-number v-model="warningLineForm.warning_line" :min="0" :precision="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="warningLineVisible = false">取消</el-button>
        <el-button type="primary" @click="handleUpdateWarningLine">确定</el-button>
      </template>
    </el-dialog>

    <!-- 新建原料弹窗 -->
    <el-dialog v-model="newIngredientVisible" title="新建原料" width="400">
      <el-form :model="newForm" label-width="60px">
        <el-form-item label="名称">
          <el-input v-model="newForm.name" placeholder="原料名称" />
        </el-form-item>
        <el-form-item label="单位">
          <el-select v-model="newForm.unit" placeholder="选择单位">
            <el-option label="kg" value="kg" />
            <el-option label="个" value="个" />
            <el-option label="瓶" value="瓶" />
            <el-option label="袋" value="袋" />
            <el-option label="盒" value="盒" />
          </el-select>
        </el-form-item>
        <el-form-item label="分类">
          <el-input v-model="newForm.category" placeholder="如：蔬菜、肉类、调料" />
        </el-form-item>
        <el-form-item label="预警线">
          <el-input-number v-model="newForm.warning_line" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="进价">
          <el-input-number v-model="newForm.cost_price" :min="0" :precision="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="newIngredientVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCreateIngredient">确定</el-button>
      </template>
    </el-dialog>

    <!-- 采购入库弹窗 -->
    <el-dialog v-model="poReceiveVisible" title="采购入库" width="700px" destroy-on-close>
      <div v-if="approvedPOs.length === 0" style="text-align: center; padding: 40px; color: #909399">
        暂无待入库的采购单
      </div>
      <div v-else>
        <div v-for="po in approvedPOs" :key="po.id" class="po-item">
          <div class="po-info">
            <div class="po-no">{{ po.order_no }}</div>
            <div class="po-meta">
              <span>供应商: {{ po.supplier || '-' }}</span>
              <span>金额: ¥{{ po.total_amount?.toFixed(2) }}</span>
              <span>创建: {{ formatTime(po.created_at) }}</span>
            </div>
          </div>
          <div class="po-action">
            <el-date-picker v-model="po._receiveDate" type="date" value-format="YYYY-MM-DD" placeholder="入库日期" size="small" style="width: 140px" />
            <el-button type="primary" size="small" @click="handlePoReceive(po)">确认入库</el-button>
          </div>
        </div>
      </div>
    </el-dialog>

    <!-- 入库贴纸打印弹窗 -->
    <el-dialog v-model="labelVisible" title="入库贴纸" width="320px" destroy-on-close>
      <div class="sticker-preview">
        <div class="sticker-head">
          <span class="sticker-type">{{ labelData.type }}</span>
          <span class="sticker-date">{{ labelData.date }}</span>
        </div>
        <div class="sticker-items">
          <div v-for="(item, idx) in labelData.items" :key="idx" class="sticker-row">
            <span class="sticker-name">{{ item.name }}</span>
            <span class="sticker-qty">{{ item.quantity }}{{ item.unit }}</span>
          </div>
        </div>
        <div v-if="labelData.orderNo" class="sticker-po">
          {{ labelData.orderNo }}{{ labelData.supplier ? ' · ' + labelData.supplier : '' }}
        </div>
      </div>
      <template #footer>
        <el-button @click="labelVisible = false">关闭</el-button>
        <el-button type="primary" @click="printLabel">打印贴纸</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getStocks, stockIn, adjustStock, createIngredient, getIngredients, deleteStock, updateStockWarningLine, getPurchaseOrders, getPurchaseOrder, receivePurchaseOrder } from '@/api/inventory'
import { printTable } from '@/utils/print'

const loading = ref(false)
const stocks = ref<any[]>([])
const ingredients = ref<any[]>([])
const stockInVisible = ref(false)
const adjustVisible = ref(false)

const stockInForm = reactive({
  ingredient_id: undefined as number | undefined,
  quantity: 1,
  cost_price: 0,
  date: new Date().toISOString().slice(0, 10),
  reason: '',
})

const adjustForm = reactive({
  ingredient_id: 0,
  ingredient_name: '',
  current_qty: 0,
  new_quantity: 0,
  reason: '',
})

const warningLineVisible = ref(false)
const warningLineForm = reactive({
  stock_id: 0,
  ingredient_name: '',
  warning_line: 0,
})

const newIngredientVisible = ref(false)
const newForm = reactive({
  name: '',
  unit: '',
  category: '',
  warning_line: 0,
  cost_price: 0,
})

const poReceiveVisible = ref(false)
const approvedPOs = ref<any[]>([])

const labelVisible = ref(false)
const labelRef = ref<HTMLElement>()
const labelData = reactive({
  type: '',
  date: '',
  items: [] as { name: string; quantity: number; unit: string }[],
  orderNo: '',
  supplier: '',
})

const formatTime = (t: string | null) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const load = async () => {
  loading.value = true
  try {
    const [s, i] = await Promise.all([getStocks(), getIngredients()])
    stocks.value = (s as any) || []
    ingredients.value = (i as any) || []
  } finally {
    loading.value = false
  }
}

const showStockIn = () => {
  stockInForm.ingredient_id = undefined
  stockInForm.quantity = 1
  stockInForm.cost_price = 0
  stockInForm.date = new Date().toISOString().slice(0, 10)
  stockInForm.reason = ''
  stockInVisible.value = true
}

const showStockInDialog = (row: any) => {
  stockInForm.ingredient_id = row.ingredient_id
  stockInForm.quantity = 1
  stockInForm.cost_price = row.cost_price || 0
  stockInForm.date = new Date().toISOString().slice(0, 10)
  stockInForm.reason = ''
  stockInVisible.value = true
}

const showAdjustDialog = (row: any) => {
  adjustForm.ingredient_id = row.ingredient_id
  adjustForm.ingredient_name = row.ingredient?.name || ''
  adjustForm.current_qty = row.quantity
  adjustForm.new_quantity = row.quantity
  adjustForm.reason = ''
  adjustVisible.value = true
}

const showWarningLineDialog = (row: any) => {
  warningLineForm.stock_id = row.id
  warningLineForm.ingredient_name = row.ingredient?.name || ''
  warningLineForm.warning_line = row.warning_line || 0
  warningLineVisible.value = true
}

const handleStockIn = async () => {
  if (!stockInForm.ingredient_id) {
    ElMessage.warning('请选择原料')
    return
  }
  const now = new Date()
  const ts = now.getFullYear().toString() + String(now.getMonth() + 1).padStart(2, '0') + String(now.getDate()).padStart(2, '0') + String(now.getHours()).padStart(2, '0') + String(now.getMinutes()).padStart(2, '0') + String(now.getSeconds()).padStart(2, '0')
  const seq = String(now.getMilliseconds()).padStart(4, '0')
  const miNo = `MI${ts}${seq}`
  const submitData = { ...stockInForm }
  submitData.reason = submitData.reason ? `${submitData.reason} #${miNo}` : `手动入库 #${miNo}`
  await stockIn(submitData as any)
  ElMessage.success('入库成功')
  stockInVisible.value = false
  load()
  // 打印标签
  const ing = ingredients.value.find((i: any) => i.id === stockInForm.ingredient_id)
  Object.assign(labelData, {
    type: '手动入库',
    date: stockInForm.date,
    items: [{ name: ing?.name || '未知原料', quantity: stockInForm.quantity, unit: ing?.unit || '' }],
    orderNo: '',
    supplier: '',
  })
  labelVisible.value = true
}

const handleAdjust = async () => {
  await adjustStock({
    ingredient_id: adjustForm.ingredient_id,
    new_quantity: adjustForm.new_quantity,
    reason: adjustForm.reason,
  })
  ElMessage.success('盘点完成')
  adjustVisible.value = false
  load()
}

const handleUpdateWarningLine = async () => {
  await updateStockWarningLine(warningLineForm.stock_id, warningLineForm.warning_line)
  ElMessage.success('预警线已更新')
  warningLineVisible.value = false
  load()
}

const showNewIngredient = () => {
  Object.assign(newForm, { name: '', unit: '', category: '', warning_line: 0, cost_price: 0 })
  newIngredientVisible.value = true
}

const handleCreateIngredient = async () => {
  if (!newForm.name || !newForm.unit) {
    ElMessage.warning('请填写名称和单位')
    return
  }
  await createIngredient(newForm)
  ElMessage.success('原料创建成功')
  newIngredientVisible.value = false
  load()
}

const handleDeleteStock = async (row: any) => {
  await deleteStock(row.id)
  ElMessage.success('已删除')
  load()
}

const showPoReceive = async () => {
  try {
    const res: any = await getPurchaseOrders({ status: 1, page: 1, page_size: 100 })
    const list = res?.list || []
    list.forEach((po: any) => { po._receiveDate = new Date().toISOString().slice(0, 10) })
    approvedPOs.value = list
  } catch {}
  poReceiveVisible.value = true
}

const handlePoReceive = async (po: any) => {
  try {
    await receivePurchaseOrder(po.id, { receive_date: po._receiveDate })
    ElMessage.success(`${po.order_no} 入库成功`)
    approvedPOs.value = approvedPOs.value.filter(p => p.id !== po.id)
    load()
    // 打印标签
    let items: { name: string; quantity: number; unit: string }[] = []
    try {
      const detail: any = await getPurchaseOrder(po.id)
      items = (detail?.items || []).map((it: any) => ({
        name: it.ingredient?.name || `原料#${it.ingredient_id}`,
        quantity: it.quantity,
        unit: it.ingredient?.unit || '',
      }))
    } catch {}
    Object.assign(labelData, {
      type: '采购入库',
      date: po._receiveDate,
      items,
      orderNo: po.order_no,
      supplier: po.supplier || '',
    })
    labelVisible.value = true
  } catch {}
}

const printLabel = () => {
  const itemsHtml = labelData.items.map(it =>
    `<div class="row"><span class="name">${it.name}</span><span class="qty">${it.quantity}${it.unit}</span></div>`
  ).join('')
  const footerHtml = labelData.orderNo
    ? `<div class="po-info">${labelData.orderNo}${labelData.supplier ? ' · ' + labelData.supplier : ''}</div>`
    : ''
  const html = `<!DOCTYPE html><html><head><meta charset="utf-8"><title>入库贴纸</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  @page { size: 60mm 40mm; margin: 0; }
  body { font-family: 'PingFang SC', '苹方', 'Microsoft YaHei', sans-serif; width: 60mm; height: 40mm; padding: 3mm; display: flex; flex-direction: column; justify-content: center; }
  .label { border: 1.5px solid #333; border-radius: 3mm; height: 100%; padding: 2.5mm 3mm; display: flex; flex-direction: column; justify-content: space-between; overflow: hidden; }
  .head { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px dashed #aaa; padding-bottom: 1.5mm; margin-bottom: 1.5mm; }
  .type { font-size: 11px; font-weight: bold; background: #409eff; color: #fff; padding: 0.5mm 2mm; border-radius: 2mm; }
  .date { font-size: 9px; color: #666; }
  .items { flex: 1; overflow: hidden; }
  .row { display: flex; justify-content: space-between; align-items: center; padding: 0.8mm 0; font-size: 10px; }
  .name { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .qty { font-weight: bold; margin-left: 2mm; white-space: nowrap; }
  .po-info { font-size: 8px; color: #999; text-align: center; margin-top: 1mm; border-top: 1px dashed #ccc; padding-top: 1mm; }
  @media print { body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }
</style></head><body>
<div class="label">
  <div class="head">
    <span class="type">${labelData.type}</span>
    <span class="date">${labelData.date}</span>
  </div>
  <div class="items">${itemsHtml}</div>
  ${footerHtml}
</div>
<script>window.print();<\/script></body></html>`
  const win = window.open('', '_blank')
  if (win) {
    win.document.write(html)
    win.document.close()
  }
}

const handlePrintReport = () => {
  printTable({
    title: '库存报表',
    columns: [
      { label: '原料', width: '120px' },
      { label: '单位', width: '60px' },
      { label: '分类', width: '80px' },
      { label: '当前库存', width: '100px' },
      { label: '预警线', width: '80px' },
      { label: '进价', width: '80px' },
      { label: '状态', width: '80px' },
    ],
    rows: stocks.value.map((s: any) => ({
      '原料': s.ingredient?.name || '-',
      '单位': s.ingredient?.unit || '-',
      '分类': s.ingredient?.category || '-',
      '当前库存': s.quantity,
      '预警线': s.warning_line,
      '进价': `¥${s.cost_price?.toFixed(2) || '0.00'}`,
      '状态': s.quantity <= s.warning_line && s.warning_line > 0 ? '低库存' : '正常',
    })),
  })
}

onMounted(load)
</script>

<style scoped>
.stocks-page {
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

.header-actions {
  display: flex;
  gap: 8px;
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

.btn-outline {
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

.btn-outline:hover {
  background: #f0f1f5;
}

.btn-success {
  height: 32px;
  padding: 0 14px;
  background: #34a853;
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-success:hover {
  background: #2d9249;
}

.table-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  padding: 16px;
}

.warning-text {
  color: var(--color-danger);
  font-weight: bold;
}

.po-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px;
  border: 1px solid var(--border-light, #ebeef5);
  border-radius: 6px;
  margin-bottom: 8px;
}

.po-no {
  font-weight: 600;
  font-size: 14px;
  margin-bottom: 4px;
}

.po-meta {
  font-size: 12px;
  color: #909399;
  display: flex;
  gap: 16px;
}

.po-action {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.sticker-preview {
  width: 226px;
  height: 151px;
  border: 2px solid #333;
  border-radius: 8px;
  padding: 10px 12px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  background: #fff;
}

.sticker-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px dashed #aaa;
  padding-bottom: 6px;
  margin-bottom: 6px;
}

.sticker-type {
  font-size: 12px;
  font-weight: bold;
  background: #409eff;
  color: #fff;
  padding: 1px 8px;
  border-radius: 4px;
}

.sticker-date {
  font-size: 11px;
  color: #666;
}

.sticker-items {
  flex: 1;
  overflow: hidden;
}

.sticker-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 2px 0;
  font-size: 12px;
}

.sticker-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sticker-qty {
  font-weight: bold;
  margin-left: 8px;
  white-space: nowrap;
  color: #409eff;
}

.sticker-po {
  font-size: 10px;
  color: #999;
  text-align: center;
  border-top: 1px dashed #ccc;
  padding-top: 4px;
  margin-top: 4px;
}
</style>
