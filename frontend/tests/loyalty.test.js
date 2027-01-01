// 執行:在 frontend 資料夾執行 node --test tests/loyalty.test.js
// 數字和後端 internal/domain/loyalty_test.go 用同一組,兩邊的算法才會一致。
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { describeCashback, describeChanges, paymentFailure, pointsFor, redeem, sameRule } from '../src/loyalty.js'

const rule = { earning: true, redeeming: true, spendPerPoint: 20, redeemPoints: 1, redeemAmount: 1 }
const card = { earning: true, redeeming: true, spendPerPoint: 50, redeemPoints: 10, redeemAmount: 25 }

test('實付金額換成點數,零頭捨去', () => {
  for (const [paid, want] of [[0, 0], [19, 0], [20, 1], [99, 4], [100, 5]]) assert.equal(pointsFor(rule, paid), want)
  assert.equal(pointsFor(card, 100), 2)
  assert.equal(pointsFor({ ...rule, earning: false }, 100), 0)
  assert.equal(pointsFor(null, 100), 0) // 方案還沒載入
})

test('折抵不超過手上的點數與應收金額', () => {
  assert.deepEqual(redeem(rule, 12, 80, 12), { points: 12, discount: 12 })
  assert.deepEqual(redeem(rule, 12, 80, 99), { points: 12, discount: 12 })
  assert.deepEqual(redeem(rule, 100, 40, Infinity), { points: 40, discount: 40 })
  assert.deepEqual(redeem(rule, 12, 80, 0), { points: 0, discount: 0 })
})

test('集點卡:只能用 10 點的倍數', () => {
  assert.deepEqual(redeem(card, 25, 90, 20), { points: 20, discount: 50 })
  assert.deepEqual(redeem(card, 25, 90, 15), { points: 10, discount: 25 })
  assert.deepEqual(redeem(card, 9, 90, 9), { points: 0, discount: 0 })
  assert.deepEqual(redeem(card, 100, 90, Infinity), { points: 30, discount: 75 }) // 再折就變負數
})

test('關閉折抵、沒載入、亂打的字都當成不折抵', () => {
  const none = { points: 0, discount: 0 }
  assert.deepEqual(redeem({ ...rule, redeeming: false }, 12, 80, 12), none)
  assert.deepEqual(redeem(null, 12, 80, 12), none)
  for (const wanted of ['', 'abc', undefined, -5]) assert.deepEqual(redeem(rule, 12, 80, wanted), none)
})

test('收款失敗的說明:只有確定還沒收款時,才能叫店員再收一次', () => {
  const refused = (message) => ({ message, status: 409 })
  const lost = { message: '連線中斷,請先重新整理確認' } // 沒有狀態碼:不知道伺服器處理了沒有
  const [open, paid] = [{ status: 'open' }, { status: 'paid' }]
  const at = (due, subtotal = 70) => ({ subtotal, due })
  const say = (error, order, before, after, missing) => paymentFailure({ error, order, before, after, missing })

  // 點數剛在別台用掉:還沒收款,說明應收改成多少
  assert.equal(say(refused('點數不足,目前剩 2 點'), open, at(40), at(68)), '點數不足,目前剩 2 點。應收改為 $68,請確認後再收款')
  // 回應遺失或別台先收了:就算金額跟著變,也不能提到再收款
  for (const order of [paid, open]) assert.equal(say(lost, order, at(40), at(68)), lost.message)
  assert.equal(say(refused('訂單 001 已結帳,無法修改'), paid, at(40), at(68)), '訂單 001 已結帳,無法修改')
  assert.equal(say(refused('找不到會員'), paid, at(40), at(70), '王小姐'), '找不到會員')
  // 會員剛被刪除,或店長剛改了號碼
  assert.equal(say(refused('找不到會員'), open, at(40), at(70), '王小姐'), '王小姐的會員資料剛被修改或刪除,請重新查詢。應收改為 $70,請確認後再收款')
  assert.equal(say(refused('找不到會員'), open, at(70), at(70), '王小姐'), '王小姐的會員資料剛被修改或刪除,請重新查詢。應收仍是 $70,請確認後再收款')
  // 金額沒變,或後端已經說明新的金額
  assert.equal(say(refused('實收金額不足,應收 70 元'), open, at(70), at(70)), '實收金額不足,應收 70 元')
  assert.equal(say(refused('訂單金額已變動為 105 元,請確認後再結帳'), open, at(70), at(105, 105)), '訂單金額已變動為 105 元,請確認後再結帳')
})

test('回饋比例', () => {
  assert.equal(describeCashback(rule), '每花 $20 可以折 $1,大約回饋 5%')
  assert.equal(describeCashback(card), '每花 $500 可以折 $25,大約回饋 5%')
  assert.equal(describeCashback({ ...rule, spendPerPoint: 30 }), '每花 $30 可以折 $1,大約回饋 3.3%')
  assert.equal(describeCashback({ ...rule, spendPerPoint: 10000 }), '每花 $10,000 可以折 $1,大約回饋 不到 0.1%')
  for (const bad of ['', 0, -1, 1.5]) assert.equal(describeCashback({ ...rule, spendPerPoint: bad }), '')
})

test('儲存前列出改了什麼,以及對現有點數的影響', () => {
  assert.equal(sameRule(rule, { ...rule }), true)
  assert.equal(sameRule(rule, { ...rule, earning: false }), false)
  const impact = { points: 1250, before: 1250, after: 2900 }
  assert.deepEqual(describeChanges(rule, { ...rule }, impact), [])
  // 只改集點比例,不影響手上點數的價值
  assert.deepEqual(describeChanges(rule, { ...rule, spendPerPoint: 50 }, impact), ['每滿 20 元得 1 點 → 每滿 50 元得 1 點'])
  assert.deepEqual(describeChanges(rule, card, impact), [
    '每滿 20 元得 1 點 → 每滿 50 元得 1 點',
    '1 點折 1 元 → 10 點折 25 元',
    '會員手上共有 1250 點,最多可折抵的金額會從 $1,250 變成 $2,900',
  ])
  const nobody = { points: 0, before: 0, after: 0 }
  assert.deepEqual(describeChanges(rule, { ...rule, redeemAmount: 2 }, nobody), ['1 點折 1 元 → 1 點折 2 元'])
  assert.deepEqual(describeChanges(rule, { ...rule, earning: false, redeeming: false }, impact), [
    '關閉集點:結帳不再給點',
    '關閉折抵:點數會保留,但暫時不能用',
  ])
})
