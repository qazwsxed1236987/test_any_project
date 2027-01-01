export const money = (n) => `$${Number(n || 0).toLocaleString('zh-TW')}`

export const tableStatus = { free: '空桌', occupied: '用餐中', reserved: '已保留', cleaning: '清潔中' }
export const itemStatus = {
  pending: '待製作',
  cooking: '製作中',
  ready: '可出餐',
  served: '已出餐',
  cancelled: '已取消',
}
export const orderType = { dine_in: '內用', takeout: '外帶' }
export const paymentMethod = { cash: '現金', card: '刷卡', mobile: '行動支付' }
export const pointKind = { earn: '消費集點', redeem: '結帳折抵', adjust: '店長調整' }

// 0900000001 → 0900-000-001,和客人核對時比較好念
export const phone = (number) => number.replace(/^(\d{4})(\d{3})(\d{3})$/, '$1-$2-$3')

export const minutesSince = (time, now = Date.now()) =>
  Math.max(0, Math.floor((now - new Date(time).getTime()) / 60000))

// 營業日以台北時間為準(和後端預設時區一致)。en-CA 的格式剛好是 YYYY-MM-DD。
const dayFormat = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Taipei' })
export const today = () => dayFormat.format(new Date())

const dateTimeFormat = new Intl.DateTimeFormat('zh-TW', {
  timeZone: 'Asia/Taipei', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23',
})
export const dateTime = (time) => dateTimeFormat.format(new Date(time))

export function addDays(date, days) {
  const d = new Date(`${date}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}
