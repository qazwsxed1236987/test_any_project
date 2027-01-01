<script setup>
// 會員名單:找會員、看點數紀錄、調整點數、修改與刪除。只有店長看得到。
//
// 打開會員之後,客人可能同時在結帳,點數隨時會變。所以有變動就重新讀取,
// 調整與刪除之前也會再讀一次,確認視窗上的數字才會是最新的。
import { computed, ref } from 'vue'
import { api } from '../api.js'
import { dateTime, phone as showPhone, pointKind } from '../format.js'
import { useLive } from '../live.js'
import { askConfirm, notify, useBusy } from '../ui.js'

const keyword = ref('')
const list = ref({ members: [], total: 0 })
const detail = ref(null) // 打開的會員:{ member, entries, total }
const form = ref({ phone: '', name: '' })
const points = ref('')
const reason = ref('')
const { busy, run } = useBusy()

const profileChanged = computed(() => form.value.phone !== detail.value.member.phone || form.value.name !== detail.value.member.name)
const canAdjust = computed(() => Number.isInteger(points.value) && points.value > 0 && !!reason.value.trim())

const { error, loading, refresh } = useLive(['members'], async () => {
  list.value = await api.members(keyword.value)
  if (detail.value) await reload()
})

// 等待回應期間,店長可能已經關掉視窗或打開別人。更新視窗之前都要先確認
const isOpen = (id) => detail.value?.member.id === id

function show(next) {
  // 店長正在修改的內容不要蓋掉
  if (!detail.value || !profileChanged.value) form.value = { phone: next.member.phone, name: next.member.name }
  detail.value = next
}

// 重新讀取打開的會員。回傳最新的會員;已經被刪除或視窗已關閉時回傳 null。
async function reload() {
  const { id, name } = detail.value.member
  try {
    const next = await api.memberDetail(id)
    if (!isOpen(id)) return null
    show(next)
    return next.member
  } catch (e) {
    if (e.status !== 404) throw e
    if (isOpen(id)) {
      detail.value = null
      notify(`${name}的會員資料已經被刪除`, 'error')
    }
    return null
  }
}

function open(id) {
  run(async () => {
    const next = await api.memberDetail(id)
    points.value = reason.value = ''
    detail.value = null
    show(next)
  })
}

function saveProfile() {
  run(async () => {
    const member = await api.saveMember(detail.value.member.id, form.value)
    if (isOpen(member.id)) {
      form.value = { phone: member.phone, name: member.name }
      detail.value.member = member
    }
    notify('會員資料已儲存')
    await refresh()
  })
}

// sign 是 1(增加)或 -1(扣除)
function adjust(sign) {
  run(async () => {
    const member = await reload()
    if (!member) return
    const change = sign * points.value
    const after = member.points + change
    if (after < 0) throw new Error(`點數不足,目前剩 ${member.points} 點`)
    const action = sign > 0 ? '增加' : '扣除'
    if (!(await askConfirm(`${member.name} ${action} ${points.value} 點?\n${member.points} 點 → ${after} 點`, `${action}點數`))) return
    const updated = await api.adjustPoints(member.id, { points: change, reason: reason.value })
    // 調整已經成功,先清空表單。之後就算讀取紀錄失敗,也不會讓人以為沒成功而再加一次
    points.value = reason.value = ''
    notify(`已${action},目前 ${updated.points} 點`)
    await refresh()
  })
}

function remove() {
  run(async () => {
    const member = await reload()
    if (!member) return
    const message = `刪除 ${member.name}(${showPhone(member.phone)})?\n手機號碼、稱呼、點數紀錄和剩下的 ${member.points} 點都會刪除,無法復原。\n過去的訂單與營業額不受影響。`
    if (!(await askConfirm(message, '刪除會員'))) return
    await api.deleteMember(member.id)
    detail.value = null
    notify('會員已刪除')
    await refresh()
  })
}
</script>

<template>
  <section class="card table-scroll" style="margin-top: 14px">
    <div class="page-head">
      <h1>會員名單</h1>
      <span class="muted">
        {{ keyword ? '找到' : '共' }} {{ list.total }} 位<template v-if="list.total > list.members.length">,只列出最新加入的 {{ list.members.length }} 位</template>
      </span>
    </div>
    <input v-model="keyword" type="search" autocomplete="off" placeholder="輸入手機號碼或稱呼的一部分" aria-label="找會員" @input="refresh" />
    <div v-if="error" class="error-banner" style="margin-top: 12px">{{ error }}</div>
    <div v-if="!loading && !list.members.length" class="empty">{{ keyword ? '找不到符合的會員' : '還沒有會員,結帳時輸入手機號碼就能加入' }}</div>
    <table v-if="list.members.length">
      <thead><tr><th>稱呼</th><th>手機號碼</th><th class="num">點數</th><th></th></tr></thead>
      <tbody>
        <tr v-for="m in list.members" :key="m.id">
          <td>{{ m.name }}</td><td>{{ showPhone(m.phone) }}</td><td class="num">{{ m.points }}</td>
          <td><button class="small" :disabled="busy" @click="open(m.id)">查看</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <div v-if="detail" class="overlay" @click.self="detail = null">
    <div class="modal">
      <div class="page-head">
        <h2>{{ detail.member.name }}・{{ detail.member.points }} 點</h2>
        <button @click="detail = null">關閉</button>
      </div>
      <div v-if="error" class="error-banner">{{ error }}</div>

      <form @submit.prevent="adjust(1)">
        <label class="field">調整點數<input v-model.number="points" type="number" inputmode="numeric" min="1" max="10000" step="1" placeholder="幾點" required /></label>
        <label class="field">原因<input v-model="reason" maxlength="50" autocomplete="off" placeholder="例如:補上次漏集" required /></label>
        <div class="actions">
          <button type="button" :disabled="busy || !canAdjust" @click="adjust(-1)">扣除</button>
          <button class="primary" :disabled="busy || !canAdjust">增加</button>
        </div>
      </form>

      <h2 style="margin-top: 18px">會員資料</h2>
      <form @submit.prevent="saveProfile">
        <label class="field">手機號碼<input v-model="form.phone" type="tel" inputmode="numeric" autocomplete="off" required /></label>
        <label class="field">稱呼<input v-model="form.name" maxlength="20" autocomplete="off" required /></label>
        <div class="actions">
          <button type="button" class="danger" :disabled="busy" @click="remove">刪除會員</button>
          <button class="primary" :disabled="busy || !profileChanged">儲存</button>
        </div>
      </form>

      <h2 style="margin-top: 18px">點數紀錄</h2>
      <div v-if="detail.total > detail.entries.length" class="muted">共 {{ detail.total }} 筆,只列出最近 {{ detail.entries.length }} 筆</div>
      <div v-if="!detail.entries.length" class="empty">還沒有紀錄</div>
      <div v-for="entry in detail.entries" :key="entry.id" class="line">
        <div class="line-top">
          <span class="grow">
            {{ pointKind[entry.kind] }}<template v-if="entry.orderName">・單號 {{ entry.orderName.split(' ')[1] }}</template>
            <div v-if="entry.reason">{{ entry.reason }}</div>
            <div class="muted">{{ dateTime(entry.createdAt) }}<template v-if="entry.username">・{{ entry.displayName }}({{ entry.username }})</template></div>
          </span>
          <strong>{{ entry.points > 0 ? '+' : '−' }}{{ Math.abs(entry.points) }}</strong>
        </div>
      </div>
    </div>
  </div>
</template>
