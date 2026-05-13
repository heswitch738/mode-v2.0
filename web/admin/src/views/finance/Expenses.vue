<template>
  <div class="expenses-page">
    <div class="page-header">
      <h2 class="page-title">支出管理</h2>
      <button class="btn-primary" @click="openDialog()">新增支出</button>
    </div>

    <div class="filter-tabs">
      <div class="tab-group">
        <span class="tab-label">类别</span>
        <div class="tab-buttons">
          <button
            v-for="c in categoryOptions"
            :key="c.value"
            :class="['tab-btn', { active: filterCategory === c.value }]"
            @click="filterCategory = c.value; loadExpenses()"
          >{{ c.label }}</button>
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
          @change="loadExpenses"
        />
      </div>
    </div>

    <div class="table-card">

      <el-table :data="expenses" stripe v-loading="loading">
        <el-table-column prop="category" label="类别" width="120">
          <template #default="{ row }">
            <el-tag size="small">{{ row.category }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额" width="120">
          <template #default="{ row }">¥{{ row.amount.toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="description" label="说明" min-width="200" show-overflow-tooltip />
        <el-table-column prop="expense_date" label="日期" width="120" />
        <el-table-column prop="created_at" label="创建时间" width="170">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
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
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑支出' : '新增支出'" width="480px" destroy-on-close>
      <el-form :model="form" label-width="70px">
        <el-form-item label="类别" required>
          <el-select v-model="form.category" placeholder="选择类别" style="width: 100%">
            <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item label="金额" required>
          <el-input-number v-model="form.amount" :min="0.01" :precision="2" :step="100" style="width: 100%" />
        </el-form-item>
        <el-form-item label="日期" required>
          <el-date-picker v-model="form.expense_date" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="支出说明（可选）" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getExpenses, createExpense, updateExpense, deleteExpense } from '@/api/finance'

const categories = ['食材采购', '人工', '房租', '水电', '设备', '营销', '其他']

const categoryOptions = [
  { label: '全部', value: '' },
  ...categories.map(c => ({ label: c, value: c })),
]

const expenses = ref<any[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = 20
const loading = ref(false)
const dateRange = ref<[string, string] | null>(null)
const filterCategory = ref('')

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const submitting = ref(false)
const form = reactive({
  category: '',
  amount: 0,
  description: '',
  expense_date: '',
})

const formatTime = (t: string) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const loadExpenses = async () => {
  loading.value = true
  try {
    const params: any = { page: currentPage.value, page_size: pageSize }
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    if (filterCategory.value) {
      params.category = filterCategory.value
    }
    const res: any = await getExpenses(params)
    expenses.value = res?.list || []
    total.value = res?.total || 0
  } catch {} finally {
    loading.value = false
  }
}

const openDialog = (row?: any) => {
  if (row) {
    editingId.value = row.id
    form.category = row.category
    form.amount = row.amount
    form.description = row.description || ''
    form.expense_date = row.expense_date
  } else {
    editingId.value = null
    form.category = ''
    form.amount = 0
    form.description = ''
    form.expense_date = new Date().toISOString().slice(0, 10)
  }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  if (!form.category || form.amount <= 0) {
    ElMessage.warning('请填写类别和金额')
    return
  }
  submitting.value = true
  try {
    if (editingId.value) {
      await updateExpense(editingId.value, form)
      ElMessage.success('更新成功')
    } else {
      await createExpense(form)
      ElMessage.success('添加成功')
    }
    dialogVisible.value = false
    loadExpenses()
  } catch {} finally {
    submitting.value = false
  }
}

const handleDelete = async (id: number) => {
  try {
    await deleteExpense(id)
    ElMessage.success('已删除')
    loadExpenses()
  } catch {}
}

const handlePageChange = (page: number) => {
  currentPage.value = page
  loadExpenses()
}

onMounted(() => {
  loadExpenses()
})
</script>

<style scoped>
.expenses-page {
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
</style>
