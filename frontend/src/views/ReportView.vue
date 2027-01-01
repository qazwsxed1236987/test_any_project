<script setup>
import { computed, ref } from 'vue'
import { api } from '../api.js'
import { useLive } from '../live.js'
import { addDays, money, orderType, paymentMethod, today } from '../format.js'
import BarChart from '../components/BarChart.vue'

const from = ref(today())
const to = ref(today())
const report = ref(null)

const { error, refresh } = useLive(['orders'], async () => {
  report.value = await api.salesReport(from.value, to.value)
})

const presets = computed(() => {
  const t = today()
  return [
    { label: '今天', from: t, to: t },
    { label: '昨天', from: addDays(t, -1), to: addDays(t, -1) },
    { label: '近 7 天', from: addDays(t, -6), to: t },
    { label: '近 30 天', from: addDays(t, -29), to: t },
    { label: '本月', from: t.slice(0, 8) + '01', to: t },
  ]
})

function apply(preset) {
  from.value = preset.from
  to.value = preset.to
  refresh()
}

const dayData = computed(() =>
  report.value.byDay.map((d) => ({
    key: d.date,
    label: d.date.slice(5).replace('-', '/'),
    tip: `${d.date}(${d.orders} 單)`,
    value: d.revenue,
  })),
)
// 時段圖補齊中間沒有營業額的小時
const hourData = computed(() => {
  const rows = report.value.byHour
  if (!rows.length) return []
  const found = new Map(rows.map((r) => [r.hour, r]))
  const first = rows[0].hour
  const last = rows[rows.length - 1].hour
  return Array.from({ length: last - first + 1 }, (_, i) => {
    const hour = first + i
    const row = found.get(hour)
    return { key: hour, label: `${hour}時`, tip: `${hour}:00–${hour}:59(${row?.orders ?? 0} 單)`, value: row?.revenue ?? 0 }
  })
})
</script>

<template>
  <div class="page-head">
    <h1>銷售報表</h1>
    <a v-if="report" class="button" :href="api.salesCsvUrl(report.from, report.to)">匯出 CSV</a>
  </div>

  <div class="row" style="margin-bottom: 14px">
    <button v-for="p in presets" :key="p.label" :class="{ selected: from === p.from && to === p.to }" @click="apply(p)">{{ p.label }}</button>
    <input v-model="from" type="date" aria-label="起始日期" style="width: auto" @change="refresh" />
    <span>至</span>
    <input v-model="to" type="date" aria-label="結束日期" style="width: auto" @change="refresh" />
  </div>

  <div v-if="error" class="error-banner">{{ error }}</div>
  <div v-if="!report" class="empty">載入中…</div>

  <template v-else>
    <div class="muted" style="margin-bottom: 8px">{{ report.from }} 至 {{ report.to }}・僅計算已結帳訂單</div>
    <div class="tiles">
      <div class="card tile"><div class="muted">實收營業額</div><div class="value">{{ money(report.summary.revenue) }}</div></div>
      <div class="card tile"><div class="muted">訂單數</div><div class="value">{{ report.summary.orders }}</div></div>
      <div class="card tile"><div class="muted">平均客單價</div><div class="value">{{ money(report.summary.averageTicket) }}</div></div>
      <div class="card tile"><div class="muted">內用來客</div><div class="value">{{ report.summary.guests }}</div></div>
      <div class="card tile"><div class="muted">折扣(餐點金額 {{ money(report.summary.subtotal) }})</div><div class="value">{{ money(report.summary.discount) }}</div></div>
      <div class="card tile"><div class="muted">點數折抵(用掉 {{ report.summary.pointsUsed }} 點,給出 {{ report.summary.pointsEarned }} 點)</div><div class="value">{{ money(report.summary.pointsDiscount) }}</div></div>
    </div>

    <div v-if="!report.summary.orders" class="card empty">這段期間沒有已結帳的訂單</div>

    <div v-else class="report-grid">
      <section v-if="dayData.length > 1" class="card">
        <h2>每日營業額</h2>
        <BarChart :data="dayData" :format="money" />
      </section>
      <section class="card">
        <h2>各時段營業額</h2>
        <BarChart :data="hourData" :format="money" />
      </section>

      <section class="card table-scroll">
        <h2>餐點銷售排行(折扣前)</h2>
        <table>
          <thead><tr><th>#</th><th>餐點</th><th>分類</th><th class="num">數量</th><th class="num">金額</th></tr></thead>
          <tbody>
            <tr v-for="(item, n) in report.byItem" :key="item.category + item.name">
              <td>{{ n + 1 }}</td><td>{{ item.name }}</td><td>{{ item.category }}</td>
              <td class="num">{{ item.qty }}</td><td class="num">{{ money(item.amount) }}</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section class="card table-scroll">
        <h2>分類銷售(折扣前)</h2>
        <table>
          <thead><tr><th>分類</th><th class="num">數量</th><th class="num">金額</th></tr></thead>
          <tbody>
            <tr v-for="c in report.byCategory" :key="c.category">
              <td>{{ c.category }}</td><td class="num">{{ c.qty }}</td><td class="num">{{ money(c.amount) }}</td>
            </tr>
          </tbody>
        </table>
        <h2 style="margin-top: 18px">付款方式</h2>
        <table>
          <thead><tr><th>方式</th><th class="num">訂單數</th><th class="num">營業額</th></tr></thead>
          <tbody>
            <tr v-for="g in report.byPayment" :key="g.key">
              <td>{{ paymentMethod[g.key] }}</td><td class="num">{{ g.orders }}</td><td class="num">{{ money(g.revenue) }}</td>
            </tr>
          </tbody>
        </table>
        <h2 style="margin-top: 18px">內用 / 外帶</h2>
        <table>
          <thead><tr><th>類型</th><th class="num">訂單數</th><th class="num">營業額</th></tr></thead>
          <tbody>
            <tr v-for="g in report.byType" :key="g.key">
              <td>{{ orderType[g.key] }}</td><td class="num">{{ g.orders }}</td><td class="num">{{ money(g.revenue) }}</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="dayData.length > 1" class="card table-scroll">
        <h2>每日明細</h2>
        <table>
          <thead><tr><th>日期</th><th class="num">訂單數</th><th class="num">營業額</th></tr></thead>
          <tbody>
            <tr v-for="d in report.byDay" :key="d.date">
              <td>{{ d.date }}</td><td class="num">{{ d.orders }}</td><td class="num">{{ money(d.revenue) }}</td>
            </tr>
          </tbody>
        </table>
      </section>
    </div>
  </template>
</template>
