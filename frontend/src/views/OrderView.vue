<script setup>
import { computed, ref } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { api } from '../api.js'
import { auth } from '../auth.js'
import { useLive } from '../live.js'
import { askConfirm, notify, useBusy } from '../ui.js'
import { countChars, itemStatus, money } from '../format.js'
import NoteInput from '../components/NoteInput.vue'

const route = useRoute()
const router = useRouter()
const orderId = Number(route.params.orderId) || null
const tableId = Number(route.query.table) || null

const menu = ref({ categories: [], items: [], maxNoteLength: 0 })
const tables = ref([])
const order = ref(null)
const category = ref(null)
const cart = ref([])
const guests = ref(1)
const orderNote = ref('')
const movingTable = ref(false)
const { busy, run } = useBusy()

const noteChips = ['去蔥', '不要香菜', '少油', '加辣', '少冰', '去冰']

const { error, loading, refresh } = useLive(['menu', 'orders', 'tables'], async () => {
  const [menuData, tableData, orderData] = await Promise.all([
    api.menu(),
    api.tables(),
    orderId ? api.order(orderId) : null,
  ])
  menu.value = menuData
  tables.value = tableData
  order.value = orderData
  category.value ??= menuData.categories[0]?.id ?? null
  // 要開新單的桌子已經有訂單(例如另一台平板剛送出):改開那張訂單加點
  if (!orderId && tableId && !busy.value && cart.value.length === 0) {
    const occupied = tableData.find((t) => t.id === tableId)?.order
    if (occupied) router.replace(`/order/${occupied.id}`)
  }
})

const table = computed(() => tables.value.find((t) => t.id === (order.value?.tableId ?? tableId)))
const isTakeout = computed(() => (order.value ? order.value.type === 'takeout' : !tableId))
const editable = computed(() => !orderId || order.value?.status === 'open')
const title = computed(() => {
  const place = isTakeout.value ? '外帶' : `${table.value?.name ?? ''} 桌`
  return order.value ? `${place}・單號 ${order.value.number}` : `${place}・新訂單`
})
const visibleItems = computed(() => menu.value.items.filter((i) => i.categoryId === category.value))
const freeTables = computed(() => tables.value.filter((t) => t.status === 'free'))
const cartTotal = computed(() => cart.value.reduce((sum, l) => sum + l.price * l.qty, 0))
const countInCart = (id) => cart.value.filter((l) => l.menuItemId === id).reduce((s, l) => s + l.qty, 0)

function add(item) {
  // 同一品項且尚未備註的才合併數量
  const line = cart.value.find((l) => l.menuItemId === item.id && !l.note)
  if (line) line.qty = Math.min(99, line.qty + 1)
  else cart.value.push({ key: crypto.getRandomValues(new Uint32Array(1))[0], menuItemId: item.id, name: item.name, price: item.price, qty: 1, note: '', editing: false })
}

function changeQty(line, delta) {
  line.qty = Math.min(99, line.qty + delta)
  if (line.qty <= 0) cart.value = cart.value.filter((l) => l !== line)
}

function addChip(line, chip) {
  const parts = line.note ? line.note.split('、') : []
  if (parts.includes(chip)) {
    line.note = parts.filter((p) => p !== chip).join('、')
    return
  }
  const note = [...parts, chip].join('、')
  const max = menu.value.maxNoteLength
  if (countChars(note) > max) notify(`備註最多 ${max} 個字,放不下「${chip}」,請先刪掉一些字`, 'error')
  else line.note = note
}

function submit() {
  run(async () => {
    const items = cart.value.map(({ menuItemId, qty, note }) => ({ menuItemId, qty, note }))
    if (orderId) {
      await api.addItems(orderId, items)
      cart.value = []
      notify('已加點,送往廚房')
      await refresh()
    } else {
      const created = await api.createOrder({
        type: isTakeout.value ? 'takeout' : 'dine_in',
        tableId: isTakeout.value ? null : tableId,
        guests: isTakeout.value ? 0 : guests.value,
        note: orderNote.value,
        items,
      })
      cart.value = []
      notify(`單號 ${created.number} 已送出`)
      router.replace(`/order/${created.id}`)
    }
  })
}

async function cancelItem(item) {
  if (!(await askConfirm(`取消「${item.name} × ${item.qty}」?`, '取消餐點'))) return
  run(async () => {
    await api.setItemStatus(orderId, item.id, 'cancelled')
    await refresh()
  })
}

async function cancelOrder() {
  if (!(await askConfirm(`取消整張訂單 ${order.value.number}?\n取消後無法復原。`, '取消訂單'))) return
  run(async () => {
    await api.cancelOrder(orderId)
    cart.value = []
    notify('訂單已取消')
    router.push('/')
  })
}

function moveTo(target) {
  run(async () => {
    await api.moveTable(orderId, target.id)
    movingTable.value = false
    notify(`已換到 ${target.name} 桌`)
    await refresh()
  })
}

onBeforeRouteLeave(async () => {
  // 已登出(或登入過期)時不要擋住回到登入畫面
  if (cart.value.length === 0 || !auth.user) return true
  return askConfirm('還有尚未送出的餐點,確定要離開?', '離開')
})
</script>

<template>
  <div v-if="error" class="error-banner">{{ error }}</div>
  <div v-if="loading" class="empty">載入中…</div>

  <div v-else class="order-layout">
    <section>
      <div class="tabs">
        <button v-for="c in menu.categories" :key="c.id" :class="{ selected: c.id === category }" @click="category = c.id">
          {{ c.name }}
        </button>
      </div>
      <div class="menu-grid">
        <button v-for="item in visibleItems" :key="item.id" :disabled="!item.available || !editable" @click="add(item)">
          <span v-if="countInCart(item.id)" class="count">{{ countInCart(item.id) }}</span>
          <span>{{ item.name }}</span>
          <span class="price">{{ item.available ? money(item.price) : '已售完' }}</span>
        </button>
      </div>
    </section>

    <aside class="card order-panel">
      <div class="row">
        <h1>{{ title }}</h1>
        <span v-if="order && order.status !== 'open'" class="badge">
          {{ order.status === 'paid' ? '已結帳' : '已取消' }}
        </span>
      </div>

      <template v-if="!orderId">
        <div v-if="!isTakeout" class="row">
          <span>用餐人數</span>
          <span class="stepper">
            <button :disabled="guests <= 1" aria-label="減少人數" @click="guests--">−</button>
            <span>{{ guests }}</span>
            <button :disabled="guests >= 50" aria-label="增加人數" @click="guests++">＋</button>
          </span>
          <span v-if="table && guests > table.seats" class="muted">超過 {{ table.seats }} 人座</span>
        </div>
        <NoteInput v-model="orderNote" :max="menu.maxNoteLength" :placeholder="isTakeout ? '訂單備註(取餐人、電話末三碼…)' : '訂單備註(選填)'" />
      </template>
      <div v-else-if="order?.note" class="muted">備註:{{ order.note }}</div>

      <div v-if="order">
        <h2>已點餐點</h2>
        <div v-for="item in order.items" :key="item.id" class="line">
          <div class="line-top">
            <span class="grow">
              {{ item.name }} × {{ item.qty }}
              <div v-if="item.note" class="note">{{ item.note }}</div>
            </span>
            <span class="badge" :class="item.status">{{ itemStatus[item.status] }}</span>
            <span>{{ money(item.unitPrice * item.qty) }}</span>
            <button v-if="editable && item.status === 'pending'" class="small danger" :disabled="busy" @click="cancelItem(item)">取消</button>
          </div>
        </div>
        <div class="total-row"><span>訂單金額</span><span>{{ money(order.total) }}</span></div>
      </div>

      <div v-if="editable" class="submit-bar">
        <h2 v-if="cart.length">本次點餐(尚未送出)</h2>
        <div v-for="line in cart" :key="line.key" class="line">
          <div class="line-top">
            <span class="grow">
              {{ line.name }}
              <div v-if="line.note" class="note">{{ line.note }}</div>
            </span>
            <button class="small" :class="{ selected: line.editing }" @click="line.editing = !line.editing">備註</button>
            <span class="stepper">
              <button aria-label="減少" @click="changeQty(line, -1)">−</button>
              <span>{{ line.qty }}</span>
              <button aria-label="增加" @click="changeQty(line, 1)">＋</button>
            </span>
          </div>
          <template v-if="line.editing">
            <div class="chips">
              <button v-for="chip in noteChips" :key="chip" class="small" @click="addChip(line, chip)">{{ chip }}</button>
            </div>
            <div class="chips"><NoteInput v-model="line.note" :max="menu.maxNoteLength" placeholder="其他需求" /></div>
          </template>
        </div>
        <div v-if="!cart.length && !order" class="empty">點選菜單開始點餐</div>
        <button v-if="cart.length || !order" class="primary big" :disabled="busy || !cart.length" @click="submit">
          {{ busy ? '送出中…' : `送出點餐 ${money(cartTotal)}` }}
        </button>
        <template v-if="order">
          <button class="big" :class="{ primary: !cart.length }" :disabled="busy || cart.length > 0" @click="router.push(`/checkout/${order.id}`)">
            {{ cart.length ? '請先送出本次點餐再結帳' : `結帳 ${money(order.total)}` }}
          </button>
          <div class="actions">
            <button v-if="!isTakeout" :disabled="busy" @click="movingTable = true">換桌</button>
            <button class="danger" :disabled="busy" @click="cancelOrder">取消訂單</button>
          </div>
        </template>
      </div>
    </aside>
  </div>

  <div v-if="movingTable" class="overlay" @click.self="movingTable = false">
    <div class="modal">
      <h2>換到哪一桌?</h2>
      <div v-if="!freeTables.length" class="empty">目前沒有空桌</div>
      <div class="chips">
        <button v-for="t in freeTables" :key="t.id" :disabled="busy" @click="moveTo(t)">{{ t.name }}({{ t.seats }} 位)</button>
      </div>
      <div class="actions"><button @click="movingTable = false">返回</button></div>
    </div>
  </div>
</template>
