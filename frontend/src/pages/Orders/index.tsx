import { useEffect, useState } from 'react'
import { Table, Input, Tabs, Typography } from 'antd'
import api from '../../api/client'
import type { OrderDetail } from '../../api/types'

const { Title } = Typography
const { Search } = Input

export default function Orders() {
  const [data, setData] = useState<OrderDetail[]>([])
  const [loading, setLoading] = useState(false)
  const [status, setStatus] = useState('all')
  const [search, setSearch] = useState('')

  const fetchData = () => {
    setLoading(true)
    let params: Record<string, string> = { limit: '50', order: 'created_at.desc' }
    if (status !== 'all') params['status'] = `eq.${status}`
    if (search) params['customer_name'] = `ilike.*${search}*`

    api.get<OrderDetail[]>('/v_order_details', { params })
      .then(res => setData(res.data))
      .finally(() => setLoading(false))
  }

  useEffect(() => { fetchData() }, [status])

  const columns = [
    { title: 'Order ID', dataIndex: 'ORDER_ID', key: 'id', render: (v: any) => Number(v) },
    { title: 'Customer', dataIndex: 'CUSTOMER_NAME', key: 'customer' },
    { title: 'Product', dataIndex: 'PRODUCT_NAME', key: 'product' },
    { title: 'Qty', dataIndex: 'QUANTITY', key: 'qty', render: (v: any) => Number(v) },
    { title: 'Subtotal', dataIndex: 'SUBTOTAL', key: 'total', render: (v: any) => `¥${Number(v).toFixed(2)}` },
    { title: 'Date', dataIndex: 'CREATED_AT', key: 'date' },
    { title: 'Status', dataIndex: 'STATUS', key: 'status',
      render: (v: any) => {
        const color: Record<string, string> = { pending: 'orange', shipped: 'blue', delivered: 'green', cancelled: 'red' }
        return <span style={{ color: color[v] || '#94a3b8', fontWeight: 600 }}>{v}</span>
      }
    },
  ]

  const tabItems = [
    { key: 'all', label: 'All' },
    { key: 'pending', label: 'Pending' },
    { key: 'shipped', label: 'Shipped' },
    { key: 'delivered', label: 'Delivered' },
    { key: 'cancelled', label: 'Cancelled' },
  ]

  return (
    <div>
      <Title level={3} style={{ color: '#e2e8f0' }}>Orders</Title>
      <div style={{ display: 'flex', gap: 16, marginBottom: 16 }}>
        <Search
          placeholder="Search by customer name"
          allowClear
          onSearch={(v) => { setSearch(v); fetchData() }}
          style={{ width: 300 }}
        />
      </div>
      <Tabs activeKey={status} onChange={setStatus} items={tabItems} />
      <Table
        dataSource={data}
        columns={columns}
        rowKey={(r) => `${r.ORDER_ID}-${r.PRODUCT_NAME}`}
        loading={loading}
        size="small"
      />
    </div>
  )
}
