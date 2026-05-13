<template>
  <div class="tables-page">
    <div class="page-header">
      <h2 class="page-title">桌台管理</h2>
      <button class="btn-primary" @click="showAddDialog">添加桌台</button>
    </div>

    <div class="tables-grid">
      <div
        v-for="table in tables"
        :key="table.id"
        <el-card
          shadow="hover"
          :body-style="{ padding: '20px', textAlign: 'center', cursor: 'pointer' }"
          :class="['table-item', tableStatusClass(table.status)]"
          @click="showEditDialog(table)"
        >
          <div class="table-no">{{ table.table_no }}</div>
          <div class="table-area">{{ table.area }}</div>
          <div class="table-capacity">{{ table.capacity }}人桌</div>
          <div class="table-actions">
            <span :class="['action-badge', tableStatusClass(table.status)]">
              <el-icon size="12"><component :is="tableStatusIcon(table.status)" /></el-icon>
              {{ tableStatusText(table.status) }}
            </span>
            <span class="action-badge badge-qr" @click.stop="showQrDialog(table)">
              <el-icon size="12"><Cellphone /></el-icon> 二维码
            </span>
          </div>
          <div v-if="table.current_order_id" class="table-order">
            订单 #{{ table.current_order_id }}
          </div>
        </div>
      </div>
    </div>

    <!-- 添加/编辑桌台弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑桌台' : '添加桌台'" width="400">
      <el-form :model="form" label-width="70px">
        <el-form-item label="桌号">
          <el-input v-model="form.table_no" placeholder="如 A1, B2" />
        </el-form-item>
        <el-form-item label="容纳人数">
          <el-input-number v-model="form.capacity" :min="1" :max="20" />
        </el-form-item>
        <el-form-item label="区域">
          <el-input v-model="form.area" placeholder="如：大厅、包间" />
        </el-form-item>
        <el-form-item label="状态" v-if="isEdit">
          <el-select v-model="form.status">
            <el-option label="空闲" :value="0" />
            <el-option label="用餐中" :value="1" />
            <el-option label="已预订" :value="2" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button v-if="isEdit" type="danger" @click="handleDelete" style="float: left">删除</el-button>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 二维码弹窗 -->
    <el-dialog v-model="qrVisible" :title="`桌台 ${qrTable} - 扫码点餐`" width="360" destroy-on-close>
      <div class="qr-container">
        <canvas ref="qrCanvasRef"></canvas>
        <div class="qr-table-label">{{ qrTable }}</div>
        <div class="qr-hint">扫码进入点餐页面</div>
      </div>
      <template #footer>
        <el-button @click="printQr">打印</el-button>
        <el-button type="primary" @click="downloadQr">下载</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Cellphone, CircleCheck, ForkSpoon, Clock } from '@element-plus/icons-vue'
import QRCode from 'qrcode'
import { getTables, createTable, updateTable, deleteTable } from '@/api/order'

const tables = ref<any[]>([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)

const form = reactive({
  table_no: '',
  capacity: 4,
  area: '',
  status: 0,
})

const qrVisible = ref(false)
const qrTable = ref('')
const qrCanvasRef = ref<HTMLCanvasElement>()

const tableStatusText = (s: number) => ['空闲', '用餐中', '已预订'][s] || '未知'
const tableStatusType = (s: number) => ['success', 'danger', 'warning'][s] || 'info'
const tableStatusClass = (s: number) => ['table-free', 'table-dining', 'table-reserved'][s] || ''
const tableStatusIcon = (s: number) => [CircleCheck, ForkSpoon, Clock][s] || CircleCheck

const load = async () => {
  try {
    tables.value = (await getTables()) as any || []
  } catch {}
}

const showAddDialog = () => {
  isEdit.value = false
  editId.value = 0
  Object.assign(form, { table_no: '', capacity: 4, area: '', status: 0 })
  dialogVisible.value = true
}

const showEditDialog = (table: any) => {
  isEdit.value = true
  editId.value = table.id
  Object.assign(form, {
    table_no: table.table_no,
    capacity: table.capacity,
    area: table.area || '',
    status: table.status,
  })
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (!form.table_no) {
    ElMessage.warning('请输入桌号')
    return
  }
  if (isEdit.value) {
    await updateTable(editId.value, form)
    ElMessage.success('桌台已更新')
  } else {
    await createTable(form)
    ElMessage.success('桌台已添加')
  }
  dialogVisible.value = false
  load()
}

const handleDelete = async () => {
  await ElMessageBox.confirm('确定删除该桌台？用餐中的桌台无法删除。', '确认删除', { type: 'warning' })
  await deleteTable(editId.value)
  ElMessage.success('桌台已删除')
  dialogVisible.value = false
  load()
}

const showQrDialog = async (table: any) => {
  qrTable.value = table.table_no
  qrVisible.value = true
  await nextTick()
  const baseUrl = window.location.origin
  const url = `${baseUrl}/#/pages/order/Index?table_no=${encodeURIComponent(table.table_no)}`
  if (qrCanvasRef.value) {
    QRCode.toCanvas(qrCanvasRef.value, url, {
      width: 240,
      margin: 2,
      color: { dark: '#303133', light: '#ffffff' },
    })
  }
}

const printQr = () => {
  const canvas = qrCanvasRef.value
  if (!canvas) return
  const dataUrl = canvas.toDataURL('image/png')
  const html = `<!DOCTYPE html><html><head><meta charset="utf-8"><title>桌台${qrTable.value}二维码</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  @page { size: 80mm 100mm; margin: 0; }
  body { font-family: 'PingFang SC', '苹方', 'Microsoft YaHei', sans-serif; width: 80mm; padding: 5mm; text-align: center; }
  img { width: 60mm; height: 60mm; }
  .label { font-size: 16px; font-weight: bold; margin: 3mm 0; }
  .hint { font-size: 11px; color: #666; }
  @media print { body { -webkit-print-color-adjust: exact; print-color-adjust: exact; } }
</style></head><body>
<img src="${dataUrl}" />
<div class="label">${qrTable.value}</div>
<div class="hint">扫码点餐</div>
<script>window.print();<\/script></body></html>`
  const win = window.open('', '_blank')
  if (win) {
    win.document.write(html)
    win.document.close()
  }
}

const downloadQr = () => {
  const canvas = qrCanvasRef.value
  if (!canvas) return
  const a = document.createElement('a')
  a.href = canvas.toDataURL('image/png')
  a.download = `桌台${qrTable.value}_二维码.png`
  a.click()
}

onMounted(load)
</script>

<style scoped>
.tables-page {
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

.tables-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 16px;
}

.table-item {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s;
  border: 2px solid #e5e6e8;
}

.table-item:hover {
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.06);
}

.table-item.table-free {
  border-color: #34a853;
}

.table-item.table-dining {
  border-color: #e54b4b;
}

.table-item.table-reserved {
  border-color: #e8850c;
}

.table-no {
  font-size: 24px;
  font-weight: bold;
  color: #1f2329;
}

.table-area {
  font-size: 12px;
  color: #8f959e;
  margin: 4px 0;
}

.table-capacity {
  font-size: 12px;
  color: #646a73;
  margin-bottom: 10px;
}

.table-actions {
  display: flex;
  justify-content: center;
  gap: 6px;
}

.action-badge {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 3px 10px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
}

.table-free.action-badge {
  background: #eef9ee;
  color: #34a853;
}

.table-dining.action-badge {
  background: #fef2f2;
  color: #e54b4b;
}

.table-reserved.action-badge {
  background: #fff7ed;
  color: #e8850c;
}

.badge-qr {
  background: #eef3ff;
  color: #3370ff;
  cursor: pointer;
  transition: all 0.2s;
}

.badge-qr:hover {
  background: #3370ff;
  color: #fff;
}

.table-order {
  font-size: 12px;
  color: #e54b4b;
  margin-top: 8px;
}

.qr-container {
  text-align: center;
  padding: 16px 0;
}

.qr-container canvas {
  border: 1px solid #e5e6e8;
  border-radius: 8px;
}

.qr-table-label {
  font-size: 28px;
  font-weight: bold;
  margin-top: 12px;
  color: #1f2329;
}

.qr-hint {
  font-size: 13px;
  color: #8f959e;
  margin-top: 4px;
}
</style>
