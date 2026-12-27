import { createRouter, createWebHistory } from 'vue-router'
import { auth, homeFor, loadStatus } from './auth.js'
import TablesView from './views/TablesView.vue'
import OrderView from './views/OrderView.vue'
import CheckoutView from './views/CheckoutView.vue'
import KitchenView from './views/KitchenView.vue'
import ReportView from './views/ReportView.vue'
import SettingsView from './views/SettingsView.vue'
import LoginView from './views/LoginView.vue'
import SetupView from './views/SetupView.vue'
import AccountView from './views/AccountView.vue'

// meta.roles 要和後端 router.go 的權限一致;沒寫代表任何登入者都可以。
const floor = ['admin', 'staff']
const admin = ['admin']

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: LoginView },
    { path: '/setup', component: SetupView },
    { path: '/', component: TablesView, meta: { roles: floor } },
    // 新訂單:/order/new?table=3 為內用,沒有 table 參數為外帶
    { path: '/order/new', component: OrderView, meta: { roles: floor } },
    { path: '/order/:orderId(\\d+)', component: OrderView, meta: { roles: floor } },
    { path: '/checkout/:orderId(\\d+)', component: CheckoutView, meta: { roles: floor } },
    { path: '/kitchen', component: KitchenView },
    { path: '/account', component: AccountView },
    { path: '/reports', component: ReportView, meta: { roles: admin } },
    { path: '/settings', component: SettingsView, meta: { roles: admin } },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

// 每次換頁前檢查:需要首次設定?登入了嗎?角色可以看嗎?
router.beforeEach(async (to) => {
  if (!auth.loaded) {
    try {
      await loadStatus()
    } catch {
      return to.path === '/login' ? true : '/login' // 伺服器連不上
    }
  }
  if (auth.setupRequired) return to.path === '/setup' ? true : '/setup'
  if (!auth.user) return to.path === '/login' ? true : '/login'
  if (to.path === '/login' || to.path === '/setup') return homeFor(auth.user)
  if (to.meta.roles && !to.meta.roles.includes(auth.user.role)) return homeFor(auth.user)
  return true
})

export default router
