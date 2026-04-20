# Phase 2：前端 SPA — 详细实施方案

> 目标：充电宝海外销售的可视化仪表盘，参考 `docs/yashanrest-design.md` 第 6 节。
> 预计工期：6 天

---

## 2.1 项目脚手架 [0.5天]

### 目标
搭建 React SPA 前端工程。

### 产出文件/目录
| 路径 | 说明 |
|------|------|
| `frontend/` | 前端工程根目录 |
| `frontend/package.json` | 依赖管理 |
| `frontend/vite.config.ts` | Vite 配置（含代理） |
| `frontend/tsconfig.json` | TypeScript 配置 |
| `frontend/src/api/client.ts` | API 客户端封装 |
| `frontend/src/api/types.ts` | 类型定义 |

### 2.1.1 技术栈

| 依赖 | 版本 | 用途 |
|------|------|------|
| React | 18.x | UI 框架 |
| TypeScript | 5.x | 类型安全 |
| Vite | 6.x | 构建工具 |
| Ant Design | 5.x | UI 组件库 |
| @ant-design/charts | 2.x | 图表（基于 G2Plot） |
| Axios | 1.x | HTTP 客户端 |
| React Router | 6.x | 路由 |
| Zustand | 5.x | 状态管理 |

### 2.1.2 Vite 代理配置

```typescript
// vite.config.ts
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/health': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
```

### 2.1.3 API 客户端

```typescript
// frontend/src/api/client.ts
import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
  headers: { 'Content-Type': 'application/json' },
})

// 响应拦截：PostgREST 风格 Content-Range 解析
api.interceptors.response.use((response) => {
  const range = response.headers['content-range']
  if (range) {
    // "0-19/100" → { from: 0, to: 19, total: 100 }
    const [rangePart, total] = range.split('/')
    const [from, to] = rangePart.split('-').map(Number)
    response.meta = { from, to, total: Number(total) }
  }
  return response
})

// 通用 CRUD 方法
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
```

### 2.1.4 类型定义

```typescript
// frontend/src/api/types.ts
export interface Region {
  id: number
  name: string
  code: string
  created_at: string
}

export interface Customer {
  id: number
  name: string
  country: string
  region_id: number
  contact_email: string
  created_at: string
}

export interface Product {
  id: number
  name: string
  sku: string
  capacity: string
  price: number
  weight_kg: number
  status: 'active' | 'discontinued'
  created_at: string
}

export interface Order {
  id: number
  customer_id: number
  region_id: number
  order_date: string
  status: 'pending' | 'shipped' | 'delivered' | 'cancelled'
  total_amount: number
  shipping_address: string
  notes: string
}

export interface OrderItem {
  id: number
  order_id: number
  product_id: number
  quantity: number
  unit_price: number
  line_total: number
}

// 视图类型
export interface OrderDetail {
  order_id: number
  customer_name: string
  country: string
  region_name: string
  product_name: string
  sku: string
  quantity: number
  unit_price: number
  line_total: number
  order_date: string
  status: string
  total_amount: number
}

export interface MonthlySale {
  month: string
  region: string
  order_count: number
  total_sales: number
  total_quantity: number
}

export interface ProductRanking {
  product_id: number
  product_name: string
  capacity: string
  total_sold: number
  total_revenue: number
  order_count: number
}
```

### 验证标准
```bash
cd frontend
npm install
npm run dev
# 浏览器打开 http://localhost:5173 → 看到空白页（正常）
# Vite 代理工作：fetch('/api/health') 返回 ok
```

---

## 2.2 四个核心页面 [4天]

### 2.2.1 Dashboard 首页 (`/`) [1.5天]

#### 数据源
| 数据 | API | 图表类型 |
|------|-----|----------|
| 月度销售趋势 | `GET /api/v_monthly_sales` | 折线图（按月） |
| 区域分布 | `GET /api/v_monthly_sales` | 饼图（按区域汇总） |
| 热销产品排行 | `GET /api/v_product_ranking?order=total_sold.desc&limit=10` | 横向柱状图 |
| 概览卡片 | 聚合计算 | Statistic 卡片 |

#### 组件结构
```
Dashboard/
├── index.tsx              — 主页面布局
├── SalesTrendChart.tsx    — 月度销售折线图
├── RegionPieChart.tsx     — 区域分布饼图
├── ProductRankChart.tsx   — 热销产品排行
└── OverviewCards.tsx       — 概览数据卡片
```

#### 布局
```
┌─────────────────────────────────────────┐
│  [总订单]  [总销售额]  [产品数]  [区域数] │  ← OverviewCards
├──────────────────────┬──────────────────┤
│                      │                  │
│   月度销售趋势折线图    │  区域分布饼图    │
│                      │                  │
├──────────────────────┴──────────────────┤
│                                         │
│        热销产品排行 TOP 10（柱状图）       │
│                                         │
└─────────────────────────────────────────┘
```

#### API 调用策略
- 页面加载时并行请求 3 个 API
- 使用 `Promise.all` 或 `React.Query` 管理 loading/error 状态
- 数据缓存 5 分钟（Zustand store 或 localStorage）

### 2.2.2 订单列表 (`/orders`) [1天]

#### 功能
- Ant Design Table 展示 `v_order_details`
- 搜索框：按客户名搜索
- 状态筛选：`pending/shipped/delivered/cancelled` Tab 切换
- 分页：复用 PostgREST 的 `limit/offset` + `Content-Range`
- 点击行跳转到订单详情

#### 组件结构
```
Orders/
├── index.tsx           — 主页面
├── OrderTable.tsx      — 表格组件
└── OrderFilters.tsx    — 筛选条件
```

#### API 调用
```typescript
// 基础查询
GET /api/v_order_details?limit=20&offset=0&order=order_date.desc

// 按状态筛选
GET /api/v_order_details?status=eq.shipped&limit=20&offset=0

// 按客户名搜索
GET /api/v_order_details?customer_name=ilike.*Acme*&limit=20
```

### 2.2.3 订单详情 (`/orders/:id`) [0.5天]

#### 功能
- 订单基本信息卡片（订单号、客户、日期、状态、总金额）
- 订单明细表格（产品、数量、单价、小计）

#### 组件结构
```
OrderDetail/
├── index.tsx           — 主页面
├── OrderInfo.tsx       — 订单信息卡片
└── OrderItems.tsx      — 明细表格
```

#### API 调用
```typescript
GET /api/v_order_details?order_id=eq.1
```

### 2.2.4 产品管理 (`/products`) [1天]

#### 功能
- 产品列表（Table）
- 新增产品（Modal 表单）
- 编辑产品（Modal 表单，复用新增表单）
- 删除产品（Popconfirm 确认）
- 状态切换（active/discontinued Tag）

#### 组件结构
```
Products/
├── index.tsx              — 主页面
├── ProductTable.tsx       — 产品列表
└── ProductFormModal.tsx   — 新增/编辑表单弹窗
```

#### API 调用
```typescript
// 列表
GET /api/products?order=id.asc&limit=20

// 新增
POST /api/products
Body: { name, sku, capacity, price, weight_kg, status }

// 编辑
PATCH /api/products?id=eq.1
Body: { name, price, ... }

// 删除
DELETE /api/products?id=eq.1
```

#### 表单字段
| 字段 | 组件 | 校验 |
|------|------|------|
| name | Input | 必填 |
| sku | Input | 必填，格式 `[A-Z]{2}-[0-9]{4}` |
| capacity | Select (5000/10000/20000/30000mAh) | 必填 |
| price | InputNumber | 必填，>0 |
| weight_kg | InputNumber | 选填，>0 |
| status | Select (active/discontinued) | 必填 |

### 验证标准
- Dashboard 显示图表，数据来自 YashanDB
- 订单列表可搜索、筛选、分页
- 订单详情显示完整信息
- 产品管理 CRUD 全部可用
- 操作后页面自动刷新

---

## 2.3 全局布局 [1.5天]

### 目标
Ant Design Layout 统一外观。

### 产出文件
| 路径 | 说明 |
|------|------|
| `frontend/src/App.tsx` | 根组件 + 路由 |
| `frontend/src/layouts/MainLayout.tsx` | 主布局 |
| `frontend/src/components/EnvBadge.tsx` | 环境标识 |
| `frontend/src/stores/app.ts` | 全局状态 |

### 2.3.1 布局结构

```
┌─────────────────────────────────────────────┐
│  YashanRest · 充电宝海外销售仪表盘  [Env]   │  ← Header
├──────┬──────────────────────────────────────┤
│      │                                      │
│ 📊   │                                      │
│ 仪表盘│          Content 区域                │
│      │                                      │
│ 📋   │                                      │
│ 订单  │                                      │
│      │                                      │
│ 📦   │                                      │
│ 产品  │                                      │
│      │                                      │
├──────┴──────────────────────────────────────┤
│  © 2026 YashanRest                          │  ← Footer
└─────────────────────────────────────────────┘
```

### 2.3.2 路由配置

```typescript
// App.tsx
<Routes>
  <Route element={<MainLayout />}>
    <Route path="/" element={<Dashboard />} />
    <Route path="/orders" element={<Orders />} />
    <Route path="/orders/:id" element={<OrderDetail />} />
    <Route path="/products" element={<Products />} />
  </Route>
</Routes>
```

### 2.3.3 环境标识

```typescript
// EnvBadge.tsx
// 根据当前 hostname 判断环境：
// localhost → Dev (蓝色)
// *.staging.* → Staging (橙色)
// 其他 → Prod (红色)
```

### 2.3.4 响应式侧边栏

- 桌面（≥768px）：固定侧边栏，宽度 200px
- 移动（<768px）：抽屉式侧边栏，点击触发

### 2.3.5 全局状态

```typescript
// stores/app.ts (Zustand)
interface AppState {
  sidebarCollapsed: boolean
  toggleSidebar: () => void
  env: 'dev' | 'staging' | 'prod'
}
```

### 2.3.6 构建与嵌入

**方案 A（推荐）：独立部署**
- 前端 `npm run build` → `dist/`
- Nginx 或 Gin 静态文件服务
- 前后端分离部署

**方案 B：嵌入到 Go 二进制**
- 使用 `go:embed` 将 `frontend/dist` 嵌入
- `router.go` 添加 `r.Static("/dashboard", "./frontend/dist")`
- `/console` 继续保留作为开发者工具

### 验证标准
- 浏览器打开 `http://localhost:5173` 看到完整仪表盘
- 侧边栏导航切换正常
- 响应式在手机宽度下正常
- 环境标识显示 "Dev"

---

## Phase 2 总体验收清单

- [ ] `npm run dev` 启动前端
- [ ] Dashboard 四个区域有数据和图表
- [ ] 订单列表搜索、筛选、分页工作
- [ ] 订单详情页正确展示
- [ ] 产品 CRUD 全部可用
- [ ] 侧边栏导航切换
- [ ] 移动端响应式正常
- [ ] Vite 代理正确转发 `/api` 请求
- [ ] `npm run build` 成功
