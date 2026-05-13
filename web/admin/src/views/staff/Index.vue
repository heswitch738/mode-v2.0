<template>
  <div class="staff-page">
    <div class="page-header">
      <h2 class="page-title">员工管理</h2>
      <button v-if="isAdmin" class="btn-primary" @click="openDialog()">添加员工</button>
    </div>

    <div class="tab-buttons">
      <button
        :class="['tab-btn', { active: activeTab === 'users' }]"
        @click="activeTab = 'users'; handleTabChange('users')"
      >员工管理</button>
      <button
        :class="['tab-btn', { active: activeTab === 'attendance' }]"
        @click="activeTab = 'attendance'; handleTabChange('attendance')"
      >考勤管理</button>
    </div>

    <div v-if="activeTab === 'users'" class="table-card">

          <el-table :data="users" stripe v-loading="loading">
            <el-table-column prop="username" label="账号" width="120" />
            <el-table-column prop="real_name" label="姓名" width="100" />
            <el-table-column prop="phone" label="手机号" width="130" />
            <el-table-column label="角色" width="110">
              <template #default="{ row }">
                <el-tag :type="roleTagType(row.role)" size="small">{{ roleLabels[row.role] || row.role }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
                  {{ row.status === 1 ? '启用' : '禁用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="last_login_at" label="最后登录" width="170">
              <template #default="{ row }">{{ formatTime(row.last_login_at) }}</template>
            </el-table-column>
            <el-table-column v-if="isAdmin" label="操作" width="240" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link size="small" @click="openDialog(row)">编辑</el-button>
                <el-button v-if="row.role !== 'admin'" type="success" link size="small" @click="openPermDialog(row)">权限</el-button>
                <el-button type="warning" link size="small" @click="openPasswordDialog(row)">改密</el-button>
                <el-popconfirm
                  v-if="row.role !== 'admin'"
                  title="确定删除该用户?"
                  @confirm="handleDelete(row.id)"
                >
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
      </el-tab-pane>

      <!-- 考勤管理 Tab -->
      <el-tab-pane label="考勤管理" name="attendance">
        <!-- 签到/签退操作 -->
        <el-card class="attendance-action-card">
          <div class="attendance-action">
            <div class="action-info">
              <div class="action-date">{{ todayDate }}</div>
              <div class="action-status">
                <template v-if="!todayRecord">
                  <el-text type="info">今日未签到</el-text>
                </template>
                <template v-else-if="todayRecord.clock_in && !todayRecord.clock_out">
                  <el-text type="success">已签到 {{ formatClockTime(todayRecord.clock_in) }}</el-text>
                  <el-text type="info" style="margin-left: 12px">未签退</el-text>
                </template>
                <template v-else>
                  <el-text type="success">签到 {{ formatClockTime(todayRecord.clock_in) }}</el-text>
                  <el-text type="success" style="margin-left: 12px">签退 {{ formatClockTime(todayRecord.clock_out) }}</el-text>
                </template>
              </div>
            </div>
            <div class="action-buttons">
              <el-button type="primary" @click="handleClockIn" :disabled="!!todayRecord?.clock_in">
                <el-icon><Clock /></el-icon> 签到
              </el-button>
              <el-button type="warning" @click="handleClockOut" :disabled="!todayRecord?.clock_in || !!todayRecord?.clock_out">
                <el-icon><Clock /></el-icon> 签退
              </el-button>
            </div>
          </div>
        </el-card>

        <!-- 月度统计 -->
        <el-card style="margin-top: 16px">
          <template #header>
            <div class="card-header">
              <span>月度考勤统计</span>
              <el-date-picker
                v-model="summaryMonth"
                type="month"
                format="YYYY-MM"
                value-format="YYYY-MM"
                placeholder="选择月份"
                size="small"
                @change="loadSummary"
                style="width: 160px"
              />
            </div>
          </template>

          <el-table :data="summaryData" stripe v-loading="summaryLoading">
            <el-table-column prop="user_name" label="员工" width="120" />
            <el-table-column prop="total" label="出勤天数" width="100" align="center" />
            <el-table-column label="正常" width="80" align="center">
              <template #default="{ row }">
                <el-text type="success">{{ row.normal }}</el-text>
              </template>
            </el-table-column>
            <el-table-column label="迟到" width="80" align="center">
              <template #default="{ row }">
                <el-text type="warning">{{ row.late }}</el-text>
              </template>
            </el-table-column>
            <el-table-column label="早退" width="80" align="center">
              <template #default="{ row }">
                <el-text type="warning">{{ row.early }}</el-text>
              </template>
            </el-table-column>
            <el-table-column label="缺勤" width="80" align="center">
              <template #default="{ row }">
                <el-text type="danger">{{ row.absent }}</el-text>
              </template>
            </el-table-column>
            <el-table-column label="请假" width="80" align="center">
              <template #default="{ row }">
                <el-text type="info">{{ row.leave }}</el-text>
              </template>
            </el-table-column>
          </el-table>
        </el-card>

        <!-- 考勤记录 -->
        <el-card style="margin-top: 16px">
          <template #header>
            <div class="card-header">
              <span>考勤记录</span>
              <div style="display: flex; gap: 8px; align-items: center">
                <el-select v-model="attQuery.user_id" placeholder="选择员工" clearable size="small" style="width: 140px" @change="loadAttendance">
                  <el-option label="全部员工" :value="0" />
                  <el-option v-for="u in users" :key="u.id" :label="u.real_name || u.username" :value="u.id" />
                </el-select>
                <el-date-picker
                  v-model="attDateRange"
                  type="daterange"
                  range-separator="至"
                  start-placeholder="开始日期"
                  end-placeholder="结束日期"
                  format="YYYY-MM-DD"
                  value-format="YYYY-MM-DD"
                  size="small"
                  @change="handleDateRangeChange"
                  style="width: 260px"
                />
              </div>
            </div>
          </template>

          <el-table :data="attendanceList" stripe v-loading="attLoading">
            <el-table-column label="员工" width="120">
              <template #default="{ row }">{{ row.user?.real_name || row.user?.username || '-' }}</template>
            </el-table-column>
            <el-table-column prop="date" label="日期" width="120" />
            <el-table-column label="签到时间" width="120">
              <template #default="{ row }">{{ formatClockTime(row.clock_in) }}</template>
            </el-table-column>
            <el-table-column label="签退时间" width="120">
              <template #default="{ row }">{{ formatClockTime(row.clock_out) }}</template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="attStatusType(row.status)" size="small">{{ attStatusText(row.status) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="remark" label="备注" min-width="150" />
          </el-table>

          <el-pagination
            v-if="attTotal > attPageSize"
            style="margin-top: 16px; justify-content: flex-end"
            :current-page="attPage"
            :page-size="attPageSize"
            :total="attTotal"
            layout="total, prev, pager, next"
            @current-change="handleAttPageChange"
          />
        </el-card>
      </div>
    </div>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑员工' : '添加员工'" width="480px" destroy-on-close>
      <el-form :model="form" :rules="formRules" ref="formRef" label-width="80px">
        <el-form-item label="账号" prop="username">
          <el-input v-model="form.username" :disabled="!!form.id" placeholder="登录用户名" />
        </el-form-item>
        <el-form-item v-if="!form.id" label="密码" prop="password">
          <el-input v-model="form.password" type="password" show-password placeholder="登录密码" />
        </el-form-item>
        <el-form-item label="姓名" prop="real_name">
          <el-input v-model="form.real_name" placeholder="真实姓名" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="form.phone" placeholder="手机号" />
        </el-form-item>
        <el-form-item label="角色" prop="role">
          <el-select v-model="form.role" style="width: 100%">
            <el-option label="超级管理员" value="admin" />
            <el-option label="店长" value="manager" />
            <el-option label="收银员" value="cashier" />
            <el-option label="厨师" value="kitchen" />
            <el-option label="服务员" value="waiter" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </template>
    </el-dialog>

    <!-- 改密弹窗 -->
    <el-dialog v-model="passwordDialogVisible" title="修改密码" width="400px" destroy-on-close>
      <el-form :model="pwdForm" :rules="pwdRules" ref="pwdFormRef" label-width="80px">
        <el-form-item label="用户名">
          <el-input :model-value="pwdForm.username" disabled />
        </el-form-item>
        <el-form-item label="旧密码" prop="old_password">
          <el-input v-model="pwdForm.old_password" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码" prop="new_password">
          <el-input v-model="pwdForm.new_password" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="passwordDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleChangePassword">确认修改</el-button>
      </template>
    </el-dialog>

    <!-- 权限弹窗 -->
    <el-dialog v-model="permDialogVisible" :title="`权限管理 - ${permForm.username} (${permForm.role})`" width="500px" destroy-on-close>
      <el-checkbox-group v-model="permMenus">
        <div style="display: flex; flex-direction: column; gap: 8px">
          <el-checkbox v-for="menu in allMenus" :key="menu.path" :label="menu.path">{{ menu.label }}</el-checkbox>
        </div>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="permDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handlePermSave">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Clock } from '@element-plus/icons-vue'
import { getUsers, createUser, updateUser, deleteUser, changePassword, getPermissions, setPermissions, clockIn, clockOut, getAttendance, getAttendanceSummary } from '@/api/user'
import { getUserInfo, roleLabels, menuPathLabels } from '@/utils/auth'

const isAdmin = computed(() => getUserInfo()?.role === 'admin')
const activeTab = ref('users')

// ========== 员工管理 ==========
const users = ref<any[]>([])
const loading = ref(false)
const page = ref(1)
const pageSize = 20
const total = ref(0)
const dialogVisible = ref(false)
const passwordDialogVisible = ref(false)
const formRef = ref()
const pwdFormRef = ref()

const form = reactive({
  id: 0,
  username: '',
  password: '',
  real_name: '',
  phone: '',
  role: 'waiter',
  status: 1,
})

const formRules = {
  username: [{ required: true, message: '请输入账号', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
  real_name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  role: [{ required: true, message: '请选择角色', trigger: 'change' }],
}

const pwdForm = reactive({
  id: 0,
  username: '',
  old_password: '',
  new_password: '',
})

const pwdRules = {
  old_password: [{ required: true, message: '请输入旧密码', trigger: 'blur' }],
  new_password: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码至少6位', trigger: 'blur' },
  ],
}

const roleTagType = (role: string) => {
  const map: Record<string, string> = {
    admin: 'danger', manager: 'warning', cashier: 'success', kitchen: '', waiter: 'info',
  }
  return map[role] || ''
}

const formatTime = (t: string | null) => {
  if (!t) return '-'
  return t.replace('T', ' ').replace(/\.\d+/, '')
}

const loadUsers = async () => {
  loading.value = true
  try {
    const res: any = await getUsers({ page: page.value, page_size: pageSize })
    users.value = res?.list || []
    total.value = res?.total || 0
  } catch {} finally {
    loading.value = false
  }
}

const handlePageChange = (p: number) => {
  page.value = p
  loadUsers()
}

const openDialog = (row?: any) => {
  if (row) {
    Object.assign(form, {
      id: row.id, username: row.username, password: '',
      real_name: row.real_name, phone: row.phone, role: row.role, status: row.status,
    })
  } else {
    Object.assign(form, {
      id: 0, username: '', password: '', real_name: '', phone: '', role: 'waiter', status: 1,
    })
  }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  await formRef.value?.validate()
  try {
    if (form.id) {
      await updateUser(form.id, {
        real_name: form.real_name, phone: form.phone, role: form.role, status: form.status,
      })
    } else {
      await createUser({
        username: form.username, password: form.password,
        real_name: form.real_name, phone: form.phone, role: form.role,
      })
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    loadUsers()
  } catch {}
}

const handleDelete = async (id: number) => {
  try {
    await deleteUser(id)
    ElMessage.success('已删除')
    loadUsers()
  } catch {}
}

const openPasswordDialog = (row: any) => {
  Object.assign(pwdForm, {
    id: row.id, username: row.username, old_password: '', new_password: '',
  })
  passwordDialogVisible.value = true
}

const handleChangePassword = async () => {
  await pwdFormRef.value?.validate()
  try {
    await changePassword(pwdForm.id, {
      old_password: pwdForm.old_password, new_password: pwdForm.new_password,
    })
    ElMessage.success('密码已修改')
    passwordDialogVisible.value = false
  } catch {}
}

// 权限管理
const permDialogVisible = ref(false)
const permForm = reactive({ id: 0, username: '', role: '' })
const permMenus = ref<string[]>([])
const allMenus = Object.entries(menuPathLabels).map(([path, label]) => ({ path, label }))

const openPermDialog = async (row: any) => {
  permForm.id = row.id
  permForm.username = row.username
  permForm.role = row.role
  try {
    const perms: any = await getPermissions(row.role)
    permMenus.value = perms || []
  } catch {
    permMenus.value = []
  }
  permDialogVisible.value = true
}

const handlePermSave = async () => {
  try {
    await setPermissions(permForm.role, permMenus.value)
    ElMessage.success('权限已更新')
    permDialogVisible.value = false
  } catch {}
}

// ========== 考勤管理 ==========
const todayDate = new Date().toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' }).replace(/\//g, '-')
const todayRecord = ref<any>(null)

const summaryMonth = ref(new Date().toISOString().slice(0, 7))
const summaryData = ref<any[]>([])
const summaryLoading = ref(false)

const attendanceList = ref<any[]>([])
const attLoading = ref(false)
const attPage = ref(1)
const attPageSize = 20
const attTotal = ref(0)
const attDateRange = ref<string[]>([])
const attQuery = reactive({ user_id: 0 })

const formatClockTime = (t: string | null | undefined) => {
  if (!t) return '-'
  const date = new Date(t)
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

const attStatusText = (status: number) => {
  const map: Record<number, string> = { 0: '正常', 1: '迟到', 2: '早退', 3: '缺勤', 4: '请假' }
  return map[status] || '未知'
}

const attStatusType = (status: number) => {
  const map: Record<number, string> = { 0: 'success', 1: 'warning', 2: 'warning', 3: 'danger', 4: 'info' }
  return map[status] || 'info'
}

const loadTodayRecord = async () => {
  try {
    const today = new Date().toISOString().slice(0, 10)
    const res: any = await getAttendance({ start_date: today, end_date: today, page: 1, page_size: 1 })
    const list = res?.list || []
    const userID = getUserInfo()?.user_id
    todayRecord.value = list.find((r: any) => r.user_id === userID) || null
  } catch {
    todayRecord.value = null
  }
}

const handleClockIn = async () => {
  try {
    await clockIn()
    ElMessage.success('签到成功')
    loadTodayRecord()
    loadAttendance()
  } catch {}
}

const handleClockOut = async () => {
  try {
    await clockOut()
    ElMessage.success('签退成功')
    loadTodayRecord()
    loadAttendance()
  } catch {}
}

const loadSummary = async () => {
  summaryLoading.value = true
  try {
    const res: any = await getAttendanceSummary({ month: summaryMonth.value })
    summaryData.value = res || []
  } catch {
    summaryData.value = []
  } finally {
    summaryLoading.value = false
  }
}

const loadAttendance = async () => {
  attLoading.value = true
  try {
    const params: any = { page: attPage.value, page_size: attPageSize }
    if (attQuery.user_id) params.user_id = attQuery.user_id
    if (attDateRange.value?.length === 2) {
      params.start_date = attDateRange.value[0]
      params.end_date = attDateRange.value[1]
    }
    const res: any = await getAttendance(params)
    attendanceList.value = res?.list || []
    attTotal.value = res?.total || 0
  } catch {
    attendanceList.value = []
    attTotal.value = 0
  } finally {
    attLoading.value = false
  }
}

const handleDateRangeChange = () => {
  attPage.value = 1
  loadAttendance()
}

const handleAttPageChange = (p: number) => {
  attPage.value = p
  loadAttendance()
}

const handleTabChange = (tab: string) => {
  if (tab === 'attendance') {
    loadTodayRecord()
    loadSummary()
    loadAttendance()
  }
}

onMounted(() => {
  loadUsers()
})
</script>

<style scoped>
.staff-page {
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

.tab-buttons {
  display: flex;
  background: #fff;
  border-radius: 8px;
  padding: 3px;
  border: 1px solid #e5e6e8;
  margin-bottom: 16px;
  width: fit-content;
}

.tab-btn {
  padding: 5px 16px;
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

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.attendance-action-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
}

.attendance-action-card :deep(.el-card__body) {
  padding: 24px;
}

.attendance-action {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.action-info {
  color: #fff;
}

.action-date {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

.action-status {
  font-size: 14px;
  opacity: 0.9;
}

.action-status .el-text {
  color: rgba(255, 255, 255, 0.9) !important;
}

.action-buttons {
  display: flex;
  gap: 12px;
}
</style>
