<script setup>
import { ref } from 'vue'
import { api } from '../api.js'
import { auth, roleName } from '../auth.js'
import { notify } from '../ui.js'

const current = ref('')
const next = ref('')
const confirm = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  if (next.value !== confirm.value) {
    error.value = '兩次輸入的新密碼不一樣'
    return
  }
  busy.value = true
  error.value = ''
  try {
    await api.changePassword(current.value, next.value)
    current.value = next.value = confirm.value = ''
    notify('密碼已更新,其他裝置需重新登入')
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form v-if="auth.user" class="card auth-card" @submit.prevent="submit">
    <h1>我的帳號</h1>
    <p>{{ auth.user.displayName }}({{ auth.user.username }})・{{ roleName[auth.user.role] }}</p>
    <h2>修改密碼</h2>
    <label class="field">目前密碼<input v-model="current" type="password" autocomplete="current-password" required /></label>
    <label class="field">新密碼(至少 8 個字)<input v-model="next" type="password" autocomplete="new-password" minlength="8" required /></label>
    <label class="field">再輸入一次新密碼<input v-model="confirm" type="password" autocomplete="new-password" required /></label>
    <p v-if="error" class="form-error" role="alert">{{ error }}</p>
    <button class="primary big" :disabled="busy">更新密碼</button>
  </form>
</template>
