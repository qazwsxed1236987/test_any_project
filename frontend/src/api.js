// 所有跟後端溝通的程式集中在這裡,對照後端 internal/httpapi/router.go。
// 登入用的 cookie 由瀏覽器自動帶上,程式讀不到也不需要處理。

let onUnauthorized = () => {}
export const setUnauthorizedHandler = (handler) => (onUnauthorized = handler)

async function request(method, path, body) {
  const options = { method, headers: {} }
  if (method !== 'GET') {
    // 後端要求所有寫入請求都是 JSON
    options.headers['Content-Type'] = 'application/json'
    options.body = JSON.stringify(body ?? {})
  }

  let response
  try {
    response = await fetch('/api' + path, options)
  } catch {
    throw new Error(
      method === 'GET'
        ? '無法連線到伺服器'
        : '連線中斷,請先重新整理確認是否已送出,避免重複操作',
    )
  }
  if (response.status === 204) return null

  const data = await response.json().catch(() => null)
  if (!response.ok) {
    // 登入過期:回到登入畫面(登入本身的 401 只是密碼錯誤)
    if (response.status === 401 && path !== '/auth/login') onUnauthorized()
    // 附上狀態碼,呼叫端才分得出「找不到」和其他錯誤
    throw Object.assign(new Error(data?.error || `伺服器錯誤(${response.status})`), { status: response.status })
  }
  return data
}

export const api = {
  authStatus: () => request('GET', '/auth/status'),
  setup: (form) => request('POST', '/auth/setup', form),
  login: (username, password) => request('POST', '/auth/login', { username, password }),
  logout: () => request('POST', '/auth/logout'),
  changePassword: (current, next) => request('PUT', '/auth/password', { current, next }),
  users: () => request('GET', '/users'),
  saveUser: ({ id, ...user }) =>
    id ? request('PUT', `/users/${id}`, user) : request('POST', '/users', user),
  backups: () => request('GET', '/backups'),
  runBackup: () => request('POST', '/backups'),

  menu: () => request('GET', '/menu'),
  saveMenuItem: ({ id, ...item }) =>
    id ? request('PUT', `/menu/items/${id}`, item) : request('POST', '/menu/items', item),

  tables: () => request('GET', '/tables'),
  saveTable: ({ id, ...table }) =>
    id ? request('PUT', `/tables/${id}`, table) : request('POST', '/tables', table),
  setTableState: (id, state) => request('PUT', `/tables/${id}/state`, { state }),

  openOrders: () => request('GET', '/orders?status=open'),
  order: (id) => request('GET', `/orders/${id}`),
  createOrder: (order) => request('POST', '/orders', order),
  addItems: (id, items) => request('POST', `/orders/${id}/items`, { items }),
  setItemStatus: (orderId, itemId, status) =>
    request('PUT', `/orders/${orderId}/items/${itemId}/status`, { status }),
  moveTable: (orderId, tableId) => request('PUT', `/orders/${orderId}/table`, { tableId }),
  checkout: (orderId, payment) => request('POST', `/orders/${orderId}/checkout`, payment),
  cancelOrder: (orderId) => request('POST', `/orders/${orderId}/cancel`),
  kitchen: () => request('GET', '/kitchen'),

  loyalty: () => request('GET', '/loyalty'),
  saveLoyalty: (rule) => request('PUT', '/loyalty', rule),
  findMember: (phone) => request('GET', `/members/lookup?${new URLSearchParams({ phone })}`),
  joinMember: (member) => request('POST', '/members', member),
  // 帶入集點方案時,會用它估算會員手上的點數最多可以折抵幾元
  memberSummary: ({ spendPerPoint, redeemPoints, redeemAmount } = {}) =>
    request('GET', '/members/summary' + (spendPerPoint ? `?${new URLSearchParams({ spendPerPoint, redeemPoints, redeemAmount })}` : '')),
  members: (q) => request('GET', `/members?${new URLSearchParams({ q })}`),
  saveMember: (id, member) => request('PUT', `/members/${id}`, member),
  deleteMember: (id) => request('DELETE', `/members/${id}`),
  // 一位會員最新的資料與點數紀錄
  memberDetail: (id) => request('GET', `/members/${id}/points`),
  adjustPoints: (id, change) => request('POST', `/members/${id}/points`, change),

  salesReport: (from, to) => request('GET', `/reports/sales?${new URLSearchParams({ from, to })}`),
  salesCsvUrl: (from, to) => `/api/reports/sales.csv?${new URLSearchParams({ from, to })}`,
}
