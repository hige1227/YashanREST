import { useEffect, useState } from 'react'
import { Outlet, Link, useLocation } from 'react-router-dom'
import { Layout } from 'antd'
import {
  DashboardOutlined,
  ShoppingCartOutlined,
  AppstoreOutlined,
  ThunderboltOutlined,
  DatabaseOutlined,
  ControlOutlined,
} from '@ant-design/icons'
import axios from 'axios'

const { Header, Sider, Content, Footer } = Layout

const groups = [
  {
    label: 'Business',
    items: [
      { key: '/', icon: <DashboardOutlined />, label: 'Dashboard' },
      { key: '/orders', icon: <ShoppingCartOutlined />, label: 'Orders' },
      { key: '/products', icon: <AppstoreOutlined />, label: 'Products' },
    ],
  },
  {
    label: 'Developer',
    items: [
      { key: '/playground', icon: <ThunderboltOutlined />, label: 'API Playground' },
      { key: '/schema', icon: <DatabaseOutlined />, label: 'Schema Explorer' },
      { key: '/system', icon: <ControlOutlined />, label: 'System' },
    ],
  },
]

export default function MainLayout() {
  const location = useLocation()
  const selectedKey = location.pathname.startsWith('/orders') ? '/orders' : location.pathname
  const [health, setHealth] = useState<{ status: string; db: string; version: string } | null>(null)

  useEffect(() => {
    const check = () => {
      axios.get('/health', { timeout: 3000 })
        .then(res => setHealth(res.data))
        .catch(() => setHealth(null))
    }
    check()
    const timer = setInterval(check, 30000)
    return () => clearInterval(timer)
  }, [])

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header
        style={{
          display: 'flex',
          alignItems: 'center',
          background: '#0f172a',
          padding: '0 24px',
          borderBottom: '1px solid #1e293b',
          height: 56,
          lineHeight: '56px',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <div
            style={{
              width: 32,
              height: 32,
              borderRadius: 8,
              background: 'linear-gradient(135deg, #00d4ff, #7c3aed)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontWeight: 900,
              fontSize: 16,
              color: '#fff',
            }}
          >
            Y
          </div>
          <div>
            <span style={{ color: '#00d4ff', fontSize: 16, fontWeight: 700, letterSpacing: 1 }}>
              YashanRest
            </span>
            <span style={{ color: '#475569', fontSize: 11, marginLeft: 8 }}>
              REST API Gateway for YashanDB
            </span>
          </div>
        </div>
        <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 16 }}>
          {health && health.db === 'connected' ? (
            <span style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 12 }}>
              <span className="status-dot" />
              <span style={{ color: '#22c55e' }}>
                {health.version}
              </span>
            </span>
          ) : (
            <span style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 12 }}>
              <span className="status-dot offline" />
              <span style={{ color: '#475569' }}>Disconnected</span>
            </span>
          )}
          <span
            style={{
              color: '#7c3aed',
              fontSize: 10,
              border: '1px solid #7c3aed',
              padding: '2px 8px',
              borderRadius: 4,
              fontWeight: 600,
              letterSpacing: 1,
            }}
          >
            v1.0
          </span>
        </div>
      </Header>
      <Layout>
        <Sider
          width={200}
          theme="dark"
          breakpoint="md"
          collapsedWidth={0}
          style={{
            background: '#0f172a',
            borderRight: '1px solid #1e293b',
          }}
        >
          <div style={{ padding: '16px 0 0' }}>
            {groups.map(group => (
              <div key={group.label}>
                <div style={{
                  padding: '8px 16px 6px',
                  color: '#64748b',
                  fontSize: 10,
                  textTransform: 'uppercase',
                  letterSpacing: 2,
                  fontWeight: 600,
                }}>
                  {group.label}
                </div>
                {group.items.map(item => {
                  const active = selectedKey === item.key
                  return (
                    <Link
                      key={item.key}
                      to={item.key}
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 10,
                        padding: '10px 16px',
                        color: active ? '#00d4ff' : '#94a3b8',
                        background: active ? 'rgba(0, 212, 255, 0.08)' : 'transparent',
                        borderLeft: active ? '2px solid #00d4ff' : '2px solid transparent',
                        textDecoration: 'none',
                        fontSize: 13,
                        fontWeight: active ? 600 : 400,
                        transition: 'all 0.15s',
                      }}
                    >
                      <span style={{ fontSize: 16 }}>{item.icon}</span>
                      {item.label}
                    </Link>
                  )
                })}
              </div>
            ))}
          </div>
        </Sider>
        <Layout style={{ padding: '0 16px', background: '#0a0e1a' }}>
          <Content
            style={{
              padding: 20,
              margin: 0,
              background: 'transparent',
              marginTop: 16,
              minHeight: 280,
            }}
          >
            <Outlet />
          </Content>
          <Footer style={{ textAlign: 'center', color: '#334155', fontSize: 11, background: 'transparent' }}>
            YashanRest &copy;2026 &mdash; YashanDB RESTful API Gateway &mdash; Built with Go + React
          </Footer>
        </Layout>
      </Layout>
    </Layout>
  )
}
