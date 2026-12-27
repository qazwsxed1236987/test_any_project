// 即時更新:接收後端的 Server-Sent Events,資料一變就重新抓取。
import { onMounted, onUnmounted, ref } from 'vue'
import { api } from './api.js'

export const connected = ref(false)
const listeners = new Set()
let source = null
let retryTimer

function emit(topic) {
  listeners.forEach((listener) => listener(topic))
}

export function startLive() {
  stopLive()
  source = new EventSource('/api/events')
  source.onopen = () => {
    connected.value = true
    emit('refresh') // 斷線期間可能漏掉事件,重連後全部重抓
  }
  source.onmessage = (event) => emit(event.data)
  source.onerror = () => {
    connected.value = false
    // 一般斷線瀏覽器會自動重連;若連線被判定為關閉則自己重建
    if (source?.readyState === EventSource.CLOSED) {
      retryTimer = setTimeout(async () => {
        // 可能是登入過期:問一次狀態,過期的話 api 會帶回登入畫面
        const status = await api.authStatus().catch(() => null)
        if (status && !status.user) api.tables().catch(() => {})
        else startLive()
      }, 3000)
    }
  }
}

export function stopLive() {
  clearTimeout(retryTimer)
  source?.close()
  source = null
  connected.value = false
}

// 平板從休眠喚醒時更新畫面
document.addEventListener('visibilitychange', () => {
  if (!document.hidden) emit('refresh')
})

// useLive 在畫面開啟時載入資料,並在相關事件發生時重新載入。
export function useLive(topics, load) {
  const error = ref('')
  const loading = ref(true)
  let running = false
  let again = false

  async function refresh() {
    // 同一時間只跑一個請求;期間又收到事件就在結束後再跑一次,
    // 避免舊回應比新回應晚到而蓋掉畫面。
    if (running) {
      again = true
      return
    }
    running = true
    do {
      again = false
      try {
        await load()
        error.value = ''
      } catch (e) {
        error.value = e.message
      }
    } while (again)
    running = false
    loading.value = false
  }

  const listener = (topic) => {
    if (topic === 'refresh' || topics.includes(topic)) refresh()
  }
  onMounted(() => {
    listeners.add(listener)
    refresh()
  })
  onUnmounted(() => listeners.delete(listener))

  return { error, loading, refresh }
}
