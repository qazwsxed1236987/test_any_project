<script setup>
import { ref } from 'vue'
import { api } from '../api.js'
import { useLive } from '../live.js'
import { useBusy } from '../ui.js'
import { useNow } from '../useNow.js'
import { minutesSince } from '../format.js'

const items = ref([])
const now = useNow()
const { busy, run } = useBusy()
const { error, refresh } = useLive(['orders'], async () => {
  items.value = await api.kitchen()
})

const columns = [
  { status: 'pending', title: '待製作', actions: [{ to: 'cooking', label: '開始製作' }, { to: 'ready', label: '直接完成' }] },
  { status: 'cooking', title: '製作中', actions: [{ to: 'ready', label: '完成' }] },
  { status: 'ready', title: '可出餐', actions: [{ to: 'served', label: '已出餐' }] },
]
const inColumn = (status) => items.value.filter((i) => i.status === status)

function advance(item, status) {
  run(async () => {
    try {
      await api.setItemStatus(item.orderId, item.id, status)
    } finally {
      await refresh()
    }
  })
}
</script>

<template>
  <div class="page-head">
    <h1>廚房出餐</h1>
    <span class="muted">超過 15 分鐘未完成會以紅框標示</span>
  </div>
  <div v-if="error" class="error-banner">{{ error }}</div>

  <div class="kitchen">
    <section v-for="column in columns" :key="column.status">
      <h2>{{ column.title }}({{ inColumn(column.status).length }})</h2>
      <div v-if="!inColumn(column.status).length" class="empty">目前沒有項目</div>
      <article
        v-for="item in inColumn(column.status)"
        :key="item.id"
        class="ticket"
        :class="{ late: item.status !== 'ready' && minutesSince(item.createdAt, now) >= 15 }"
      >
        <div class="row">
          <span class="badge">{{ item.orderType === 'takeout' ? '外帶' : item.tableName + ' 桌' }}</span>
          <span class="muted">單號 {{ item.orderNumber }}・{{ minutesSince(item.createdAt, now) }} 分鐘</span>
        </div>
        <div class="dish">{{ item.name }} × {{ item.qty }}</div>
        <div v-if="item.note" class="note">{{ item.note }}</div>
        <div class="row">
          <button
            v-for="(action, n) in column.actions"
            :key="action.to"
            :class="{ primary: n === 0 }"
            :disabled="busy"
            @click="advance(item, action.to)"
          >{{ action.label }}</button>
        </div>
      </article>
    </section>
  </div>
</template>
