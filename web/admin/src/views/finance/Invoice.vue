<template>
  <div class="invoice-page">
    <div class="page-header">
      <h2 class="page-title">票据管理</h2>
      <button class="btn-primary" @click="openDialog()">新增票据</button>
    </div>

    <div class="filter-tabs">
      <div class="tab-group">
        <span class="tab-label">类型</span>
        <div class="tab-buttons">
          <button
            v-for="item in typeOptions"
            :key="item.value"
            :class="['tab-btn', { active: filterType === item.value }]"
            @click="filterType = item.value; loadInvoices()"
          >{{ item.label }}</button>
        </div>
      </div>
      <div class="tab-group">
        <span class="tab-label">日期</span>
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          size="small"
          @change="loadInvoices"
        />
      </div>
    </div>

    <div class="table-card">

      <el-table :data="invoices" stripe v-loading="loading">
        <el-table-column prop="invoice_no" label="发票号码" width="150" />
        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="row.type === 1 ? 'success' : 'warning'" size="small">
              {{ row.type === 1 ? '销项发票' : '进项发票' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="发票抬头" min-width="180" show-overflow-tooltip />
        <el-table-column prop="tax_no" label="税号" width="150" show-overflow-tooltip />
        <el-table-column prop="amount" label="金额" width="120">
          <template #default="{ row }">¥{{ row.amount.toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="tax_amount" label="税额" width="100">
          <template #default="{ row }">¥{{ (row.tax_amount || 0).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="content" label="内容摘要" min-width="150" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="invoice_date" label="开票日期" width="110" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openPreview(row)">预览</el-button>
            <el-button type="success" link size="small" @click="handlePrint(row)">打印</el-button>
            <el-button type="primary" link size="small" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确定删除？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button type="danger" link size="small">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-if="total > pageSize"
        layout="total, prev, pager, next"
        :total="total"
        :page-size="pageSize"
        :current-page="currentPage"
        @current-change="handlePageChange"
        class="pagination"
      />
    </div>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑票据' : '新增票据'" width="560px" destroy-on-close>
      <el-form :model="form" label-width="80px">
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="票据类型" required>
              <el-select v-model="form.type" style="width: 100%">
                <el-option label="销项发票" :value="1" />
                <el-option label="进项发票" :value="2" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-select v-model="form.status" style="width: 100%">
                <el-option label="正常" :value="1" />
                <el-option label="作废" :value="2" />
                <el-option label="红冲" :value="3" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="发票抬头" required>
          <el-input v-model="form.title" placeholder="单位或个人名称" />
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="税号">
              <el-input v-model="form.tax_no" placeholder="纳税人识别号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="发票号码">
              <el-input v-model="form.invoice_no" placeholder="发票代码和号码" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="金额" required>
              <el-input-number v-model="form.amount" :min="0.01" :precision="2" :step="100" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="税额">
              <el-input-number v-model="form.tax_amount" :min="0" :precision="2" :step="10" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="开票日期" required>
          <el-date-picker v-model="form.invoice_date" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
        </el-form-item>
        <el-form-item label="内容摘要">
          <el-input v-model="form.content" type="textarea" :rows="2" placeholder="发票内容摘要（可选）" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" placeholder="备注信息（可选）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 预览弹窗 -->
    <el-dialog v-model="previewVisible" title="票据预览" width="680px" destroy-on-close>
      <div class="invoice-preview" v-if="previewData">
        <div class="preview-header">
          <div class="preview-title">{{ previewData.type === 1 ? '增值税普通发票' : '增值税普通发票（进项）' }}</div>
          <div class="preview-status" :class="'status-' + previewData.status">{{ statusText(previewData.status) }}</div>
        </div>
        <div class="preview-info-row">
          <div class="info-item">
            <span class="info-label">发票号码：</span>
            <span class="info-value">{{ previewData.invoice_no || '-' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">开票日期：</span>
            <span class="info-value">{{ previewData.invoice_date }}</span>
          </div>
        </div>
        <div class="preview-divider"></div>
        <div class="preview-info-row">
          <div class="info-item">
            <span class="info-label">购买方名称：</span>
            <span class="info-value highlight">{{ previewData.title }}</span>
          </div>
        </div>
        <div class="preview-info-row" v-if="previewData.tax_no">
          <div class="info-item">
            <span class="info-label">纳税人识别号：</span>
            <span class="info-value">{{ previewData.tax_no }}</span>
          </div>
        </div>
        <div class="preview-divider"></div>
        <table class="preview-table">
          <thead>
            <tr>
              <th>项目名称</th>
              <th>金额</th>
              <th>税率</th>
              <th>税额</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>{{ previewData.content || '餐饮服务' }}</td>
              <td class="text-right">¥{{ previewData.amount.toFixed(2) }}</td>
              <td class="text-right">6%</td>
              <td class="text-right">¥{{ (previewData.tax_amount || 0).toFixed(2) }}</td>
            </tr>
          </tbody>
          <tfoot>
            <tr>
              <td><strong>合计</strong></td>
              <td class="text-right"><strong>¥{{ previewData.amount.toFixed(2) }}</strong></td>
              <td></td>
              <td class="text-right"><strong>¥{{ (previewData.tax_amount || 0).toFixed(2) }}</strong></td>
            </tr>
          </tfoot>
        </table>
        <div class="preview-footer">
          <div class="info-item">
            <span class="info-label">价税合计（大写）：</span>
            <span class="info-value highlight">{{ amountToChinese(previewData.amount + (previewData.tax_amount || 0)) }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">（小写）：</span>
            <span class="info-value highlight">¥{{ (previewData.amount + (previewData.tax_amount || 0)).toFixed(2) }}</span>
          </div>
        </div>
        <div class="preview-remark" v-if="previewData.remark">
          <span class="info-label">备注：</span>
          <span>{{ previewData.remark }}</span>
        </div>
      </div>
      <template #footer>
        <el-button @click="previewVisible = false">关闭</el-button>
        <el-button type="primary" @click="handlePrint(previewData)">打印</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getInvoices, createInvoice, updateInvoice, deleteInvoice } from '@/api/finance'

const invoices = ref<any[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = 20
const loading = ref(false)
const dateRange = ref<[string, string] | null>(null)
const filterType = ref<number | ''>('')

const typeOptions = [
  { label: '全部', value: '' },
  { label: '销项发票', value: 1 },
  { label: '进项发票', value: 2 },
]

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const submitting = ref(false)
const previewVisible = ref(false)
const previewData = ref<any>(null)
const form = reactive({
  type: 1,
  amount: 0,
  tax_amount: 0,
  title: '',
  tax_no: '',
  invoice_no: '',
  content: '',
  status: 1,
  invoice_date: '',
  remark: '',
})

const statusText = (s: number) => ({ 1: '正常', 2: '作废', 3: '红冲' }[s] || '未知')
const statusType = (s: number) => ({ 1: 'success', 2: 'info', 3: 'danger' }[s] || 'info')

const loadInvoices = async () => {
  loading.value = true
  try {
    const params: any = { page: currentPage.value, page_size: pageSize }
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    if (filterType.value) {
      params.type = filterType.value
    }
    const res: any = await getInvoices(params)
    invoices.value = res?.list || []
    total.value = res?.total || 0
  } catch {} finally {
    loading.value = false
  }
}

const openDialog = (row?: any) => {
  if (row) {
    editingId.value = row.id
    form.type = row.type
    form.amount = row.amount
    form.tax_amount = row.tax_amount || 0
    form.title = row.title
    form.tax_no = row.tax_no || ''
    form.invoice_no = row.invoice_no || ''
    form.content = row.content || ''
    form.status = row.status
    form.invoice_date = row.invoice_date
    form.remark = row.remark || ''
  } else {
    editingId.value = null
    form.type = 1
    form.amount = 0
    form.tax_amount = 0
    form.title = ''
    form.tax_no = ''
    form.invoice_no = ''
    form.content = ''
    form.status = 1
    form.invoice_date = new Date().toISOString().slice(0, 10)
    form.remark = ''
  }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (!form.title || form.amount <= 0) {
    ElMessage.warning('请填写发票抬头和金额')
    return
  }
  submitting.value = true
  try {
    if (editingId.value) {
      await updateInvoice(editingId.value, form)
      ElMessage.success('更新成功')
    } else {
      await createInvoice(form)
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    loadInvoices()
  } catch {} finally {
    submitting.value = false
  }
}

const handleDelete = async (id: number) => {
  try {
    await deleteInvoice(id)
    ElMessage.success('已删除')
    loadInvoices()
  } catch {}
}

const handlePageChange = (page: number) => {
  currentPage.value = page
  loadInvoices()
}

const openPreview = (row: any) => {
  previewData.value = { ...row }
  previewVisible.value = true
}

const amountToChinese = (amount: number) => {
  const digits = ['零', '壹', '贰', '叁', '肆', '伍', '陆', '柒', '捌', '玖']
  const units = ['', '拾', '佰', '仟']
  const bigUnits = ['', '万', '亿']

  const intPart = Math.floor(amount)
  const decPart = Math.round((amount - intPart) * 100)

  let result = ''
  if (intPart === 0) {
    result = '零'
  } else {
    const str = String(intPart)
    const groups = []
    for (let i = str.length; i > 0; i -= 4) {
      groups.unshift(str.slice(Math.max(0, i - 4), i))
    }

    groups.forEach((group, gi) => {
      let groupStr = ''
      const padded = group.padStart(4, '0')
      let hasNonZero = false
      let prevZero = false

      for (let i = 0; i < 4; i++) {
        const d = parseInt(padded[i])
        if (d !== 0) {
          if (prevZero) groupStr += '零'
          groupStr += digits[d] + units[3 - i]
          hasNonZero = true
          prevZero = false
        } else {
          prevZero = true
        }
      }

      if (hasNonZero) {
        result += groupStr + bigUnits[groups.length - 1 - gi]
      }
    })
  }

  result += '元'

  const jiao = Math.floor(decPart / 10)
  const fen = decPart % 10
  if (jiao === 0 && fen === 0) {
    result += '整'
  } else {
    if (jiao > 0) result += digits[jiao] + '角'
    else if (fen > 0) result += '零'
    if (fen > 0) result += digits[fen] + '分'
  }

  return result
}

const handlePrint = (row: any) => {
  const data = row || previewData.value
  if (!data) return

  const html = `<!DOCTYPE html><html><head><meta charset="utf-8"><title>发票 - ${data.invoice_no || ''}</title>
<style>
  * { margin: 0; padding: 0; box-sizing: border-box; }
  body { font-family: 'PingFang SC', 'Microsoft YaHei', sans-serif; padding: 30px; color: #333; }
  .invoice { max-width: 600px; margin: 0 auto; border: 2px solid #333; padding: 20px; }
  .header { text-align: center; border-bottom: 2px solid #333; padding-bottom: 12px; margin-bottom: 16px; }
  .title { font-size: 20px; font-weight: bold; color: #c00; }
  .status { display: inline-block; padding: 2px 8px; border-radius: 4px; font-size: 12px; margin-left: 10px; }
  .status-1 { background: #e8f5e9; color: #2e7d32; }
  .status-2 { background: #f5f5f5; color: #999; }
  .status-3 { background: #fbe9e7; color: #c62828; }
  .info-row { display: flex; justify-content: space-between; margin-bottom: 8px; font-size: 13px; }
  .info-label { color: #666; }
  .divider { border-top: 1px dashed #999; margin: 12px 0; }
  table { width: 100%; border-collapse: collapse; margin: 12px 0; }
  th, td { border: 1px solid #333; padding: 8px 12px; font-size: 13px; }
  th { background: #f5f5f5; }
  .text-right { text-align: right; }
  tfoot td { font-weight: bold; }
  .footer { margin-top: 16px; font-size: 13px; }
  .footer .highlight { color: #c00; font-weight: bold; }
  .remark { margin-top: 12px; padding-top: 12px; border-top: 1px dashed #999; font-size: 12px; color: #666; }
  .amount-chinese { color: #c00; font-weight: bold; }
  @media print { body { padding: 0; } .invoice { border: 1px solid #333; } }
</style>
</head><body>
<div class="invoice">
  <div class="header">
    <span class="title">${data.type === 1 ? '增值税普通发票' : '增值税普通发票（进项）'}</span>
    <span class="status status-${data.status}">${statusText(data.status)}</span>
  </div>
  <div class="info-row">
    <div><span class="info-label">发票号码：</span>${data.invoice_no || '-'}</div>
    <div><span class="info-label">开票日期：</span>${data.invoice_date}</div>
  </div>
  <div class="divider"></div>
  <div class="info-row">
    <div><span class="info-label">购买方名称：</span><strong>${data.title}</strong></div>
  </div>
  ${data.tax_no ? '<div class="info-row"><div><span class="info-label">纳税人识别号：</span>' + data.tax_no + '</div></div>' : ''}
  <div class="divider"></div>
  <table>
    <thead><tr><th>项目名称</th><th class="text-right">金额</th><th class="text-right">税率</th><th class="text-right">税额</th></tr></thead>
    <tbody>
      <tr>
        <td>${data.content || '餐饮服务'}</td>
        <td class="text-right">¥${data.amount.toFixed(2)}</td>
        <td class="text-right">6%</td>
        <td class="text-right">¥${(data.tax_amount || 0).toFixed(2)}</td>
      </tr>
    </tbody>
    <tfoot>
      <tr>
        <td><strong>合计</strong></td>
        <td class="text-right"><strong>¥${data.amount.toFixed(2)}</strong></td>
        <td></td>
        <td class="text-right"><strong>¥${(data.tax_amount || 0).toFixed(2)}</strong></td>
      </tr>
    </tfoot>
  </table>
  <div class="footer">
    <div><span class="info-label">价税合计（大写）：</span><span class="amount-chinese">${amountToChinese(data.amount + (data.tax_amount || 0))}</span></div>
    <div><span class="info-label">（小写）：</span><span class="highlight">¥${(data.amount + (data.tax_amount || 0)).toFixed(2)}</span></div>
  </div>
  ${data.remark ? '<div class="remark"><span class="info-label">备注：</span>' + data.remark + '</div>' : ''}
</div>
<script>window.onload=function(){window.print();}<\/script>
</body></html>`

  const win = window.open('', '_blank')
  if (win) {
    win.document.write(html)
    win.document.close()
  }
}

onMounted(() => {
  loadInvoices()
})
</script>

<style scoped>
.invoice-page {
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

.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}

.invoice-preview {
  padding: 10px;
}

.preview-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 2px solid #333;
  padding-bottom: 12px;
  margin-bottom: 16px;
}

.preview-title {
  font-size: 20px;
  font-weight: bold;
  color: #c00;
}

.preview-status {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 4px;
  font-size: 13px;
}

.status-1 { background: #e8f5e9; color: #2e7d32; }
.status-2 { background: #f5f5f5; color: #999; }
.status-3 { background: #fbe9e7; color: #c62828; }

.preview-info-row {
  display: flex;
  gap: 40px;
  margin-bottom: 8px;
  font-size: 14px;
}

.info-label {
  color: #666;
}

.info-value {
  color: #333;
}

.info-value.highlight {
  color: #c00;
  font-weight: bold;
}

.preview-divider {
  border-top: 1px dashed #999;
  margin: 12px 0;
}

.preview-table {
  width: 100%;
  border-collapse: collapse;
  margin: 12px 0;
}

.preview-table th,
.preview-table td {
  border: 1px solid #333;
  padding: 8px 12px;
  font-size: 13px;
}

.preview-table th {
  background: #f5f5f5;
}

.text-right {
  text-align: right;
}

.preview-table tfoot td {
  font-weight: bold;
}

.preview-footer {
  margin-top: 16px;
  font-size: 14px;
}

.preview-remark {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px dashed #999;
  font-size: 13px;
  color: #666;
}
</style>
