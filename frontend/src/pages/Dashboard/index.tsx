import { useEffect, useState } from 'react'
import { Row, Col, Card, Typography, Spin, Tag } from 'antd'
import {
  DollarOutlined,
  ShoppingCartOutlined,
  AppstoreOutlined,
  GlobalOutlined,
  RiseOutlined,
} from '@ant-design/icons'
import { Line, Pie, Bar } from '@ant-design/charts'
import api from '../../api/client'
import type { MonthlySale, ProductRanking, Product, Region } from '../../api/types'

const { Title, Text } = Typography

const COLORS = ['#00d4ff', '#7c3aed', '#22c55e', '#f59e0b', '#ef4444', '#ec4899']

export default function Dashboard() {
  const [loading, setLoading] = useState(true)
  const [monthlySales, setMonthlySales] = useState<MonthlySale[]>([])
  const [productRanking, setProductRanking] = useState<ProductRanking[]>([])
  const [stats, setStats] = useState({ orders: 0, sales: 0, products: 0, regions: 0 })

  useEffect(() => {
    Promise.all([
      api.get<MonthlySale[]>('/v_monthly_sales'),
      api.get<ProductRanking[]>('/v_product_ranking?order=total_sold.desc&limit=10'),
      api.get<any[]>('/v_order_details?select=order_id&limit=1000'),
      api.get<Product[]>('/products'),
      api.get<Customer[]>('/customers'),
    ]).then(([salesRes, rankRes, ordersRes, productsRes, customersRes]) => {
      setMonthlySales(salesRes.data)
      setProductRanking(rankRes.data)
      const uniqueOrders = new Set(ordersRes.data.map((o: any) => o.ORDER_ID || o.order_id))
      const totalSales = salesRes.data.reduce((sum, s) => sum + Number(s.TOTAL_AMOUNT || 0), 0)
      setStats({
        orders: uniqueOrders.size,
        sales: Math.round(totalSales * 100) / 100,
        products: productsRes.data.length,
        regions: customersRes.data.length,
      })
      setLoading(false)
    }).catch(() => setLoading(false))
  }, [])

  // Monthly sales line data
  const lineData = monthlySales.map(s => ({
    month: s.MONTH,
    value: Number(s.TOTAL_AMOUNT),
    region: s.CATEGORY,
  }))

  // Revenue by category pie data
  const categoryRevenue = monthlySales.reduce<Record<string, number>>((acc, s) => {
    const r = s.CATEGORY
    acc[r] = (acc[r] || 0) + Number(s.TOTAL_AMOUNT)
    return acc
  }, {})
  const pieData = Object.entries(categoryRevenue).map(([name, value]) => ({ name, value }))

  // Product ranking bar data
  const barData = productRanking.slice(0, 8).map(p => ({
    name: p.PRODUCT_NAME.length > 20 ? p.PRODUCT_NAME.slice(0, 18) + '...' : p.PRODUCT_NAME,
    value: Number(p.TOTAL_SOLD),
    revenue: Number(p.TOTAL_REVENUE),
  }))

  const statCards = [
    { title: 'Total Orders', value: stats.orders, icon: <ShoppingCartOutlined />, color: '#00d4ff' },
    { title: 'Total Revenue', value: `¥${stats.sales.toLocaleString()}`, icon: <DollarOutlined />, color: '#22c55e' },
    { title: 'Products', value: stats.products, icon: <AppstoreOutlined />, color: '#7c3aed' },
    { title: 'Customers', value: stats.regions, icon: <GlobalOutlined />, color: '#f59e0b' },
  ]

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', padding: 100 }}>
        <Spin size="large" />
      </div>
    )
  }

  return (
    <div>
      <div style={{ marginBottom: 24 }}>
        <Title level={3} style={{ marginBottom: 4 }}>
          <RiseOutlined style={{ marginRight: 8, color: '#00d4ff' }} />
          Dashboard
        </Title>
        <Text style={{ color: '#64748b' }}>Pet food order system overview</Text>
      </div>

      {/* Stat Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        {statCards.map((card) => (
          <Col span={6} key={card.title}>
            <Card
              style={{
                background: '#111827',
                border: '1px solid #1e293b',
                borderRadius: 12,
              }}
              styles={{ body: { padding: '20px 24px' } }}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div>
                  <div style={{ color: '#64748b', fontSize: 12, marginBottom: 8, textTransform: 'uppercase', letterSpacing: 1 }}>
                    {card.title}
                  </div>
                  <div style={{ fontSize: 28, fontWeight: 700, color: card.color, letterSpacing: -0.5 }}>
                    {card.value}
                  </div>
                </div>
                <div
                  style={{
                    width: 48,
                    height: 48,
                    borderRadius: 12,
                    background: `${card.color}15`,
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontSize: 22,
                    color: card.color,
                  }}
                >
                  {card.icon}
                </div>
              </div>
            </Card>
          </Col>
        ))}
      </Row>

      {/* Charts Row 1: Sales Trend + Region Pie */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col span={16}>
          <Card
            title={
              <span style={{ color: '#e2e8f0', fontSize: 14 }}>
                Monthly Sales Trend
                <Tag color="blue" style={{ marginLeft: 8 }}>By Category</Tag>
              </span>
            }
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ header: { borderBottom: '1px solid #1e293b' } }}
          >
            <Line
              data={lineData}
              xField="month"
              yField="value"
              colorField="region"
              height={300}
              style={{ lineWidth: 2 }}
              point={{ style: { r: 3 } }}
              color={COLORS}
              axis={{
                x: { title: false, labelAutoRotate: false },
                y: { title: 'Sales (¥)', labelFormatter: (v: string) => `¥${Number(v).toLocaleString()}` },
              }}
              interaction={{ tooltip: { marker: false } }}
            />
          </Card>
        </Col>
        <Col span={8}>
          <Card
            title={<span style={{ color: '#e2e8f0', fontSize: 14 }}>Revenue by Category</span>}
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ header: { borderBottom: '1px solid #1e293b' } }}
          >
            <Pie
              data={pieData}
              angleField="value"
              colorField="name"
              height={300}
              innerRadius={0.6}
              color={COLORS}
              label={{
                text: 'name',
                style: { fontWeight: 'bold', fill: '#e2e8f0', fontSize: 11 },
              }}
              legend={{
                color: {
                  position: 'bottom',
                  layout: { justifyContent: 'center' },
                },
              }}
              interaction={{ tooltip: { marker: false } }}
            />
          </Card>
        </Col>
      </Row>

      {/* Charts Row 2: Product Ranking */}
      <Row gutter={[16, 16]}>
        <Col span={24}>
          <Card
            title={
              <span style={{ color: '#e2e8f0', fontSize: 14 }}>
                Top Products by Sales Volume
                <Tag color="purple" style={{ marginLeft: 8 }}>TOP 8</Tag>
              </span>
            }
            style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12 }}
            styles={{ header: { borderBottom: '1px solid #1e293b' } }}
          >
            <Bar
              data={barData}
              xField="value"
              yField="name"
              height={320}
              color="#00d4ff"
              style={{ maxWidth: 28, radius: 4 }}
              axis={{
                x: { title: 'Units Sold', labelFormatter: (v: string) => Number(v).toLocaleString() },
                y: { title: false },
              }}
              label={{
                text: (d: any) => `${d.value} units`,
                style: { fill: '#94a3b8', fontSize: 11, textAlign: 'left' },
                position: 'right',
              }}
              interaction={{ tooltip: { marker: false } }}
            />
          </Card>
        </Col>
      </Row>
    </div>
  )
}
