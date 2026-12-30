<script setup>
// 備註輸入框,下方顯示還可以輸入幾個字。上限由後端提供(GET /api/menu 的 maxNoteLength)。
// max 為 0 代表還沒拿到上限(例如菜單載入失敗):先不限制也不顯示,送出時後端仍會檢查。
// 不用 maxlength 屬性:它把 😀 算成 2 個字,和後端不同。
import { computed, useId } from 'vue'
import { countChars } from '../format.js'

const props = defineProps({ max: { type: Number, required: true }, placeholder: String })
const text = defineModel({ type: String, required: true })
const countId = useId()
const remaining = computed(() => Math.max(0, props.max - countChars(text.value)))

function update(event) {
  // 注音等輸入法還在選字時不能動內容,等選完字(compositionend)再處理
  if (event.isComposing) return
  const input = event.target
  const excess = countChars(input.value) - props.max
  if (props.max > 0 && excess > 0) {
    // 刪掉游標前剛輸入的字,而不是結尾的字,才不會弄丟原本的內容。
    // 拖放進來的文字會呈現選取狀態,所以要看選取範圍的結尾
    const caret = input.selectionEnd
    const before = [...input.value.slice(0, caret)].slice(0, -excess).join('')
    input.value = before + input.value.slice(caret)
    input.setSelectionRange(before.length, before.length)
  }
  text.value = input.value
}
</script>

<template>
  <div class="note-input">
    <input :value="text" :placeholder="placeholder" :aria-describedby="max > 0 ? countId : undefined" @input="update" @compositionend="update" />
    <div v-if="max > 0" :id="countId" class="muted note-count" :class="{ low: remaining <= 10 }">還可輸入 {{ remaining }} 字</div>
  </div>
</template>
