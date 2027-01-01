<script setup>
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api.js'
import { useLive } from '../live.js'
import { notify, useBusy } from '../ui.js'
import { money, orderType, paymentMethod } from '../format.js'
import { paymentFailure, pointsFor, redeem } from '../loyalty.js'
import MemberLookup from '../components/MemberLookup.vue'

const orderId = Number(useRoute().params.orderId)
const order = ref(null)
const method = ref('cash')
const discount = ref(0)
const received = ref('')
const rule = ref(null) // 集點方案
const foundMember = ref(null)
const lookup = ref(null) // 查會員的元件
const wantedPoints = ref(0)
const { busy, run } = useBusy()

async function load() {
  const [latestOrder, latestRule] = await Promise.all([api.order(orderId), api.loyalty()])
  order.value = latestOrder
  rule.value = latestRule
  return latestOrder
}
const { error, refresh } = useLive(['orders', 'members'], load)

const items = computed(() => order.value?.items.filter((i) => i.status !== 'cancelled') ?? [])
const subtotal = computed(() => order.value?.subtotal ?? 0)
// 折扣限制在 0 到小計之間的整數
const safeDiscount = computed(() => Math.min(subtotal.value, Math.max(0, Math.trunc(Number(discount.value) || 0))))
// 集點與折抵都關閉時畫面不顯示會員,結帳也不能帶著會員
const usesMember = computed(() => !!(rule.value?.earning || rule.value?.redeeming))
const member = computed(() => (usesMember.value ? foundMember.value : null))
// 先扣折扣,再折點數;最後用實付金額計算可以得到幾點
const beforePoints = computed(() => subtotal.value - safeDiscount.value)
const redeemUpTo = (points) => redeem(rule.value, member.value?.points ?? 0, beforePoints.value, points)
const redeemed = computed(() => redeemUpTo(wantedPoints.value))
const mostPoints = computed(() => redeemUpTo(Infinity).points)
const due = computed(() => beforePoints.value - redeemed.value.discount)
const change = computed(() => Number(received.value || 0) - due.value)
const canPay = computed(
  () => items.value.length > 0 && (method.value !== 'cash' || change.value >= 0),
)
const quickAmounts = computed(() => [...new Set([due.value, ...[100, 500, 1000].filter((n) => n > due.value)])])

function clearMember() {
  foundMember.value = null
  wantedPoints.value = 0
}

// 重新查一次會員,點數可能剛在別台裝置用掉。回傳 true 代表用原本的號碼查不到了(會員剛被刪除,或店長改了號碼)。
async function recheckMember() {
  if (!member.value) return false
  try {
    foundMember.value = await api.findMember(member.value.phone)
  } catch (e) {
    if (e.status !== 404) return false // 查不到最新狀態,先維持原本的畫面
    clearMember()
    return true
  }
  return false
}

// 收款失敗時更新畫面,並回傳要顯示的錯誤。
async function explainFailure(error) {
  const before = { subtotal: subtotal.value, due: due.value }
  const name = member.value?.name
  const missing = (await recheckMember()) ? name : ''
  try {
    const latest = await load() // 最後才讀訂單,才判斷得出「是不是其實已經收款」
    const after = { subtotal: subtotal.value, due: due.value }
    return new Error(paymentFailure({ error, order: latest, before, after, missing }))
  } catch {
    await refresh() // 提示幾秒就消失;經由 refresh 讀取失敗時,畫面上方會一直顯示連線中斷
    return error
  }
}

function pay() {
  // 收款後就不能補登會員,所以查會員做到一半時先停下來
  if (lookup.value?.unfinished) return notify(lookup.value.unfinished, 'error')
  run(async () => {
    try {
      order.value = await api.checkout(orderId, {
        method: method.value,
        discount: safeDiscount.value,
        received: method.value === 'cash' ? Number(received.value || 0) : 0,
        memberPhone: member.value?.phone ?? '',
        usePoints: redeemed.value.points,
        // 告訴後端「畫面上顯示的金額」,若期間有人加點會被拒絕
        expectedTotal: due.value,
      })
    } catch (e) {
      throw await explainFailure(e)
    }
  })
}
</script>

<template>
  <div v-if="error" class="error-banner">{{ error }}</div>
  <div v-if="!order" class="empty">載入中…</div>

  <template v-else>
    <div class="page-head">
      <h1>結帳・{{ orderType[order.type] }} {{ order.tableName }}・單號 {{ order.number }}</h1>
      <router-link v-if="order.status === 'open'" :to="`/order/${order.id}`" class="button">返回訂單</router-link>
    </div>

    <div class="checkout-layout">
      <section class="card table-scroll">
        <table>
          <thead>
            <tr><th>餐點</th><th class="num">單價</th><th class="num">數量</th><th class="num">金額</th></tr>
          </thead>
          <tbody>
            <tr v-for="item in items" :key="item.id">
              <td>{{ item.name }}<div v-if="item.note" class="muted">{{ item.note }}</div></td>
              <td class="num">{{ money(item.unitPrice) }}</td>
              <td class="num">{{ item.qty }}</td>
              <td class="num">{{ money(item.unitPrice * item.qty) }}</td>
            </tr>
            <tr><th colspan="3">小計</th><td class="num">{{ money(order.subtotal) }}</td></tr>
          </tbody>
        </table>
      </section>

      <section v-if="order.status === 'open'" class="card">
        <div class="muted">應收金額</div>
        <div class="amount-due">{{ money(due) }}</div>

        <template v-if="usesMember">
          <MemberLookup v-if="!member" ref="lookup" v-model="foundMember" />
          <div v-else class="field">
            <div class="line-top">
              <strong class="grow">{{ member.name }}・{{ member.points }} 點</strong>
              <button @click="clearMember">不用會員</button>
            </div>
            <template v-if="rule.redeeming">
              <label for="points">折抵點數(每 {{ rule.redeemPoints }} 點折 {{ money(rule.redeemAmount) }},請先核對稱呼)</label>
              <div class="input-row">
                <input id="points" v-model="wantedPoints" type="number" inputmode="numeric" min="0" :max="mostPoints" :step="rule.redeemPoints" />
                <button :disabled="!mostPoints" @click="wantedPoints = mostPoints">用 {{ mostPoints }} 點</button>
              </div>
            </template>
            <div>
              <template v-if="redeemed.points">用 {{ redeemed.points }} 點折 {{ money(redeemed.discount) }}・</template>這次可得 {{ pointsFor(rule, due) }} 點
            </div>
          </div>
        </template>

        <div class="field">
          <label for="discount">整單折扣(元)</label>
          <input id="discount" v-model="discount" type="number" inputmode="numeric" min="0" :max="subtotal" />
        </div>
        <div class="field">
          <span>付款方式</span>
          <div class="row">
            <button v-for="(label, key) in paymentMethod" :key="key" :class="{ selected: method === key }" @click="method = key">{{ label }}</button>
          </div>
        </div>
        <template v-if="method === 'cash'">
          <div class="field">
            <label for="received">實收現金</label>
            <input id="received" v-model="received" type="number" inputmode="numeric" min="0" placeholder="輸入金額或點下方按鈕" />
            <div class="row">
              <button v-for="n in quickAmounts" :key="n" class="small" @click="received = n">
                {{ n === due ? '剛好' : money(n) }}
              </button>
            </div>
          </div>
          <div class="total-row">
            <span>{{ received === '' || change >= 0 ? '找零' : '尚差' }}</span>
            <span>{{ received === '' ? '—' : money(Math.abs(change)) }}</span>
          </div>
        </template>
        <p v-if="!items.length" class="muted">訂單沒有任何餐點,請返回訂單取消。</p>
        <button class="primary big" style="width: 100%; margin-top: 14px" :disabled="busy || !canPay" @click="pay">
          {{ busy ? '處理中…' : '確認收款' }}
        </button>
      </section>

      <section v-else-if="order.status === 'paid'" class="card">
        <h2>✓ 已完成結帳</h2>
        <div class="muted">實收營業額({{ paymentMethod[order.paymentMethod] }})</div>
        <div class="amount-due">{{ money(order.total) }}</div>
        <p v-if="order.discount">折扣 {{ money(order.discount) }}</p>
        <p v-if="order.pointsDiscount">點數折抵 {{ money(order.pointsDiscount) }}</p>
        <template v-if="order.paymentMethod === 'cash'">
          <p>實收 {{ money(order.received) }}</p>
          <p class="total-row"><span>找零</span><span>{{ money(order.change) }}</span></p>
        </template>
        <p v-if="order.pointsBalance !== null" class="notice">
          會員點數:用了 {{ order.pointsUsed }} 點,得到 {{ order.pointsEarned }} 點,還剩 {{ order.pointsBalance }} 點
        </p>
        <router-link to="/" class="button">回座位圖</router-link>
      </section>

      <section v-else class="card"><h2>此訂單已取消</h2><router-link to="/" class="button">回座位圖</router-link></section>
    </div>
  </template>
</template>
