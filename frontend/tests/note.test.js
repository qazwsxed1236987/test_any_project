// 執行:在 frontend 資料夾執行 node --test tests/note.test.js
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { countChars, hasChip, limitInput, toggleChip } from '../src/note.js'

const family = '👨‍👩‍👧' // 一個圖案,由 5 個字元組成
const flag = '🇹🇼' // 一個圖案,由 2 個字元組成

// 在 before 裡把 from 到 to 換成 typed,模擬瀏覽器輸入後的樣子
function type(before, typed, max, from = before.length, to = from) {
  const text = before.slice(0, from) + typed + before.slice(to)
  return limitInput(before, text, from, from + typed.length, max)
}

test('字數算法和後端一致', () => {
  assert.equal(countChars('少油'), 2)
  assert.equal(countChars('😀'), 1)
  assert.equal(countChars(family), 5)
})

test('沒超過上限時不動內容', () => {
  assert.deepEqual(type('甲乙', '丙', 3), { text: '甲乙丙', caret: 3 })
})

test('超過時捨去剛輸入的字,保留原本的內容與游標', () => {
  assert.deepEqual(type('甲乙丙', '丁', 3), { text: '甲乙丙', caret: 3 })
  assert.deepEqual(type('甲乙丙', 'XY', 4, 1), { text: '甲X乙丙', caret: 2 })
  assert.deepEqual(type('甲乙丙', '乙丙', 3, 1), { text: '甲乙丙', caret: 1 })
})

test('取代選取的文字', () => {
  assert.deepEqual(type('甲乙丙', 'XYZ', 3, 1, 2), { text: '甲X丙', caret: 2 })
})

test('組合表情整個留下或整個捨去', () => {
  assert.deepEqual(type('甲', family, 4), { text: '甲', caret: 1 })
  assert.equal(type('甲', family, 6).text, `甲${family}`)
  assert.equal(type('甲', flag, 2).text, '甲')
  assert.equal(type('甲乙丙', family, 5, 1, 2).text, '甲丙')
  // 選取國旗換成別的國旗:開頭的字元相同,也不能切開
  assert.equal(type(`甲${flag}`, '🇹🇭🇯🇵', 3, 1, 5).text, '甲🇹🇭')
  assert.equal(type(`甲${flag}`, '🇹🇭🇯🇵', 4, 1, 5).text, '甲🇹🇭')
  assert.equal(type('👨', family, 4, 0, 2).text, '') // 不會留下半個圖案
  assert.equal(type('甲', `😀${family}`, 4).text, '甲😀')
})

test('剛輸入的符號會和前一個字合併時,不會連前一個字一起刪掉', () => {
  assert.equal(type('ก', 'ิ', 1).text, 'ก') // 泰文母音會疊在前一個字上
  assert.equal(type('กิ', 'ิ', 2, 1).text, 'กิ')
})

test('原本就超過上限:可以刪字,不能再加字,也不會自動刪掉原本的字', () => {
  const long = '甲乙丙丁戊'
  assert.equal(limitInput(long, '甲乙丙丁', 4, 4, 3).text, '甲乙丙丁')
  assert.equal(limitInput(long, '乙丙丁戊', 0, 0, 3).text, '乙丙丁戊')
  assert.equal(type(long, 'X', 3).text, long)
  assert.equal(type(long, 'X', 3, 0).text, long)
  assert.equal(type(long, 'X', 3, 1, 2).text, '甲X丙丁戊') // 一個換一個,沒有變多
})

test('還沒拿到上限時不限制', () => {
  assert.equal(type('甲乙', '丙丁', 0).text, '甲乙丙丁')
  assert.equal(toggleChip('甲乙', '去蔥', 0), '甲乙、去蔥')
})

test('快捷鈕:加上、拿掉、放不下', () => {
  assert.equal(toggleChip('', '去蔥', 10), '去蔥')
  assert.equal(toggleChip('去蔥', '少油', 5), '去蔥、少油')
  assert.equal(toggleChip('去蔥', '少油', 4), null)
  assert.equal(toggleChip('去蔥、少油', '去蔥', 1), '少油') // 拿掉一定可以,就算仍超過上限
})

test('快捷鈕:判斷有沒有選到', () => {
  assert.equal(hasChip('', '去蔥'), false)
  assert.equal(hasChip('去蔥', '去蔥'), true)
  assert.equal(hasChip('少油、去蔥', '去蔥'), true) // 自己打出相同的字也算
  assert.equal(hasChip('不要去蔥', '去蔥'), false) // 要整段相同,只是包含不算
  assert.equal(hasChip('去蔥,少油', '去蔥'), false) // 只認「、」分隔
  // 按第二次會拿掉,顏色跟著恢復
  const on = toggleChip('', '去蔥', 10)
  assert.equal(hasChip(on, '去蔥'), true)
  assert.equal(hasChip(toggleChip(on, '去蔥', 10), '去蔥'), false)
})
