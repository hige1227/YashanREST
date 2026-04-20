import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.response.use((response) => {
  const range = response.headers['content-range']
  if (range) {
    const [rangePart, total] = range.split('/')
    const [from, to] = rangePart.split('-').map(Number)
    ;(response as any).__pagination = { from, to, total: Number(total) }
  }
  return response
})

export const crud = {
  list: <T>(table: string, params?: Record<string, string>) =>
    api.get<T[]>(`/${table}`, { params }),
  get: <T>(table: string, id: string | number) =>
    api.get<T>(`/${table}/${id}`),
  create: <T>(table: string, data: Partial<T>) =>
    api.post<T>(`/${table}`, data),
  update: <T>(table: string, id: string | number, data: Partial<T>) =>
    api.patch<T>(`/${table}?id=eq.${id}`, data),
  delete: (table: string, id: string | number) =>
    api.delete(`/${table}?id=eq.${id}`),
}

export default api
