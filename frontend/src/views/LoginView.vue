<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api.js'
import { homeFor, signedIn } from '../auth.js'

const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  busy.value = true
  error.value = ''
  try {
    const user = await api.login(username.value, password.value)
    signedIn(user)
    router.push(homeFor(user))
  } catch (e) {
    error.value = e.message
    password.value = ''
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form class="card auth-card" @submit.prevent="submit">
    <h1>登入</h1>
    <label class="field">帳號<input v-model="username" autocomplete="username" autocapitalize="none" spellcheck="false" required /></label>
    <label class="field">密碼<input v-model="password" type="password" autocomplete="current-password" required /></label>
    <p v-if="error" class="form-error" role="alert">{{ error }}</p>
    <button class="primary big" :disabled="busy">{{ busy ? '登入中…' : '登入' }}</button>
    <p class="muted">忘記密碼請找店長;店長忘記密碼需在伺服器電腦上重設。</p>
  </form>
</template>
