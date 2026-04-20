import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { ConfigProvider, theme } from 'antd'
import MainLayout from './layouts/MainLayout'
import Dashboard from './pages/Dashboard'
import Orders from './pages/Orders'
import OrderDetail from './pages/OrderDetail'
import Products from './pages/Products'
import Playground from './pages/Playground'
import SchemaExplorer from './pages/Schema'
import System from './pages/System'

function App() {
  return (
    <ConfigProvider
      theme={{
        algorithm: theme.darkAlgorithm,
        token: {
          colorPrimary: '#00d4ff',
          colorBgContainer: '#111827',
          colorBgElevated: '#1e293b',
          colorBgLayout: '#0a0e1a',
          colorBorder: '#1e293b',
          colorBorderSecondary: '#1e293b',
          colorText: '#e2e8f0',
          colorTextSecondary: '#94a3b8',
          colorTextTertiary: '#64748b',
          borderRadius: 8,
          fontFamily: "'JetBrains Mono', 'SF Mono', 'Fira Code', monospace, system-ui, -apple-system, sans-serif",
        },
        components: {
          Menu: {
            darkItemBg: 'transparent',
            darkItemSelectedBg: 'rgba(0, 212, 255, 0.1)',
            darkItemHoverBg: 'rgba(0, 212, 255, 0.05)',
          },
          Layout: {
            headerBg: '#0f172a',
            siderBg: '#0f172a',
            bodyBg: '#0a0e1a',
          },
          Card: {
            colorBgContainer: '#111827',
          },
        },
      }}
    >
      <BrowserRouter>
        <Routes>
          <Route element={<MainLayout />}>
            <Route path="/" element={<Dashboard />} />
            <Route path="/orders" element={<Orders />} />
            <Route path="/orders/:id" element={<OrderDetail />} />
            <Route path="/products" element={<Products />} />
            <Route path="/playground" element={<Playground />} />
            <Route path="/schema" element={<SchemaExplorer />} />
            <Route path="/system" element={<System />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </ConfigProvider>
  )
}

export default App
