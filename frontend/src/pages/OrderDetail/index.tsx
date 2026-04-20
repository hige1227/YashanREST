import { useEffect, useState } from 'react'
import { Card, Descriptions, Table, Typography, Button } from 'antd'
import { useParams, useNavigate } from 'react-router-dom'
import { ArrowLeftOutlined } from '@ant-design/icons'
import api from '../../api/client'
import type { OrderDetail } from '../../api/types'

const { Title } = Typography

export default function OrderDetail() {
  const { id } = useParams<{ id: string }>()
  const [items, setItems] = useState<OrderDetail[]>([])
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  useEffect(() => {
    if (!id) return
    setLoading(true)
    api.get<OrderDetail[]>('/v_order_details', { params: { order_id: `eq.${id}` } })
      .then(res => setItems(res.data))
      .finally(() => setLoading(false))
  }, [id])

  const order = items[0]

  const columns = [
    { title: 'Product', dataIndex: 'PRODUCT_NAME', key: 'product' },
    { title: 'SKU', dataIndex: 'SKU', key: 'sku' },
    { title: 'Quantity', dataIndex: 'QUANTITY', key: 'qty', render: (v: any) => Number(v) },
    { title: 'Unit Price', dataIndex: 'UNIT_PRICE', key: 'price', render: (v: any) => `$${Number(v).toFixed(2)}` },
    { title: 'Line Total', dataIndex: 'LINE_TOTAL', key: 'total', render: (v: any) => `$${Number(v).toFixed(2)}` },
  ]

  if (!order) return <div>{loading ? 'Loading...' : 'Order not found'}</div>

  return (
    <div>
      <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/orders')} style={{ marginBottom: 16 }}>Back</Button>
      <Title level={3}>Order #{id}</Title>
      <Card style={{ marginBottom: 16 }}>
        <Descriptions column={2}>
          <Descriptions.Item label="Customer">{order.CUSTOMER_NAME}</Descriptions.Item>
          <Descriptions.Item label="Country">{order.COUNTRY}</Descriptions.Item>
          <Descriptions.Item label="Region">{order.REGION_NAME}</Descriptions.Item>
          <Descriptions.Item label="Date">{order.ORDER_DATE}</Descriptions.Item>
          <Descriptions.Item label="Status">
            <span style={{ fontWeight: 600 }}>{order.STATUS}</span>
          </Descriptions.Item>
          <Descriptions.Item label="Total Amount">${Number(order.TOTAL_AMOUNT).toFixed(2)}</Descriptions.Item>
        </Descriptions>
      </Card>
      <Title level={4}>Order Items</Title>
      <Table
        dataSource={items}
        columns={columns}
        rowKey={(r) => `${r.SKU}`}
        loading={loading}
        size="small"
        pagination={false}
      />
    </div>
  )
}
