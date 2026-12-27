<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api.js'
import { signedIn } from '../auth.js'

const router = useRouter()
const form = reactive({ code: '', username: '', displayName: '', password: '' })
const confirm = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  if (form.password !== confirm.value) {
    error.value = '兩次輸入的密碼不一樣'
    return
  }
  busy.value = true
  error.value = ''
  try {
    signedIn(await api.setup({ ...form }))
    router.push('/')
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form class="card auth-card" @submit.prevent="submit">
    <h1>建立店長帳號</h1>
    <div class="notice">第一次使用:設定代碼顯示在<strong>伺服器電腦的黑色視窗</strong>裡。</div>
    <label class="field">設定代碼<input v-model="form.code" placeholder="XXXX-XXXX" autocomplete="off" autocapitalize="characters" spellcheck="false" required /></label>
    <label class="field">帳號(英文小寫、數字,至少 3 個字)<input v-model="form.username" autocomplete="username" autocapitalize="none" spellcheck="false" required /></label>
    <label class="field">顯示名稱<input v-model="form.displayName" maxlength="20" required /></label>
    <label class="field">密碼(至少 8 個字)<input v-model="form.password" type="password" autocomplete="new-password" minlength="8" required /></label>
    <label class="field">再輸入一次密碼<input v-model="confirm" type="password" autocomplete="new-password" required /></label>
    <p v-if="error" class="form-error" role="alert">{{ error }}</p>
    <button class="primary big" :disabled="busy">{{ busy ? '建立中…' : '建立並登入' }}</button>
  </form>
</template>
