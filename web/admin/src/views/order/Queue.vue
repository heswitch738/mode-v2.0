<template>
  <div class="queue-page">
    <div class="page-header">
      <h2 class="page-title">排队叫号</h2>
      <button class="btn-primary" @click="showAdd">新增排队</button>
    </div>

    <div class="table-card">

    <el-table :data="queues" v-loading="loading" stripe>
      <el-table-column prop="queue_no" label="排队号" width="120" />
      <el-table-column prop="phone" label="手机号" width="120" />
      <el-table-column prop="people_count" label="人数" width="60" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="queueStatusType(row.status)" size="small">
            {{ queueStatusText(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="取号时间" width="180" />
      <el-table-column prop="called_at" label="叫号时间" width="180" />
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button v-if="row.status === 0" size="small" type="primary" @click="handleCall(row.id)">叫号</el-button>
          <el-button v-if="row.status === 1" size="small" type="success" @click="handleSeat(row.id)">入座</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="addVisible" title="新增排队" width="400">
      <el-form :model="form" label-width="60px">
        <el-form-item label="手机号">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="人数">
          <el-input-number v-model="form.people_count" :min="1" :max="20" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAdd">确定</el-button>
      </template>
    </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getQueues, createQueue, callQueue, seatQueue } from '@/api/order'

const loading = ref(false)
const addVisible = ref(false)
const queues = ref<any[]>([])
const form = reactive({ phone: '', people_count: 2 })

const queueStatusText = (s: number) => ['等待中', '已叫号', '已就座', '已取消'][s] || '未知'
const queueStatusType = (s: number) => ['warning', 'primary', 'success', 'info'][s] || 'info'

const load = async () => {
  loading.value = true
  try {
    queues.value = (await getQueues({})) as any || []
  } finally {
    loading.value = false
  }
}

const showAdd = () => {
  form.phone = ''
  form.people_count = 2
  addVisible.value = true
}

const handleAdd = async () => {
  await createQueue(form)
  ElMessage.success('取号成功')
  addVisible.value = false
  load()
}

const handleCall = async (id: number) => {
  await callQueue(id)
  ElMessage.success('已叫号')
  load()
}

const handleSeat = async (id: number) => {
  await seatQueue(id)
  ElMessage.success('已入座')
  load()
}

onMounted(load)
</script>

<style scoped>
.queue-page {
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
