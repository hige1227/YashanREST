import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: { 'Content-Type': 'application/json' },
})

// PostgREST returns total count in Content-Range header
api.interceptors.response.use((res) => {
  const range = res.headers['content-range']
  if (range) {
    const match = range.match(/(\d+)-(\d+)\/(\d+|\*)/)
    if (match) {
      res.total = match[3] === '*' ? null : parseInt(match[3])
    }
  }
  return res
})

// ========== Orders ==========
export function getOrders(params = {}) {
  const query = new URLSearchParams()
  query.set('select', '*,customers(name,country,channel)')
  query.set('order', 'order_date.desc')

  if (params.status) query.set('status', `eq.${params.status}`)
  if (params.country) query.set('customers.country', `eq.${params.country}`)
  if (params.dateFrom) query.set('order_date', `gte.${params.dateFrom}`)
  if (params.dateTo) query.append('order_date', `lte.${params.dateTo}`)
  if (params.keyword) query.set('order_no', `like.*${params.keyword}*`)

  const limit = params.pageSize || 20
  const offset = ((params.page || 1) - 1) * limit
  query.set('limit', limit)
  query.set('offset', offset)

  return api.get(`/orders?${query.toString()}`, {
    headers: { Prefer: 'count=exact' },
  })
}

export function getOrderDetail(id) {
  return api.get(`/order_details?id=eq.${id}`)
}

export function updateOrderStatus(id, status) {
  return api.patch(`/orders?id=eq.${id}`, { status })
}

// ========== Products ==========
export function getProducts(params = {}) {
  const query = new URLSearchParams()
  query.set('order', 'category,name')

  if (params.category) query.set('category', `eq.${params.category}`)
  if (params.keyword) query.set('name', `like.*${params.keyword}*`)
  if (params.status) query.set('status', `eq.${params.status}`)

  const limit = params.pageSize || 20
  const offset = ((params.page || 1) - 1) * limit
  query.set('limit', limit)
  query.set('offset', offset)

  return api.get(`/products?${query.toString()}`, {
    headers: { Prefer: 'count=exact' },
  })
}

export function getProductRanking(params = {}) {
  const query = new URLSearchParams()
  const orderBy = params.orderBy || 'total_revenue'
  query.set('order', `${orderBy}.desc`)
  if (params.category) query.set('category', `eq.${params.category}`)
  if (params.limit) query.set('limit', params.limit)
  return api.get(`/product_ranking?${query.toString()}`)
}

// ========== Dashboard / Analytics ==========
export function getMonthlyDashboard() {
  return api.get('/monthly_dashboard?order=month.desc&limit=12')
}

export function getCountryRanking(params = {}) {
  const query = new URLSearchParams()
  query.set('order', 'month.desc,rank')
  if (params.month) query.set('month', `eq.${params.month}`)
  return api.get(`/country_sales_ranking?${query.toString()}`)
}

export function getChannelAnalysis(params = {}) {
  const query = new URLSearchParams()
  query.set('order', 'month.desc')
  if (params.channel) query.set('channel', `eq.${params.channel}`)
  return api.get(`/channel_analysis?${query.toString()}`)
}

export function getOrderStatusSummary() {
  return api.get('/order_status_summary')
}

// ========== Customers ==========
export function getCustomers(params = {}) {
  const query = new URLSearchParams()
  query.set('order', 'country,name')
  if (params.country) query.set('country', `eq.${params.country}`)
  if (params.channel) query.set('channel', `eq.${params.channel}`)
  if (params.keyword) query.set('name', `like.*${params.keyword}*`)
  return api.get(`/customers?${query.toString()}`)
}

export default api
