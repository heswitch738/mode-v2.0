<template>
  <div class="member-page">
    <div class="page-header">
      <h2 class="page-title">会员管理</h2>
      <button class="btn-primary" @click="openDialog()">添加会员</button>
    </div>

    <!-- 顶部统计 -->
    <div class="stat-grid">
      <div class="stat-card">
        <div class="stat-icon" style="background: #ecf5ff"><span style="color: #409eff">总</span></div>
        <div class="stat-info">
          <div class="stat-value">{{ total }}</div>
          <div class="stat-label">会员总数</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: #f4f4f5"><span style="color: #909399">普</span></div>
        <div class="stat-info">
          <div class="stat-value">{{ levelCounts[1] || 0 }}</div>
          <div class="stat-label">普通会员</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: #fdf6ec"><span style="color: #e6a23c">金</span></div>
        <div class="stat-info">
          <div class="stat-value">{{ levelCounts[3] || 0 }}</div>
          <div class="stat-label">黄金会员</div>
        </div>
      </div>
      <div class="stat-card">
        <div class="stat-icon" style="background: #fef0f0"><span style="color: #f56c6c">钻</span></div>
        <div class="stat-info">
          <div class="stat-value">{{ levelCounts[4] || 0 }}</div>
          <div class="stat-label">钻石会员</div>
        </div>
      </div>
    </div>

    <!-- 规则设置（可折叠） -->
    <el-collapse v-model="activeRules" class="rules-collapse">
      <el-collapse-item name="points">
        <template #title>
          <span class="rule-title">积分规则</span>
          <span class="rule-desc">消费1元 = N积分，按会员等级递增</span>
        </template>
        <div class="rule-body">
          <el-row :gutter="16">
            <el-col :span="6" v-for="item in pointsRuleList" :key="item.key">
              <div class="rule-item">
                <div class="rule-item-label">{{ item.label }}</div>
                <el-input-number v-model="pointsRule[item.key]" :min="0" :max="100" :precision="1" size="small" style="width: 100%" />
              </div>
            </el-col>
          </el-row>
          <div style="text-align: right; margin-top: 12px">
            <el-button type="primary" size="small" @click="savePointsRule">保存积分规则</el-button>
          </div>
        </div>
      </el-collapse-item>
      <el-collapse-item name="promotion">
        <template #title>
          <span class="rule-title">晋级规则</span>
          <span class="rule-desc">满足任一条件即可自动晋级</span>
        </template>
        <div class="rule-body">
          <el-table :data="promotionTable" border size="small">
            <el-table-column prop="from" label="当前等级" width="100" align="center" />
            <el-table-column label="晋级目标" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="levelTagType(row.toLevel)" size="small">{{ row.to }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="累计消费 ≥">
              <template #default="{ row }">
                <el-input-number v-model="promotionRule[row.key].spending" :min="0" :step="100" size="small" style="width: 100%" />
              </template>
            </el-table-column>
            <el-table-column label="累计积分 ≥">
              <template #default="{ row }">
                <el-input-number v-model="promotionRule[row.key].points" :min="0" :step="100" size="small" style="width: 100%" />
              </template>
            </el-table-column>
          </el-table>
          <div style="text-align: right; margin-top: 12px">
            <el-button type="primary" size="small" @click="savePromotionRule">保存晋级规则</el-button>
          </div>
        </div>
      </el-collapse-item>
    </el-collapse>

    <!-- 会员列表 -->
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>会员列表</span>
          <div style="display: flex; gap: 8px; align-items: center">
            <el-input v-model="query.keyword" placeholder="搜索姓名/手机号" clearable prefix-icon="Search" @clear="load" @keyup.enter="load" style="width: 200px" size="small" />
            <el-select v-model="query.level" @change="load" style="width: 120px" size="small">
              <el-option label="全部等级" value="" />
              <el-option label="普通" value="1" />
              <el-option label="白银" value="2" />
              <el-option label="黄金" value="3" />
              <el-option label="钻石" value="4" />
            </el-select>
            <el-button type="primary" size="small" @click="openDialog()">
              <el-icon><Plus /></el-icon> 添加会员
            </el-button>
          </div>
        </div>
      </template>

      <el-table :data="members" stripe v-loading="loading" style="width: 100%">
        <el-table-column label="会员" min-width="160">
          <template #default="{ row }">
            <div class="member-cell">
              <div class="avatar" :style="{ background: levelColor(row.level) }">{{ row.name?.charAt(0) }}</div>
              <div>
                <div class="member-name">{{ row.name }}</div>
                <div class="member-phone">{{ row.phone }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="等级" width="100">
          <template #default="{ row }">
            <el-tag :type="levelTagType(row.level)" size="small" effect="plain">{{ levelText(row.level) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="points" label="积分" width="80" />
        <el-table-column label="余额" width="100">
          <template #default="{ row }">
            <span class="money">¥{{ row.balance?.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="累计消费" width="110">
          <template #default="{ row }">
            <span class="money">¥{{ row.total_spent?.toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="visit_count" label="到店" width="60" align="center" />
        <el-table-column label="状态" width="70">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small" effect="plain">
              {{ row.status === 1 ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openDialog(row)">编辑</el-button>
            <el-button type="success" link size="small" @click="openRecharge(row)">充值</el-button>
            <el-button type="warning" link size="small" @click="openPoints(row)">积分</el-button>
            <el-popconfirm title="确定删除该会员?" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button type="danger" link size="small">删除</el-button>
              </template>
            </el-popconfirm>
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
        @current-change="handlePageChange"
      />
    </el-card>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑会员' : '添加会员'" width="500px" destroy-on-close>
      <el-form :model="form" :rules="formRules" ref="formRef" label-width="80px">
        <el-form-item label="姓名" prop="name">
          <el-input v-model="form.name" placeholder="会员姓名" />
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="form.phone" placeholder="手机号" />
        </el-form-item>
        <el-form-item label="性别">
          <el-radio-group v-model="form.gender">
            <el-radio :value="0">未知</el-radio>
            <el-radio :value="1">男</el-radio>
            <el-radio :value="2">女</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="生日">
          <el-date-picker v-model="form.birthday" type="date" value-format="YYYY-MM-DD" placeholder="选择生日" style="width: 100%" />
        </el-form-item>
        <el-form-item label="等级">
          <el-select v-model="form.level" style="width: 100%">
            <el-option label="普通" :value="1" />
            <el-option label="白银" :value="2" />
            <el-option label="黄金" :value="3" />
            <el-option label="钻石" :value="4" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 充值弹窗 -->
    <el-dialog v-model="rechargeVisible" title="会员充值" width="400px" destroy-on-close>
      <el-form :model="rechargeForm" label-width="80px">
        <el-form-item label="会员">
          <span>{{ rechargeForm.name }} ({{ rechargeForm.phone }})</span>
        </el-form-item>
        <el-form-item label="当前余额">
          <span class="money" style="font-size: 16px">¥{{ rechargeForm.balance?.toFixed(2) }}</span>
        </el-form-item>
        <el-form-item label="充值金额">
          <el-input-number v-model="rechargeForm.amount" :min="1" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="rechargeForm.remark" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rechargeVisible = false">取消</el-button>
        <el-button type="primary" @click="handleRecharge">确认充值</el-button>
      </template>
    </el-dialog>

    <!-- 积分弹窗 -->
    <el-dialog v-model="pointsVisible" title="调整积分" width="400px" destroy-on-close>
      <el-form :model="pointsForm" label-width="80px">
        <el-form-item label="会员">
          <span>{{ pointsForm.name }} ({{ pointsForm.phone }})</span>
        </el-form-item>
        <el-form-item label="当前积分">
          <span style="font-size: 16px; font-weight: 600; color: #e6a23c">{{ pointsForm.currentPoints }}</span>
        </el-form-item>
        <el-form-item label="增加积分">
          <el-input-number v-model="pointsForm.points" :min="1" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pointsVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAddPoints">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { getMembers, createMember, updateMember, deleteMember, rechargeMember, addPoints } from '@/api/member'
import { getSetting, saveSetting } from '@/api/settings'

const members = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const dialogVisible = ref(false)
const rechargeVisible = ref(false)
const pointsVisible = ref(false)
const formRef = ref()
const activeRules = ref<string[]>([])

const query = reactive({ keyword: '', level: '' })

const pointsRule = reactive({ level1: 1, level2: 2, level3: 3, level4: 5 })
const pointsRuleList = [
  { key: 'level1' as const, label: '普通' },
  { key: 'level2' as const, label: '白银' },
  { key: 'level3' as const, label: '黄金' },
  { key: 'level4' as const, label: '钻石' },
]

const promotionRule = reactive({
  to2: { spending: 2000, points: 2000 },
  to3: { spending: 5000, points: 5000 },
  to4: { spending: 15000, points: 15000 },
})
const promotionTable = [
  { from: '普通', to: '白银', toLevel: 2, key: 'to2' },
  { from: '白银', to: '黄金', toLevel: 3, key: 'to3' },
  { from: '黄金', to: '钻石', toLevel: 4, key: 'to4' },
]

const form = reactive({ id: 0, name: '', phone: '', gender: 0, birthday: '', level: 1, remark: '' })
const formRules = {
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  phone: [{ required: true, message: '请输入手机号', trigger: 'blur' }],
}
const rechargeForm = reactive({ id: 0, name: '', phone: '', balance: 0, amount: 100, remark: '' })
const pointsForm = reactive({ id: 0, name: '', phone: '', currentPoints: 0, points: 100 })

const genderText = (g: number) => ({ 0: '未知', 1: '男', 2: '女' }[g] || '未知')
const levelText = (l: number) => ({ 1: '普通', 2: '白银', 3: '黄金', 4: '钻石' }[l] || '普通')
const levelTagType = (l: number) => ({ 1: 'info', 2: '', 3: 'warning', 4: 'danger' }[l] || 'info')
const levelColor = (l: number) => ({ 1: '#909399', 2: '#409eff', 3: '#e6a23c', 4: '#f56c6c' }[l] || '#909399')

const levelCounts = computed(() => {
  const counts: Record<number, number> = {}
  for (const m of members.value) counts[m.level] = (counts[m.level] || 0) + 1
  return counts
})

const loadPointsRule = async () => {
  try { const rule: any = await getSetting('pointsRule'); if (rule) Object.assign(pointsRule, rule) } catch {}
}
const savePointsRule = async () => {
  try { await saveSetting('pointsRule', { ...pointsRule }); ElMessage.success('积分规则已保存') } catch {}
}
const loadPromotionRule = async () => {
  try {
    const rule: any = await getSetting('promotionRule')
    if (rule) { if (rule.to2) Object.assign(promotionRule.to2, rule.to2); if (rule.to3) Object.assign(promotionRule.to3, rule.to3); if (rule.to4) Object.assign(promotionRule.to4, rule.to4) }
  } catch {}
}
const savePromotionRule = async () => {
  try { await saveSetting('promotionRule', { ...promotionRule }); ElMessage.success('晋级规则已保存') } catch {}
}

const load = async () => {
  loading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize }
    if (query.keyword) params.keyword = query.keyword
    if (query.level !== '') params.level = Number(query.level)
    const res: any = await getMembers(params)
    members.value = res?.list || []
    total.value = res?.total || 0
  } catch {} finally { loading.value = false }
}

const handlePageChange = (p: number) => { page.value = p; load() }

const openDialog = (row?: any) => {
  if (row) {
    Object.assign(form, { id: row.id, name: row.name, phone: row.phone, gender: row.gender, birthday: row.birthday, level: row.level, remark: row.remark })
  } else {
    Object.assign(form, { id: 0, name: '', phone: '', gender: 0, birthday: '', level: 1, remark: '' })
  }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  await formRef.value?.validate()
  try {
    if (form.id) {
      await updateMember(form.id, { name: form.name, phone: form.phone, gender: form.gender, birthday: form.birthday, level: form.level, remark: form.remark })
    } else {
      await createMember({ name: form.name, phone: form.phone, gender: form.gender, birthday: form.birthday, level: form.level, remark: form.remark })
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    load()
  } catch {}
}

const handleDelete = async (id: number) => {
  try { await deleteMember(id); ElMessage.success('已删除'); load() } catch {}
}

const openRecharge = (row: any) => {
  Object.assign(rechargeForm, { id: row.id, name: row.name, phone: row.phone, balance: row.balance, amount: 100, remark: '' })
  rechargeVisible.value = true
}
const handleRecharge = async () => {
  try { await rechargeMember(rechargeForm.id, { amount: rechargeForm.amount, remark: rechargeForm.remark }); ElMessage.success('充值成功'); rechargeVisible.value = false; load() } catch {}
}

const openPoints = (row: any) => {
  Object.assign(pointsForm, { id: row.id, name: row.name, phone: row.phone, currentPoints: row.points, points: 100 })
  pointsVisible.value = true
}
const handleAddPoints = async () => {
  try { await addPoints(pointsForm.id, { points: pointsForm.points }); ElMessage.success('积分已增加'); pointsVisible.value = false; load() } catch {}
}

onMounted(() => { load(); loadPointsRule(); loadPromotionRule() })
</script>

<style scoped>
.member-page {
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

.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 16px;
}

.stat-card {
  background: #fff;
  border-radius: 12px;
  border: 1.5px solid #e5e6e8;
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  font-weight: bold;
  flex-shrink: 0;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #1f2329;
}

.stat-label {
  font-size: 13px;
  color: #8f959e;
  margin-top: 4px;
}

.rules-collapse {
  margin-bottom: 16px;
}

.rules-collapse :deep(.el-collapse-item__header) {
  padding: 0 16px;
  background: #fff;
  border-radius: 8px;
}

.rule-title {
  font-weight: 600;
  font-size: 14px;
  margin-right: 12px;
}

.rule-desc {
  font-size: 12px;
  color: #8f959e;
}

.rule-body {
  padding: 16px;
}

.rule-item {
  text-align: center;
}

.rule-item-label {
  margin-bottom: 8px;
  font-size: 13px;
  color: #646a73;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.member-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 14px;
  font-weight: 600;
  flex-shrink: 0;
}

.member-name {
  font-size: 14px;
  font-weight: 500;
  color: #1f2329;
}

.member-phone {
  font-size: 12px;
  color: #8f959e;
}

.money {
  color: #e8850c;
  font-weight: 500;
}
</style>
