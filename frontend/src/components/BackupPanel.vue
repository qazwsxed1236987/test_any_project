<script setup>
import { onMounted, ref } from 'vue'
import { api } from '../api.js'
import { notify, useBusy } from '../ui.js'

const status = ref(null)
const error = ref('')
const { busy, run } = useBusy()

async function load() {
  try {
    status.value = await api.backups()
    error.value = ''
  } catch (e) {
    error.value = e.message
  }
}
onMounted(load)

function backupNow() {
  run(async () => {
    try {
      await api.runBackup()
      notify('備份完成')
    } finally {
      await load()
    }
  })
}

const time = (t) => new Date(t).toLocaleString('zh-TW', { timeZone: 'Asia/Taipei', hour12: false })
const size = (n) => (n < 1024 * 1024 ? `${Math.ceil(n / 1024)} KB` : `${(n / 1024 / 1024).toFixed(1)} MB`)
</script>

<template>
  <section class="card table-scroll">
    <div class="page-head">
      <h1>加密備份</h1>
      <button class="primary" :disabled="busy || !status" @click="backupNow">{{ busy ? '備份中…' : '立即備份' }}</button>
    </div>
    <div v-if="error" class="error-banner">{{ error }}</div>

    <template v-if="status">
      <div v-if="status.lastError" class="error-banner">最近一次備份失敗:{{ status.lastError }}</div>
      <div class="notice">
        備份用金鑰加密。請把金鑰檔<strong>另外複製一份</strong>到安全的地方(不要和備份放一起)。
        金鑰遺失就無法還原。
        <div class="path">{{ status.keyPath }}</div>
      </div>
      <p>
        {{ status.intervalHours ? `每 ${status.intervalHours} 小時自動備份,系統正常關閉時也會備份。` : '自動備份目前停用。' }}
        <br />備份資料夾:<span class="path">{{ status.dir }}</span>
      </p>
      <p class="muted">還原需先停止系統,在伺服器電腦上執行 restore.ps1(見文件)。</p>

      <div v-if="!status.files.length" class="empty">還沒有任何備份</div>
      <table v-else>
        <thead><tr><th>時間</th><th>檔名</th><th class="num">大小</th></tr></thead>
        <tbody>
          <tr v-for="f in status.files" :key="f.name">
            <td>{{ time(f.createdAt) }}</td><td class="path">{{ f.name }}</td><td class="num">{{ size(f.size) }}</td>
          </tr>
        </tbody>
      </table>
    </template>
  </section>
</template>
