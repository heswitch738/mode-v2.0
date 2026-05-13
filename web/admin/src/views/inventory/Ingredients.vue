<template>
  <div class="ingredients-page">
    <div class="page-header">
      <h2 class="page-title">原料管理</h2>
      <button class="btn-primary" @click="showAdd">新增原料</button>
    </div>

    <div class="table-card">

    <el-table :data="ingredients" v-loading="loading" stripe>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="原料名称" />
      <el-table-column prop="unit" label="单位" width="80" />
      <el-table-column prop="category" label="分类" width="100" />
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="showEdit(row)">编辑</el-button>
          <el-popconfirm title="确定删除该原料？" @confirm="handleDelete(row.id)">
            <template #reference>
              <el-button size="small" type="danger">删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑原料' : '新增原料'" width="400">
      <el-form :model="form" label-width="60px">
        <el-form-item label="名称">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="单位">
          <el-select v-model="form.unit" placeholder="选择单位">
            <el-option label="kg" value="kg" />
            <el-option label="个" value="个" />
            <el-option label="瓶" value="瓶" />
            <el-option label="袋" value="袋" />
            <el-option label="盒" value="盒" />
          </el-select>
        </el-form-item>
        <el-form-item label="分类">
          <el-input v-model="form.category" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { getIngredients, createIngredient, updateIngredient, deleteIngredient } from '@/api/inventory'

const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(0)
const ingredients = ref<any[]>([])

const form = reactive({ name: '', unit: '', category: '' })

const load = async () => {
  loading.value = true
  try {
    ingredients.value = (await getIngredients()) as any || []
  } finally {
    loading.value = false
  }
}

const showAdd = () => {
  isEdit.value = false
  Object.assign(form, { name: '', unit: '', category: '' })
  dialogVisible.value = true
}

const showEdit = (row: any) => {
  isEdit.value = true
  editId.value = row.id
  Object.assign(form, { name: row.name, unit: row.unit, category: row.category })
  dialogVisible.value = true
}

const handleDelete = async (id: number) => {
  await deleteIngredient(id)
  ElMessage.success('已删除')
  load()
}

const handleSubmit = async () => {
  if (!form.name || !form.unit) {
    ElMessage.warning('请填写完整')
    return
  }
  if (isEdit.value) {
    await updateIngredient(editId.value, form)
  } else {
    await createIngredient(form)
  }
  ElMessage.success('操作成功')
  dialogVisible.value = false
  load()
}

onMounted(load)
</script>

<style scoped>
.ingredients-page {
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
</style>
