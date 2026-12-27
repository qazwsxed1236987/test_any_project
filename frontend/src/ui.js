// 全站共用的提示訊息與確認視窗。
import { reactive, ref } from 'vue'

export const toast = reactive({ message: '', type: 'ok' })
let toastTimer

export function notify(message, type = 'ok') {
  toast.message = message
  toast.type = type
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (toast.message = ''), type === 'error' ? 5000 : 2500)
}

export const dialog = ref(null)

export function askConfirm(message, okLabel = '確定') {
  dialog.value?.resolve(false)
  return new Promise((resolve) => {
    dialog.value = { message, okLabel, resolve }
  })
}

export function closeDialog(result) {
  dialog.value?.resolve(result)
  dialog.value = null
}

// useBusy 避免手指連點造成重複送出。
export function useBusy() {
  const busy = ref(false)
  async function run(action) {
    if (busy.value) return
    busy.value = true
    try {
      await action()
    } catch (e) {
      notify(e.message, 'error')
    } finally {
      busy.value = false
    }
  }
  return { busy, run }
}
