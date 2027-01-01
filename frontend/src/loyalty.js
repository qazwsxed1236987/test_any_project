// 集點的計算與說明文字。獨立成一個檔案,不開瀏覽器也能測試(frontend/tests/loyalty.test.js)。
// 算法要和後端 internal/domain/loyalty.go 一致。收款時會把畫面上的應收金額一起送出,
// 兩邊算的不一樣時後端會拒絕,不會收錯錢。
import { money } from './format.js'

// 想用 wanted 點時,實際能用幾點、折幾元。不超過手上的點數,也不會折到負數。
export function redeem(rule, balance, due, wanted) {
  if (!rule?.redeeming) return { points: 0, discount: 0 }
  const times = Math.min(
    Math.floor(wanted / rule.redeemPoints),
    Math.floor(balance / rule.redeemPoints),
    Math.floor(due / rule.redeemAmount),
  )
  const n = Math.max(0, times || 0) // wanted 不是數字時 times 會是 NaN,當成 0
  return { points: n * rule.redeemPoints, discount: n * rule.redeemAmount }
}

// 實付 paid 元可以得到幾點。
export const pointsFor = (rule, paid) => (rule?.earning ? Math.floor(paid / rule.spendPerPoint) : 0)

const ruleNumbers = ['spendPerPoint', 'redeemPoints', 'redeemAmount']

// 換算成回饋比例給店長看,打錯數字時一眼就看得出來。數字還沒填好時回傳空字串。
export function describeCashback(rule) {
  if (!ruleNumbers.every((key) => Number.isInteger(rule[key]) && rule[key] > 0)) return ''
  const spend = rule.spendPerPoint * rule.redeemPoints
  const percent = Math.round((rule.redeemAmount / spend) * 1000) / 10
  return `每花 ${money(spend)} 可以折 ${money(rule.redeemAmount)},大約回饋 ${percent || '不到 0.1'}%`
}

export const sameRule = (a, b) => ['earning', 'redeeming', ...ruleNumbers].every((key) => a[key] === b[key])

// 儲存前列出改了什麼。totalPoints 是所有會員手上的點數,改折抵規則時會影響它們的價值。
export function describeChanges(before, after, totalPoints) {
  const lines = []
  if (before.earning !== after.earning) lines.push(after.earning ? '開放集點' : '關閉集點:結帳不再給點')
  if (before.redeeming !== after.redeeming) {
    lines.push(after.redeeming ? '開放折抵' : '關閉折抵:點數會保留,但暫時不能用')
  }
  if (before.spendPerPoint !== after.spendPerPoint) {
    lines.push(`每滿 ${before.spendPerPoint} 元得 1 點 → 每滿 ${after.spendPerPoint} 元得 1 點`)
  }
  if (before.redeemPoints !== after.redeemPoints || before.redeemAmount !== after.redeemAmount) {
    lines.push(`${before.redeemPoints} 點折 ${before.redeemAmount} 元 → ${after.redeemPoints} 點折 ${after.redeemAmount} 元`)
    if (totalPoints > 0) {
      const worth = (rule) => money(Math.floor(totalPoints / rule.redeemPoints) * rule.redeemAmount)
      lines.push(`會員手上共有 ${totalPoints} 點,最多可折抵的金額會從 ${worth(before)} 變成 ${worth(after)}`)
    }
  }
  return lines
}
