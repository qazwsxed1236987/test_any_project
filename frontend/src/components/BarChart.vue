<script setup>
// 單一數列的長條圖,只用 HTML/CSS,不需要圖表套件。
import { computed, ref } from 'vue'

const props = defineProps({
  // [{ key, label, tip, value }]
  data: { type: Array, required: true },
  format: { type: Function, default: (v) => String(v) },
})
const active = ref(null)

// 把座標軸上限進位成好讀的整數
const max = computed(() => {
  const peak = Math.max(0, ...props.data.map((d) => d.value))
  if (peak === 0) return 100
  const unit = 10 ** Math.floor(Math.log10(peak))
  return [1, 2, 4, 5, 10].map((m) => m * unit).find((n) => n >= peak)
})
const ticks = computed(() => [max.value, max.value / 2, 0])
// X 軸標籤太多時只顯示一部分
const step = computed(() => Math.ceil(props.data.length / 7))
const selected = computed(() => props.data.find((d) => d.key === active.value))
</script>

<template>
  <div class="chart">
    <div class="readout" aria-live="polite">
      <template v-if="selected">{{ selected.tip }}:<strong>{{ format(selected.value) }}</strong></template>
      <span v-else class="muted">點選或滑過長條查看數值</span>
    </div>
    <div class="body">
      <div class="y-axis"><span v-for="t in ticks" :key="t">{{ t.toLocaleString('zh-TW') }}</span></div>
      <div class="plot" @mouseleave="active = null">
        <div class="grid top"></div>
        <div class="grid middle"></div>
        <button
          v-for="d in data"
          :key="d.key"
          type="button"
          class="slot"
          :class="{ on: active === d.key }"
          :aria-label="`${d.tip} ${format(d.value)}`"
          @mouseenter="active = d.key"
          @focus="active = d.key"
          @click="active = d.key"
        >
          <span v-if="d.value > 0" class="bar" :style="{ height: (d.value / max) * 100 + '%' }"></span>
        </button>
      </div>
    </div>
    <div class="x-axis">
      <span v-for="(d, n) in data" :key="d.key"><i v-if="n % step === 0">{{ d.label }}</i></span>
    </div>
  </div>
</template>

<style scoped>
.readout { min-height: 26px; margin-bottom: 6px; }
.body { display: flex; gap: 8px; }
.y-axis { width: 56px; display: flex; flex-direction: column; justify-content: space-between; align-items: flex-end; font-size: 0.75rem; color: var(--muted); font-variant-numeric: tabular-nums; margin: -0.5em 0; }
.plot { position: relative; flex: 1; height: 200px; display: flex; gap: 2px; border-bottom: 1px solid #b9b8b1; }
.grid { position: absolute; left: 0; right: 0; border-top: 1px solid var(--line); pointer-events: none; }
.grid.top { top: 0; }
.grid.middle { top: 50%; }
.slot { position: relative; flex: 1; min-width: 0; min-height: 0; height: 100%; padding: 0; border: 0; border-radius: 0; background: transparent; display: flex; align-items: flex-end; justify-content: center; }
.slot.on { background: rgba(42, 120, 214, 0.1); }
.bar { width: 100%; max-width: 24px; min-height: 2px; background: var(--series); border-radius: 4px 4px 0 0; }
.x-axis { display: flex; gap: 2px; margin-left: 64px; height: 20px; }
.x-axis span { flex: 1; min-width: 0; position: relative; }
.x-axis i { position: absolute; left: 50%; transform: translateX(-50%); font-style: normal; font-size: 0.75rem; color: var(--muted); white-space: nowrap; }
</style>
