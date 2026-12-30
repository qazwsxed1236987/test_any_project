// 備註的字數規則。獨立成一個檔案,不開瀏覽器也能測試(frontend/tests/note.test.js)。
// max 由後端提供;0 代表還沒拿到上限(例如菜單載入失敗),先不限制,送出時後端仍會檢查。

// 字數算法和後端一致。'😀'.length 是 2,展開成陣列再數才是 1。
export const countChars = (text) => [...text].length

const fits = (note, max) => max <= 0 || countChars(note) <= max

// 切成畫面上看到的一個個字:全家福、國旗由好幾個字元組成,要一起留或一起刪。
// 較舊的瀏覽器沒有 Intl.Segmenter,就退回逐字元切
const segmenter = Intl.Segmenter && new Intl.Segmenter('zh-TW', { granularity: 'grapheme' })
const visibleChars = (text) => (segmenter ? Array.from(segmenter.segment(text), (s) => s.segment) : [...text])

// 輸入後超過上限時,刪掉剛輸入的字,不動原本的內容。
// before 是輸入前的內容,text 是輸入後的內容。剛輸入的字在 text 的 start 到 caret 之間。
export function limitInput(before, text, start, caret, max) {
  // 原本就超過(上限比字晚到)時,只擋新增的字。原本的要由使用者自己決定刪哪些
  const excess = countChars(text) - Math.max(max, countChars(before))
  if (max <= 0 || excess <= 0) return { text, caret }

  const typed = visibleChars(text.slice(start, caret))
  for (let removed = 0; removed < excess && typed.length; ) removed += countChars(typed.pop())
  const kept = text.slice(0, start) + typed.join('')
  return { text: kept + text.slice(caret), caret: kept.length }
}

const noteParts = (note) => (note ? note.split('、') : [])

// 這個快捷鈕的字是否已在備註裡。按鈕變色和 toggleChip 共用這個判斷,兩邊才不會不一致
export const hasChip = (note, chip) => noteParts(note).includes(chip)

// 點快捷鈕:已經有就拿掉,沒有就加上。放不下時回傳 null。
export function toggleChip(note, chip, max) {
  const parts = noteParts(note)
  if (hasChip(note, chip)) return parts.filter((p) => p !== chip).join('、')
  const added = [...parts, chip].join('、')
  return fits(added, max) ? added : null
}
