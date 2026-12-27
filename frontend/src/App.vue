<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from './api.js'
import { auth, roleName } from './auth.js'
import { connected } from './live.js'
import { toast, dialog, closeDialog, askConfirm, useBusy } from './ui.js'

const route = useRoute()
const router = useRouter()
const { busy, run } = useBusy()
// 內用開單網址是 /order/new?table=3,和外帶同一路徑,要看有沒有 table 參數
const isActive = (to) => route.path === to && !route.query.table

const allLinks = [
  { to: '/', label: '座位', roles: ['admin', 'staff'] },
  { to: '/order/new', label: '外帶', roles: ['admin', 'staff'] },
  { to: '/kitchen', label: '廚房', roles: ['admin', 'staff', 'kitchen'] },
  { to: '/reports', label: '報表', roles: ['admin'] },
  { to: '/settings', label: '管理', roles: ['admin'] },
]
const links = computed(() => allLinks.filter((l) => l.roles.includes(auth.user?.role)))

async function logout() {
  if (!(await askConfirm(`${auth.user.displayName},確定要登出?`, '登出'))) return
  run(async () => {
    await api.logout()
    auth.user = null
    router.push('/login')
  })
}
</script>

<template>
  <header class="topbar">
    <strong class="brand">小吃店</strong>
    <nav>
      <router-link v-for="link in links" :key="link.to" :to="link.to" :class="{ active: isActive(link.to) }">{{ link.label }}</router-link>
    </nav>
    <template v-if="auth.user">
      <span class="conn" :class="{ off: !connected }">{{ connected ? '● 已連線' : '○ 連線中…' }}</span>
      <router-link to="/account" class="who">{{ auth.user.displayName }}<small>{{ roleName[auth.user.role] }}</small></router-link>
      <button class="small logout" :disabled="busy" @click="logout">登出</button>
    </template>
  </header>

  <main>
    <!-- key 讓網址改變時重新建立畫面,避免殘留上一張訂單的狀態 -->
    <router-view v-slot="{ Component, route }">
      <component :is="Component" :key="route.fullPath" />
    </router-view>
  </main>

  <div v-if="toast.message" class="toast" :class="toast.type" role="status">{{ toast.message }}</div>

  <div v-if="dialog" class="overlay" @click.self="closeDialog(false)">
    <div class="modal" role="alertdialog">
      <p class="modal-message">{{ dialog.message }}</p>
      <div class="actions">
        <button @click="closeDialog(false)">返回</button>
        <button class="primary" @click="closeDialog(true)">{{ dialog.okLabel }}</button>
      </div>
    </div>
  </div>
</template>
