import { createApp, watch } from 'vue'
import App from './App.vue'
import router from './router.js'
import { auth } from './auth.js'
import { setUnauthorizedHandler } from './api.js'
import { startLive, stopLive } from './live.js'
import './style.css'

setUnauthorizedHandler(() => {
  if (!auth.user) return
  auth.user = null
  router.push('/login')
})

// 登入後才建立即時連線,登出就關閉。
watch(
  () => auth.user?.id,
  (id) => (id ? startLive() : stopLive()),
)

createApp(App).use(router).mount('#app')
