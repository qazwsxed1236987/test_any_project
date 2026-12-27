// 登入狀態。真正的權限檢查在後端;前端只是依角色決定顯示什麼。
import { reactive } from 'vue'
import { api } from './api.js'

export const auth = reactive({ user: null, setupRequired: false, loaded: false })

export const roleName = { admin: '店長', staff: '外場', kitchen: '廚房' }
export const homeFor = (user) => (user.role === 'kitchen' ? '/kitchen' : '/')

export async function loadStatus() {
  const status = await api.authStatus()
  auth.user = status.user
  auth.setupRequired = status.setupRequired
  auth.loaded = true
}

export function signedIn(user) {
  auth.user = user
  auth.setupRequired = false
  auth.loaded = true
}
