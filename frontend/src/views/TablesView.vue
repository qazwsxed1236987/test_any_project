<script setup>
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api.js'
import { useLive } from '../live.js'
import { askConfirm, useBusy } from '../ui.js'
import { useNow } from '../useNow.js'
import { money, minutesSince, tableStatus } from '../format.js'

const router = useRouter()
const tables = ref([])
const orders = ref([])
const now = useNow()
const { busy, run } = useBusy()

const { error, loading, refresh } = useLive(['tables', 'orders'], async () => {
  ;[tables.value, orders.value] = await Promise.all([api.tables(), api.openOrders()])
})

const zones = computed(() => {
  const groups = new Map()
  for (const table of tables.value) {
    const zone = table.zone || '未分區'
    if (!groups.has(zone)) groups.set(zone, [])
    groups.get(zone).push(table)
  }
  return [...groups]
})
const takeouts = computed(() => orders.value.filter((o) => o.type === 'takeout'))
const stats = computed(() => {
  const free = tables.value.filter((t) => t.status === 'free')
  return {
    free: free.length,
    freeSeats: free.reduce((sum, t) => sum + t.seats, 0),
    occupied: tables.value.filter((t) => t.status === 'occupied').length,
    guests: tables.value.reduce((sum, t) => sum + (t.order?.guests || 0), 0),
  }
})

function setState(table, state) {
  run(async () => {
    await api.setTableState(table.id, state)
    await refresh()
  })
}

async function open(table) {
  if (table.status === 'occupied') {
    router.push(`/order/${table.order.id}`)
  } else if (table.status === 'cleaning') {
    if (await askConfirm(`${table.name} 桌清潔完成,設為空桌?`, '設為空桌')) setState(table, 'free')
  } else {
    router.push(`/order/new?table=${table.id}`)
  }
}
</script>

<template>
  <div class="page-head">
    <div>
      <h1>座位狀態</h1>
      <div class="muted">
        空桌 {{ stats.free }} 桌({{ stats.freeSeats }} 位)・用餐中 {{ stats.occupied }} 桌({{ stats.guests }} 人)
      </div>
    </div>
    <router-link to="/order/new" class="button">＋ 外帶點餐</router-link>
  </div>

  <div v-if="error" class="error-banner">{{ error }}</div>
  <div v-if="loading" class="empty">載入中…</div>

  <section v-for="[zone, list] in zones" :key="zone">
    <h2>{{ zone }}</h2>
    <div class="table-grid">
      <article v-for="table in list" :key="table.id" class="table-card" :class="table.status">
        <button class="table-main" @click="open(table)">
          <span class="row">
            <span class="name">{{ table.name }}</span>
            <span class="badge">{{ tableStatus[table.status] }}</span>
          </span>
          <span class="muted">{{ table.seats }} 人座</span>
          <template v-if="table.order">
            <span>單號 {{ table.order.number }}・{{ table.order.guests }} 人</span>
            <strong>{{ money(table.order.total) }}</strong>
            <span class="muted">
              {{ minutesSince(table.order.createdAt, now) }} 分鐘
              <template v-if="table.order.pendingItems">・{{ table.order.pendingItems }} 項未出餐</template>
            </span>
          </template>
        </button>
        <div v-if="table.status !== 'occupied'" class="table-actions">
          <button v-if="table.status === 'free'" class="small" :disabled="busy" @click="setState(table, 'reserved')">保留</button>
          <button v-if="table.status === 'free'" class="small" :disabled="busy" @click="setState(table, 'cleaning')">清潔</button>
          <button v-else class="small" :disabled="busy" @click="setState(table, 'free')">設為空桌</button>
        </div>
      </article>
    </div>
  </section>

  <section v-if="takeouts.length">
    <h2>未結帳外帶</h2>
    <div class="table-grid">
      <article v-for="order in takeouts" :key="order.id" class="table-card occupied">
        <button class="table-main" @click="router.push(`/order/${order.id}`)">
          <span class="name">外帶 {{ order.number }}</span>
          <strong>{{ money(order.total) }}</strong>
          <span class="muted">{{ minutesSince(order.createdAt, now) }} 分鐘</span>
          <span v-if="order.note" class="muted">{{ order.note }}</span>
        </button>
      </article>
    </div>
  </section>
</template>
