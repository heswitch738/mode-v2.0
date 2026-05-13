<template>
  <div class="stock-logs-page">
    <div class="page-header">
      <h2 class="page-title">库存流水</h2>
      <button class="btn-outline" @click="loadLogs">刷新</button>
    </div>

    <div class="filter-tabs">
      <div class="tab-group">
        <span class="tab-label">原料</span>
        <div class="tab-buttons">
          <button
            :class="['tab-btn', { active: filterIngredient === '' }]"
            @click="filterIngredient = ''; loadLogs()"
          >全部</button>
          <button
            v-for="ing in ingredients"
            :key="ing.id"
            :class="['tab-btn', { active: filterIngredient === String(ing.id) }]"
            @click="filterIngredient = String(ing.id); loadLogs()"
          >{{ ing.name }}</button>
        </div>
      </div>
    </div>

    <div class="table-card">

      <el-table :data="logs" stripe v-loading="loading">
        <el-table-column prop="created_at" label="时间" width="170">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="原料" width="120">
          <template #default="{ row }">{{ row.ingredient?.name || '-' }}</template>
        </el-table-column>
        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="typeTag(row.type)" size="small">{{ typeText(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="change_qty" label="变动数量" width="100">
          <template #default="{ row }">
            <span :style="{ color: row.change_qty > 0 ? '#67c23a' : '#f56c6c' }">
              {{ row.change_qty > 0 ? '+' : '' }}{{ row.change_qty }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="单价" width="90">
          <template #default="{ row }">
            {{ row.cost_price > 0 ? '¥' + row.cost_price.toFixed(2) : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="金额" width="100">
          <template #default="{ row }">
            {{ row.cost_price > 0 ? '¥' + (row.cost_price * Math.abs(row.change_qty)).toFixed(2) : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="before_qty" label="变动前" width="80" />
        <el-table-column prop="after_qty" label="变动后" width="80" />
        <el-table-column prop="reason" label="原因" min-width="150" />
        <el-table-column prop="operator" label="操作人" width="80" />
      </el-table>

      <el-pagination
        v-if="total > pageSize"
        style="margin-top: 16px; justify-content: flex-end"
        :current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="p => { page = p; loadLogs() }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getStockLogs, getIngredients } from '@/api/inventory'

const logs = ref<any[]>([])
const ingredients = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const filterIngredient = ref('')

const formatTime = (t: string | null) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const typeText = (t: number) => ({ 1: '入库', 2: '订单扣减', 3: '盘点调整', 4: '损耗' }[t] || '未知')
const typeTag = (t: number) => ({ 1: 'success', 2: 'danger', 3: 'warning', 4: 'info' }[t] || '')

const loadLogs = async () => {
  loading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize }
    if (filterIngredient.value !== '') params.ingredient_id = Number(filterIngredient.value)
    const res: any = await getStockLogs(params)
    logs.value = res?.list || []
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

onMounted(() => {
  loadIngredients()
  loadLogs()
})
</script>

<style scoped>
.stock-logs-page {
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
  flex-wrap: wrap;
  gap: 4px;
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
</style>
