<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api.js'
import { auth, roleName } from '../auth.js'
import { notify, useBusy } from '../ui.js'

const users = ref([])
const editing = ref(null)
const error = ref('')
const { busy, run } = useBusy()

async function load() {
  try {
    users.value = await api.users()
    error.value = ''
  } catch (e) {
    error.value = e.message
  }
}
onMounted(load)

const newUser = () => ({ id: 0, username: '', displayName: '', role: 'staff', active: true, password: '' })
const edit = (u) => (editing.value = { id: u.id, username: u.username, displayName: u.displayName, role: u.role, active: u.active, password: '' })

function save() {
  run(async () => {
    await api.saveUser({ ...editing.value })
    editing.value = null
    notify('帳號已儲存')
    await load()
  })
}
</script>

<template>
  <section class="card table-scroll">
    <div class="page-head">
      <h1>帳號管理</h1>
      <button class="primary" @click="editing = newUser()">＋ 新增帳號</button>
    </div>
    <p class="muted">店長:全部功能。外場:座位、點餐、結帳、廚房。廚房:只看廚房畫面。</p>
    <div v-if="error" class="error-banner">{{ error }}</div>
    <table>
      <thead><tr><th>帳號</th><th>名稱</th><th>角色</th><th>狀態</th><th></th></tr></thead>
      <tbody>
        <tr v-for="u in users" :key="u.id">
          <td>{{ u.username }}</td><td>{{ u.displayName }}</td><td>{{ roleName[u.role] }}</td>
          <td><span class="badge" :class="u.active ? 'ready' : 'cancelled'">{{ u.active ? '啟用' : '停用' }}</span></td>
          <td><button class="small" @click="edit(u)">編輯</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <div v-if="editing" class="overlay" @click.self="editing = null">
    <form class="modal" @submit.prevent="save">
      <h2>{{ editing.id ? '編輯帳號' : '新增帳號' }}</h2>
      <label class="field">帳號<input v-model="editing.username" :disabled="!!editing.id" autocomplete="off" autocapitalize="none" spellcheck="false" required /></label>
      <label class="field">顯示名稱<input v-model="editing.displayName" maxlength="20" required /></label>
      <label class="field">角色
        <select v-model="editing.role" :disabled="editing.id === auth.user?.id">
          <option v-for="(label, key) in roleName" :key="key" :value="key">{{ label }}</option>
        </select>
      </label>
      <label v-if="editing.id !== auth.user?.id" class="field">
        {{ editing.id ? '重設密碼(留空表示不修改)' : '密碼(至少 8 個字)' }}
        <input v-model="editing.password" type="password" autocomplete="new-password" minlength="8" :required="!editing.id" />
      </label>
      <label class="row" style="margin-bottom: 14px">
        <input v-model="editing.active" type="checkbox" :disabled="editing.id === auth.user?.id" />啟用
      </label>
      <div class="actions">
        <button type="button" @click="editing = null">返回</button>
        <button class="primary" :disabled="busy">儲存</button>
      </div>
    </form>
  </div>
</template>
