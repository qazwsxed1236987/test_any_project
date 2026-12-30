<script setup>
// 備註輸入框,下方顯示還可以輸入幾個字。上限由後端提供(GET /api/menu 的 maxNoteLength)。
// max 為 0 代表還沒拿到上限(例如菜單載入失敗):先不限制也不顯示,送出時後端仍會檢查。
// 不用 maxlength 屬性:它把 😀 算成 2 個字,和後端不同。
import { computed, useId } from 'vue'
import { countChars, limitInput } from '../note.js'

const props = defineProps({ max: { type: Number, required: true }, placeholder: String })
const text = defineModel({ type: String, required: true })
const countId = useId()
// 負數代表已經超過:上限比字晚到時會發生
const remaining = computed(() => props.max - countChars(text.value))

// 輸入前的游標位置(有選取時是選取的開頭),也就是剛輸入的字從哪裡開始
let start = null
let beforeDrag = null

function rememberStart(event) {
  // 輸入法選字途中會觸發很多次,只記開始選字(compositionstart)的那一次
  if (!event.isComposing) start = event.target.selectionStart
}

function update(event) {
  // 注音等輸入法還在選字時不能動內容,等選完字(compositionend)再處理
  if (event.isComposing) return
  const input = event.target
  // 在框內拖曳搬移時,瀏覽器會先刪除(deleteByDrag)再放入。要和刪除前比較,搬移的字才不會被當成新增的
  const before = beforeDrag ?? text.value
  beforeDrag = event.inputType === 'deleteByDrag' ? before : null
  // 拖放進來的文字會呈現選取狀態,選取範圍就是剛輸入的字。其他情況游標停在剛輸入的字後面
  const caret = input.selectionEnd
  if (input.selectionStart < caret) start = input.selectionStart
  // 沒有記到輸入前的位置時(例如瀏覽器自動填入),用增加的長度推算
  const added = input.value.length - text.value.length
  const from = Math.max(0, Math.min(start ?? caret, caret - added))
  start = null
  const limited = limitInput(before, input.value, from, caret, props.max)
  if (limited.text !== input.value) {
    input.value = limited.text
    input.setSelectionRange(limited.caret, limited.caret)
  }
  text.value = input.value
}
</script>

<template>
  <div class="note-input">
    <input
      :value="text"
      :placeholder="placeholder"
      :aria-describedby="max > 0 ? countId : undefined"
      @beforeinput="rememberStart"
      @compositionstart="rememberStart"
      @input="update"
      @compositionend="update"
    />
    <div v-if="max > 0" :id="countId" class="muted note-count" :class="{ low: remaining <= 10 }">
      {{ remaining >= 0 ? `還可輸入 ${remaining} 字` : `超過 ${-remaining} 字,請刪掉一些再送出` }}
    </div>
  </div>
</template>
