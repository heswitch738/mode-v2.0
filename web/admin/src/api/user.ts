import request from '@/utils/request'

// 获取验证码
export function getCaptcha() {
  return request.get('/user/captcha')
}

// 登录
export function login(data: { username: string; password: string; captcha_id: string; captcha_code: string }) {
  return request.post('/user/login', data)
}

// 注册
export function register(data: { username: string; password: string; real_name?: string; phone?: string; captcha_id: string; captcha_code: string }) {
  return request.post('/user/register', data)
}

// 当前用户信息
export function getProfile() {
  return request.get('/user/profile')
}

// 用户列表
export function getUsers(params?: { page?: number; page_size?: number }) {
  return request.get('/user/users', { params })
}

// 创建用户
export function createUser(data: { username: string; password: string; real_name?: string; phone?: string; role?: string }) {
  return request.post('/user/users', data)
}

// 更新用户
export function updateUser(id: number, data: any) {
  return request.put(`/user/users/${id}`, data)
}

// 删除用户
export function deleteUser(id: number) {
  return request.delete(`/user/users/${id}`)
}

// 修改密码
export function changePassword(id: number, data: { old_password: string; new_password: string }) {
  return request.put(`/user/users/${id}/password`, data)
}

// 获取所有角色权限
export function getAllPermissions() {
  return request.get('/user/permissions')
}

// 获取某角色权限
export function getPermissions(role: string) {
  return request.get(`/user/permissions/${role}`)
}

// 设置某角色权限
export function setPermissions(role: string, menuPaths: string[]) {
  return request.put(`/user/permissions/${role}`, { menu_paths: menuPaths })
}

// ========== 考勤管理 ==========

// 签到
export function clockIn() {
  return request.post('/user/attendance/clock-in')
}

// 签退
export function clockOut() {
  return request.post('/user/attendance/clock-out')
}

// 考勤记录
export function getAttendance(params?: { user_id?: number; start_date?: string; end_date?: string; page?: number; page_size?: number }) {
  return request.get('/user/attendance', { params })
}

// 考勤统计
export function getAttendanceSummary(params?: { month?: string }) {
  return request.get('/user/attendance/summary', { params })
}
