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

// 收款失敗後要告訴店員的話。說錯的話,店員可能會向客人重複收錢,所以獨立出來測試。
//   error    後端回的錯誤;沒有 status 代表連線中斷,收款可能其實已經成功
//   order    失敗後重新讀到的訂單
//   before、after  失敗前後的小計與應收 { subtotal, due }
//   missing  用原本的號碼已經查不到的會員稱呼(店長剛刪除會員或改了號碼);查得到就是空字串
export function paymentFailure({ error, order, before, after, missing = '' }) {
  // 其實已經收款(回應在半路遺失,或別台裝置先收了),絕對不能叫店員再收一次
  if (!error.status || order.status !== 'open') return error.message
  const amount = `應收${after.due === before.due ? '仍是' : '改為'} ${money(after.due)},請確認後再收款`
  if (missing) return `${missing}的會員資料剛被修改或刪除,請重新查詢。${amount}`
  // 餐點有變動時,後端的訊息已經寫了新的金額
  if (after.subtotal !== before.subtotal || after.due === before.due) return error.message
  return `${error.message}。${amount}`
}

const ruleNumbers = ['spendPerPoint', 'redeemPoints', 'redeemAmount']

// 換算成回饋比例給店長看,打錯數字時一眼就看得出來。數字還沒填好時回傳空字串。
export function describeCashback(rule) {
  if (!ruleNumbers.every((key) => Number.isInteger(rule[key]) && rule[key] > 0)) return ''
  const spend = rule.spendPerPoint * rule.redeemPoints
  const percent = Math.round((rule.redeemAmount / spend) * 1000) / 10
  return `每花 ${money(spend)} 可以折 ${money(rule.redeemAmount)},大約回饋 ${percent || '不到 0.1'}%`
}

export const sameRule = (a, b) => ['earning', 'redeeming', ...ruleNumbers].every((key) => a[key] === b[key])

// 儲存前列出改了什麼。impact 是會員手上的點數,以及改之前、改之後最多可以折抵的金額;
// 點數不能合併使用,要每位會員分開算,所以金額由後端計算。
export function describeChanges(before, after, impact) {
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
    if (impact.points > 0) {
      lines.push(`會員手上共有 ${impact.points} 點,最多可折抵的金額會從 ${money(impact.before)} 變成 ${money(impact.after)}`)
    }
  }
  return lines
}
