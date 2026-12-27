import { onMounted, onUnmounted, ref } from 'vue'

// 定時更新的現在時間,讓「已等待 N 分鐘」自己往上跳。
export function useNow(interval = 30000) {
  const now = ref(Date.now())
  let timer
  onMounted(() => (timer = setInterval(() => (now.value = Date.now()), interval)))
  onUnmounted(() => clearInterval(timer))
  return now
}
