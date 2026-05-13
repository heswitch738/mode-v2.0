<template>
  <div class="merge-page">
    <div class="page-header">
      <h2 class="page-title">桌台合并 / 转台</h2>
      <button class="btn-outline" @click="loadTables">刷新</button>
    </div>

    <div class="table-card">

      <el-alert title="选择一个用餐中的桌台作为源桌台，再选择目标桌台进行合并或转台操作" type="info" :closable="false" style="margin-bottom: 16px" />

      <div class="tables-grid">
        <div
          v-for="table in tables"
          :key="table.id"
          class="table-item"
          :class="{
            free: table.status === 0,
            dining: table.status === 1,
            reserved: table.status === 2,
            selected: sourceTable?.id === table.id,
            target: targetTable?.id === table.id,
          }"
          @click="selectTable(table)"
        >
          <div class="table-no">{{ table.table_no }}</div>
          <div class="table-info">{{ table.area }} · {{ table.capacity }}人</div>
          <div class="table-status">
            {{ { 0: '空闲', 1: '用餐中', 2: '已预订' }[table.status] || '未知' }}
          </div>
        </div>
      </div>

      <el-divider />

      <el-row :gutter="16" align="middle">
        <el-col :span="8">
          <el-descriptions title="源桌台" :column="1" border size="small">
            <el-descriptions-item label="桌号">{{ sourceTable?.table_no || '-' }}</el-descriptions-item>
            <el-descriptions-item label="状态">{{ sourceTable ? { 0: '空闲', 1: '用餐中', 2: '已预订' }[sourceTable.status] : '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
        <el-col :span="8" style="text-align: center">
          <el-icon :size="32" color="#409eff"><Right /></el-icon>
        </el-col>
        <el-col :span="8">
          <el-descriptions title="目标桌台" :column="1" border size="small">
            <el-descriptions-item label="桌号">{{ targetTable?.table_no || '-' }}</el-descriptions-item>
            <el-descriptions-item label="状态">{{ targetTable ? { 0: '空闲', 1: '用餐中', 2: '已预订' }[targetTable.status] : '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
      </el-row>

      <div style="margin-top: 16px; text-align: center">
        <el-button type="warning" :disabled="!canTransfer" @click="handleTransfer">转台</el-button>
        <el-button type="primary" :disabled="!canMerge" @click="handleMerge">合并</el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Right } from '@element-plus/icons-vue'
import { getTables, updateTable } from '@/api/order'

const tables = ref<any[]>([])
const sourceTable = ref<any>(null)
const targetTable = ref<any>(null)

const canTransfer = computed(() => {
  return sourceTable.value?.status === 1 && targetTable.value?.status === 0
})

const canMerge = computed(() => {
  return sourceTable.value?.status === 1 && targetTable.value?.status === 1
})

const loadTables = async () => {
  try {
    tables.value = (await getTables()) || []
  } catch {}
}

const selectTable = (table: any) => {
  if (!sourceTable.value) {
    if (table.status === 1) {
      sourceTable.value = table
    } else {
      ElMessage.warning('请先选择用餐中的桌台作为源桌台')
    }
  } else if (!targetTable.value) {
    if (table.id === sourceTable.value.id) {
      sourceTable.value = null
      return
    }
    targetTable.value = table
  } else {
    sourceTable.value = null
    targetTable.value = null
    if (table.status === 1) {
      sourceTable.value = table
    }
  }
}

const handleTransfer = async () => {
  await ElMessageBox.confirm(`确认将 ${sourceTable.value.table_no} 的订单转移到 ${targetTable.value.table_no}？`, '转台确认')
  try {
    await updateTable(targetTable.value.id, { status: 1, current_order_id: sourceTable.value.current_order_id })
    await updateTable(sourceTable.value.id, { status: 0, current_order_id: null })
    ElMessage.success('转台成功')
    sourceTable.value = null
    targetTable.value = null
    loadTables()
  } catch {}
}

const handleMerge = async () => {
  await ElMessageBox.confirm(`确认将 ${sourceTable.value.table_no} 合并到 ${targetTable.value.table_no}？`, '合并确认')
  try {
    await updateTable(sourceTable.value.id, { status: 0, current_order_id: null })
    ElMessage.success('合并成功')
    sourceTable.value = null
    targetTable.value = null
    loadTables()
  } catch {}
}

onMounted(() => {
  loadTables()
})
</script>

<style scoped>
.merge-page {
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

.table-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  padding: 16px;
}

.tables-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
}

.table-item {
  border: 2px solid #e5e6e8;
  border-radius: 12px;
  padding: 16px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s;
}

.table-item:hover {
  border-color: #3370ff;
}

.table-item.free {
  background: #f0f9eb;
  border-color: #b3e19d;
}

.table-item.dining {
  background: #fdf6ec;
  border-color: #f5a623;
}

.table-item.reserved {
  background: #fef0f0;
  border-color: #f89898;
}

.table-item.selected {
  border-color: #3370ff;
  box-shadow: 0 0 0 2px rgba(51, 112, 255, 0.3);
}

.table-item.target {
  border-color: #67c23a;
  box-shadow: 0 0 0 2px rgba(103, 194, 58, 0.3);
}

.table-no {
  font-size: 18px;
  font-weight: bold;
  color: #1f2329;
}

.table-info {
  font-size: 12px;
  color: #8f959e;
  margin-top: 4px;
}

.table-status {
  font-size: 12px;
  margin-top: 8px;
}
</style>
