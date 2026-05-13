const TOKEN_KEY = 'token'
const USER_KEY = 'userInfo'
const PERMISSIONS_KEY = 'rolePermissions'

export interface UserInfo {
  user_id: number
  shop_id: number
  role: string
  real_name: string
  username: string
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token)
}

export function getUserInfo(): UserInfo | null {
  const raw = localStorage.getItem(USER_KEY)
  if (!raw) return null
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

export function setUserInfo(info: UserInfo) {
  localStorage.setItem(USER_KEY, JSON.stringify(info))
}

export function logout() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
  localStorage.removeItem(PERMISSIONS_KEY)
  window.location.href = '/login'
}

// 默认角色菜单权限（后端无配置时的回退值）
const defaultRoleMenus: Record<string, string[]> = {
  admin: ['*'],
  manager: ['/dashboard', '/order', '/menu', '/inventory', '/finance', '/signage', '/kitchen', '/member', '/staff'],
  cashier: ['/dashboard', '/order', '/order/list', '/order/tables', '/order/checkout'],
  kitchen: ['/kitchen', '/order', '/order/list'],
  waiter: ['/menu', '/menu/dishes', '/order', '/order/tables', '/order/list'],
}

// 从 localStorage 读取动态权限
function getRoleMenus(): Record<string, string[]> {
  const raw = localStorage.getItem(PERMISSIONS_KEY)
  if (raw) {
    try {
      const parsed = JSON.parse(raw)
      // 如果后端返回了权限数据，合并 admin 的通配符
      if (parsed && typeof parsed === 'object' && Object.keys(parsed).length > 0) {
        if (!parsed.admin) parsed.admin = ['*']
        return parsed
      }
    } catch {}
  }
  return defaultRoleMenus
}

// 保存权限到 localStorage
export function setRolePermissions(perms: Record<string, string[]>) {
  localStorage.setItem(PERMISSIONS_KEY, JSON.stringify(perms))
}

// 清除权限缓存
export function clearRolePermissions() {
  localStorage.removeItem(PERMISSIONS_KEY)
}

export function hasMenuAccess(path: string): boolean {
  const info = getUserInfo()
  if (!info) return false
  if (info.role === 'admin') return true

  const roleMenus = getRoleMenus()
  const allowed = roleMenus[info.role]
  if (!allowed) return false
  if (allowed.includes('*')) return true

  return allowed.some(p => path === p || path.startsWith(p + '/'))
}

// 角色中文名
export const roleLabels: Record<string, string> = {
  admin: '超级管理员',
  manager: '店长',
  cashier: '收银员',
  kitchen: '厨师',
  waiter: '服务员',
}

// 菜单路径中文名（与侧边栏菜单一致）
export const menuPathLabels: Record<string, string> = {
  '/dashboard': '数据看板',
  '/order/tables': '桌台管理',
  '/kitchen': '厨房显示',
  '/menu/dishes': '点餐管理',
  '/order/list': '订单管理',
  '/order/trace': '订单溯源',
  '/order/checkout': '结账管理',
  '/inventory/stocks': '库存管理',
  '/inventory/stock-logs': '库存流水',
  '/inventory/purchase-orders': '采购管理',
  '/finance/revenue': '营收分析',
  '/finance/expenses': '支出管理',
  '/member': '会员管理',
  '/signage': '营销展板',
  '/staff': '员工管理',
  '/settings': '门店设置',
}
