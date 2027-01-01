<script setup>
// 集點方案:開關、集點比例與折抵規則,由店長控制。
import { computed, ref } from 'vue'
import { api } from '../api.js'
import { useLive } from '../live.js'
import { describeCashback, describeChanges, sameRule } from '../loyalty.js'
import { askConfirm, notify, useBusy } from '../ui.js'

const saved = ref(null)
const form = ref(null)
const summary = ref({ members: 0, points: 0 })
const { busy, run } = useBusy()
const changed = computed(() => !!form.value && !sameRule(form.value, saved.value))

const { error, refresh } = useLive(['members'], async () => {
  const [rule, totals] = await Promise.all([api.loyalty(), api.memberSummary()])
  // 有人加入會員也會觸發更新,不要蓋掉店長改到一半的內容
  if (!changed.value) form.value = { ...rule }
  saved.value = rule
  summary.value = totals
})

function save() {
  const next = { ...form.value }
  run(async () => {
    const [now, then] = await Promise.all([api.memberSummary(), api.memberSummary(next)])
    const lines = describeChanges(saved.value, next, { points: now.points, before: now.worth, after: then.worth })
    if (!(await askConfirm(`${lines.join('\n')}\n\n從下一筆結帳開始生效,已經給的點數不變。`, '儲存'))) return
    saved.value = await api.saveLoyalty(next)
    notify('集點方案已儲存')
    await refresh()
  })
}
</script>

<template>
  <section class="card">
    <div class="page-head">
      <h1>集點方案</h1>
      <span class="muted">{{ summary.members }} 位會員,手上共有 {{ summary.points.toLocaleString('zh-TW') }} 點</span>
    </div>
    <div v-if="error" class="error-banner">{{ error }}</div>

    <form v-if="form" @submit.prevent="save">
      <div class="rule-line">
        <label class="row"><input v-model="form.earning" type="checkbox" />開放集點</label>
        <label class="row"><input v-model="form.redeeming" type="checkbox" />開放折抵</label>
      </div>
      <div class="rule-line">
        每滿<input v-model.number="form.spendPerPoint" type="number" inputmode="numeric" min="1" max="10000" required aria-label="每滿幾元得 1 點" />元得 1 點
      </div>
      <div class="rule-line">
        每<input v-model.number="form.redeemPoints" type="number" inputmode="numeric" min="1" max="10000" required aria-label="每幾點可以折抵" />點折<input v-model.number="form.redeemAmount" type="number" inputmode="numeric" min="1" max="10000" required aria-label="折抵幾元" />元
      </div>
      <p v-if="describeCashback(form)" class="notice">{{ describeCashback(form) }}</p>
      <div class="actions">
        <button v-if="changed" type="button" :disabled="busy" @click="form = { ...saved }">還原</button>
        <button class="primary" :disabled="busy || !changed">儲存</button>
      </div>
    </form>
  </section>
</template>
