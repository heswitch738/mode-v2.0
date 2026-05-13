<template>
  <div class="warning-page">
    <div class="page-header">
      <h2 class="page-title">库存预警</h2>
    </div>

    <div class="table-card">

    <el-alert
      v-if="warnings.length > 0"
      :title="`当前有 ${warnings.length} 项原料低于预警线`"
      type="warning"
      :closable="false"
      show-icon
      style="margin-bottom: 16px"
    />

    <el-table :data="warnings" v-loading="loading" stripe>
      <el-table-column prop="ingredient.name" label="原料" width="120" />
      <el-table-column prop="ingredient.unit" label="单位" width="60" />
      <el-table-column prop="quantity" label="当前库存" width="100">
        <template #default="{ row }">
          <span style="color: var(--color-danger); font-weight: bold">{{ row.quantity }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="warning_line" label="预警线" width="80" />
      <el-table-column label="缺口" width="80">
        <template #default="{ row }">
          <span style="color: var(--color-danger)">{{ (row.warning_line - row.quantity).toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="建议采购" width="100">
        <template #default="{ row }">
          {{ (row.warning_line * 2 - row.quantity).toFixed(2) }} {{ row.ingredient?.unit }}
        </template>
      </el-table-column>
    </el-table>

    <el-empty v-if="!loading && warnings.length === 0" description="库存充足，无预警" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { getWarningStocks } from '@/api/inventory'

const loading = ref(false)
const warnings = ref<any[]>([])

const load = async () => {
  loading.value = true
  try {
    warnings.value = (await getWarningStocks()) as any || []
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.warning-page {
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

.table-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5e6e8;
  padding: 16px;
}
</style>
