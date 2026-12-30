export const money = (n) => `$${Number(n || 0).toLocaleString('zh-TW')}`

// 字數算法和後端一致。'😀'.length 是 2,展開成陣列再數才是 1。
export const countChars = (text) => [...text].length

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

export const minutesSince = (time, now = Date.now()) =>
  Math.max(0, Math.floor((now - new Date(time).getTime()) / 60000))

// 營業日以台北時間為準(和後端預設時區一致)。en-CA 的格式剛好是 YYYY-MM-DD。
const dayFormat = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Taipei' })
export const today = () => dayFormat.format(new Date())

export function addDays(date, days) {
  const d = new Date(`${date}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}
