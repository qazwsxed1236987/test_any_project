<script setup>
import { computed, ref } from 'vue'
import { api } from '../api.js'
import { useLive } from '../live.js'
import { notify, useBusy } from '../ui.js'
import { money } from '../format.js'
import UsersPanel from '../components/UsersPanel.vue'
import BackupPanel from '../components/BackupPanel.vue'
import LoyaltyPanel from '../components/LoyaltyPanel.vue'
import MembersPanel from '../components/MembersPanel.vue'

const tabs = { menu: '菜單', tables: '桌位', members: '會員', users: '帳號', backups: '備份' }
const tab = ref('menu')
const menu = ref({ categories: [], items: [] })
const tables = ref([])
const editingItem = ref(null)
const editingTable = ref(null)
const { busy, run } = useBusy()

const { error, refresh } = useLive(['menu', 'tables'], async () => {
  ;[menu.value, tables.value] = await Promise.all([api.menu(), api.tables()])
})

const categoryName = computed(() => new Map(menu.value.categories.map((c) => [c.id, c.name])))

const newItem = () => ({ id: 0, categoryId: menu.value.categories[0]?.id, name: '', price: 0, available: true })
const newTable = () => ({ id: 0, name: '', zone: '室內', seats: 4 })

function saveItem(item, message) {
  run(async () => {
    const { id, categoryId, name, price, available } = item
    await api.saveMenuItem({ id, categoryId, name, price: Number(price), available })
    editingItem.value = null
    notify(message)
    await refresh()
  })
}

function saveTable() {
  run(async () => {
    const { id, name, zone, seats } = editingTable.value
    await api.saveTable({ id, name, zone, seats: Number(seats) })
    editingTable.value = null
    notify('桌位已儲存')
    await refresh()
  })
}
</script>

<template>
  <div v-if="error" class="error-banner">{{ error }}</div>

  <div class="tabs">
    <button v-for="(label, key) in tabs" :key="key" :class="{ selected: tab === key }" @click="tab = key">{{ label }}</button>
  </div>

  <template v-if="tab === 'members'">
    <LoyaltyPanel />
    <MembersPanel />
  </template>
  <UsersPanel v-if="tab === 'users'" />
  <BackupPanel v-if="tab === 'backups'" />

  <section v-if="tab === 'menu'" class="card table-scroll">
    <div class="page-head">
      <h1>菜單管理</h1>
      <button class="primary" @click="editingItem = newItem()">＋ 新增品項</button>
    </div>
    <table>
      <thead><tr><th>品項</th><th>分類</th><th class="num">價格</th><th>供應</th><th></th></tr></thead>
      <tbody>
        <tr v-for="item in menu.items" :key="item.id">
          <td>{{ item.name }}</td>
          <td>{{ categoryName.get(item.categoryId) }}</td>
          <td class="num">{{ money(item.price) }}</td>
          <td>
            <button class="small" :class="{ danger: !item.available }" :disabled="busy"
              @click="saveItem({ ...item, available: !item.available }, item.available ? `${item.name} 已設為售完` : `${item.name} 恢復供應`)">
              {{ item.available ? '供應中' : '已售完' }}
            </button>
          </td>
          <td><button class="small" @click="editingItem = { ...item }">編輯</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <section v-if="tab === 'tables'" class="card table-scroll">
    <div class="page-head">
      <h1>桌位管理</h1>
      <button class="primary" @click="editingTable = newTable()">＋ 新增桌位</button>
    </div>
    <table>
      <thead><tr><th>桌號</th><th>區域</th><th class="num">座位數</th><th></th></tr></thead>
      <tbody>
        <tr v-for="t in tables" :key="t.id">
          <td>{{ t.name }}</td><td>{{ t.zone }}</td><td class="num">{{ t.seats }}</td>
          <td><button class="small" @click="editingTable = { ...t }">編輯</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <div v-if="editingItem" class="overlay" @click.self="editingItem = null">
    <form class="modal" @submit.prevent="saveItem(editingItem, '品項已儲存')">
      <h2>{{ editingItem.id ? '編輯品項' : '新增品項' }}</h2>
      <label class="field">名稱<input v-model="editingItem.name" required maxlength="40" /></label>
      <label class="field">分類
        <select v-model="editingItem.categoryId">
          <option v-for="c in menu.categories" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
      </label>
      <label class="field">價格(元)<input v-model.number="editingItem.price" type="number" inputmode="numeric" min="0" step="1" required /></label>
      <label class="row" style="margin-bottom: 14px"><input v-model="editingItem.available" type="checkbox" />供應中</label>
      <div class="actions">
        <button type="button" @click="editingItem = null">返回</button>
        <button class="primary" :disabled="busy">儲存</button>
      </div>
    </form>
  </div>

  <div v-if="editingTable" class="overlay" @click.self="editingTable = null">
    <form class="modal" @submit.prevent="saveTable">
      <h2>{{ editingTable.id ? '編輯桌位' : '新增桌位' }}</h2>
      <label class="field">桌號<input v-model="editingTable.name" required maxlength="10" /></label>
      <label class="field">區域<input v-model="editingTable.zone" maxlength="20" /></label>
      <label class="field">座位數<input v-model.number="editingTable.seats" type="number" inputmode="numeric" min="1" max="50" required /></label>
      <div class="actions">
        <button type="button" @click="editingTable = null">返回</button>
        <button class="primary" :disabled="busy">儲存</button>
      </div>
    </form>
  </div>
</template>
