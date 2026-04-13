# YashanREST 技术设计文档

> 类 PostgREST 轻量中间件 + React 前端 + YashanDB 后端

## 1. 项目目标

构建一个自研的轻量 HTTP-to-SQL 中间件，连接崖山数据库(YashanDB)，自动将数据库表/视图暴露为 RESTful API。配合 React 前端演示"零后端代码"的全栈开发模式。

**核心价值主张**：定义好数据库视图 → 自动获得 API → 前端直接消费，无需编写 Controller/Service/DAO。

## 2. 系统架构

```
┌──────────────────┐     HTTP/JSON      ┌─────────────────┐    YashanDB Python Driver    ┌──────────┐
│   React SPA      │  ◄──────────────►  │   YashanREST    │  ◄────────────────────────► │ YashanDB │
│   :5173          │                    │   (FastAPI)     │                              │  :1688   │
│                  │                    │   :8000         │                              │          │
│ React 18         │                    │ Python 3.11+   │                              │ JDBC/    │
│ TypeScript       │                    │ FastAPI         │                              │ Python   │
│ Ant Design 5     │                    │ SQLAlchemy      │                              │ Driver   │
│ Vite 6           │                    │                 │                              │          │
└──────────────────┘                    └─────────────────┘                              └──────────┘
```

Vite 开发服务器代理 `/api` → `http://localhost:8000`。

## 3. 技术选型

| 层 | 技术 | 版本 | 选型理由 |
|---|---|---|---|
| **数据库** | YashanDB | 23.x | 目标国产数据库 |
| **中间件** | Python + FastAPI | 3.11+ / 0.115+ | 异步高性能，自动生成 OpenAPI 文档 |
| **ORM/连接** | SQLAlchemy 2.0 + yashandb-python | 2.0+ | Schema 自省能力成熟，支持方言扩展 |
| **前端** | React + TypeScript | 18 / 5.x | 生态成熟，类型安全 |
| **构建工具** | Vite | 6.x | 快速 HMR，开箱即用 |
| **UI 组件库** | Ant Design | 5.x | 企业级组件，表格/表单/图表开箱即用 |
| **图表** | @ant-design/charts | 2.x | Ant Design 生态，基于 G2 |
| **HTTP 客户端** | Axios | 1.x | 拦截器、取消请求、类型推导 |
| **路由** | React Router | 7.x | 声明式路由 |
| **状态管理** | Zustand | 5.x | 轻量，无 boilerplate |
| **认证** | PyJWT + httpOnly Cookie | - | 轻量 JWT 方案 |

## 4. 数据库设计 (YashanDB)

沿用 Phase 1A 的充电宝海外销售场景，简化为 5 张表 + 3 个视图。

### 4.1 表结构

```sql
-- 客户表
CREATE TABLE customers (
    id          BIGINT PRIMARY KEY,
    name        VARCHAR(200) NOT NULL,
    country     VARCHAR(100),
    region      VARCHAR(100),
    contact_email VARCHAR(200),
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 产品表
CREATE TABLE products (
    id          BIGINT PRIMARY KEY,
    name        VARCHAR(200) NOT NULL,
    category    VARCHAR(100),
    capacity_mah INTEGER,
    price       DECIMAL(10,2),
    status      VARCHAR(20) DEFAULT 'active'
);

-- 订单表
CREATE TABLE orders (
    id          BIGINT PRIMARY KEY,
    customer_id BIGINT REFERENCES customers(id),
    order_date  DATE,
    status      VARCHAR(20),  -- pending/shipped/delivered/cancelled
    total_amount DECIMAL(12,2)
);

-- 订单明细表
CREATE TABLE order_items (
    id          BIGINT PRIMARY KEY,
    order_id    BIGINT REFERENCES orders(id),
    product_id  BIGINT REFERENCES products(id),
    quantity    INTEGER,
    unit_price  DECIMAL(10,2)
);

-- 地区表 (辅助)
CREATE TABLE regions (
    code        VARCHAR(10) PRIMARY KEY,
    name_en     VARCHAR(100),
    name_cn     VARCHAR(100),
    continent   VARCHAR(50)
);
```

### 4.2 视图 (自动暴露为 API)

```sql
-- 订单明细视图 (核心查询)
CREATE VIEW v_order_details AS
SELECT o.id AS order_id, o.order_date, o.status, o.total_amount,
       c.name AS customer_name, c.country,
       p.name AS product_name, p.category,
       oi.quantity, oi.unit_price, (oi.quantity * oi.unit_price) AS line_total
FROM orders o
JOIN customers c ON o.customer_id = c.id
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON oi.product_id = p.id;

-- 月度销售汇总
CREATE VIEW v_monthly_sales AS
SELECT TO_CHAR(o.order_date, 'YYYY-MM') AS month,
       COUNT(DISTINCT o.id) AS order_count,
       SUM(oi.quantity) AS total_qty,
       SUM(oi.quantity * oi.unit_price) AS revenue
FROM orders o JOIN order_items oi ON o.order_id = oi.id
GROUP BY TO_CHAR(o.order_date, 'YYYY-MM');

-- 产品排名
CREATE VIEW v_product_ranking AS
SELECT p.name, p.category, SUM(oi.quantity) AS total_sold,
       SUM(oi.quantity * oi.unit_price) AS revenue
FROM products p JOIN order_items oi ON oi.product_id = p.id
GROUP BY p.id, p.name, p.category
ORDER BY revenue DESC;
```

## 5. YashanREST 中间件设计

### 5.1 目录结构

```
yashanrest/
├── app/
│   ├── main.py              # FastAPI 入口
│   ├── config.py            # 配置 (DB连接、端口等)
│   ├── db/
│   │   ├── engine.py        # SQLAlchemy 引擎 + YashanDB 连接
│   │   ├── introspect.py    # Schema 自省 (表/视图/列/关系)
│   │   └── query.py         # SQL 构建器 (SELECT/INSERT/UPDATE/DELETE)
│   ├── router/
│   │   ├── auto.py          # 自动 CRUD 路由 (核心)
│   │   ├── rpc.py           # 存储过程/函数调用
│   │   └── schema_api.py    # /schema 端点 (查看可用表/视图)
│   ├── auth/
│   │   ├── jwt.py           # JWT 签发/验证
│   │   └── roles.py         # 角色权限映射
│   └── middleware/
│       └── error_handler.py # 统一错误处理
├── tests/
├── pyproject.toml
└── Dockerfile
```

### 5.2 核心 API 契约

```
GET    /{table_or_view}              列表查询 (支持过滤/排序/分页)
GET    /{table_or_view}?select=col1,col2   字段选择
GET    /{table_or_view}?status=eq.shipped  过滤 (eq/ne/gt/lt/like/in)
GET    /{table_or_view}?order=created_at.desc&limit=10&offset=0
GET    /{table_or_view}/{id}         单条查询
POST   /{table_or_view}              新增
PATCH  /{table_or_view}/{id}         更新
DELETE /{table_or_view}/{id}         删除
POST   /rpc/{function_name}          调用存储函数
GET    /schema                       查看所有可用资源及其字段
```

### 5.3 Schema 自省流程

```
启动 → 连接 YashanDB
     → 查询 information_schema.tables (获取表/视图列表)
     → 查询 information_schema.columns (获取列定义)
     → 查询 information_schema.table_constraints + key_column_usage (获取主键/外键)
     → 构建 SchemaCache (内存字典)
     → 为每个表/视图注册 FastAPI 路由
     → 定时刷新 (可配置间隔)
```

### 5.4 SQL 构建规则

```
HTTP 请求参数 → SQL 子句映射：

select=col1,col2        → SELECT col1, col2
status=eq.shipped       → WHERE status = 'shipped'
price=gt.100            → WHERE price > 100
name=like.*power*       → WHERE name LIKE '%power%'
id=in.1,2,3             → WHERE id IN (1,2,3)
order=created_at.desc   → ORDER BY created_at DESC
limit=10                → LIMIT 10 (或 ROWNUM，视方言)
offset=20               → OFFSET 20
```

## 6. React 前端设计

### 6.1 目录结构

```
frontend/
├── src/
│   ├── main.tsx
│   ├── App.tsx
│   ├── api/
│   │   ├── client.ts         # Axios 实例 (baseURL=/api)
│   │   └── types.ts          # API 响应类型
│   ├── pages/
│   │   ├── Dashboard.tsx     # 仪表盘 (月度销售趋势 + 区域分布)
│   │   ├── OrderList.tsx     # 订单列表 (Ant Design Table + 筛选)
│   │   ├── OrderDetail.tsx   # 订单详情
│   │   └── Products.tsx      # 产品查询
│   ├── components/
│   │   ├── AppLayout.tsx     # 全局布局 (Ant Design Layout + Sider)
│   │   └── StatCard.tsx      # 统计卡片
│   ├── store/
│   │   └── useAppStore.ts    # Zustand 全局状态
│   └── router.tsx            # React Router 配置
├── package.json
├── tsconfig.json
├── vite.config.ts
└── Dockerfile
```

### 6.2 页面规划

| 页面 | 路由 | 核心 API 调用 | 主要组件 |
|---|---|---|---|
| Dashboard | `/` | `GET /v_monthly_sales`, `GET /v_product_ranking` | Card, Line/Bar Chart |
| 订单列表 | `/orders` | `GET /v_order_details?limit=20&offset=0` | Table, Input.Search, Select |
| 订单详情 | `/orders/:id` | `GET /v_order_details?order_id=eq.{id}` | Descriptions, Table |
| 产品查询 | `/products` | `GET /products?select=...&status=eq.active` | Table, Tag, InputNumber |

### 6.3 Vite 代理配置

```typescript
// vite.config.ts
export default defineConfig({
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8000',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, ''),
      },
    },
  },
});
```

## 7. Docker Compose 编排

```yaml
services:
  yashandb:
    image: yashandb/yashandb:23.3          # 需确认官方镜像名
    ports: ["1688:1688"]
    environment:
      YAS_USER: sys
      YAS_PASSWORD: yasdb_123
    volumes:
      - ./sql/init:/docker-entrypoint-initdb.d  # 建表脚本

  yashanrest:
    build: ./yashanrest
    ports: ["8000:8000"]
    environment:
      DATABASE_URL: yashandb://sys:yasdb_123@yashandb:1688/yashan
      SCHEMA: sales
      SCHEMA_CACHE_TTL: 300
    depends_on: [yashandb]

  frontend:
    build: ./frontend
    ports: ["5173:5173"]
    depends_on: [yashanrest]
```

> **注意**：YashanDB 的 Docker 镜像和初始化脚本挂载方式需根据官方文档确认，可能与 PostgreSQL 的 entrypoint 不同。

## 8. 实施阶段

| 阶段 | 内容 | 产出 |
|---|---|---|
| **P0: 环境验证** | YashanDB Docker 部署、Python 连接测试、Schema 自省 POC | 能读出表/视图列表 |
| **P1: 中间件 MVP** | GET 列表/单条 + 过滤/排序/分页 | `curl /v_order_details?limit=5` 可用 |
| **P2: CRUD 补全** | POST/PATCH/DELETE + 事务 + 错误处理 | 完整 CRUD API |
| **P3: React 前端** | 4 个页面 + 布局 + 图表 | 完整 SPA |
| **P4: 认证+文档** | JWT 登录 + Swagger UI + OpenAPI Schema | 生产就绪 |

## 9. 关键风险与应对

| 风险 | 影响 | 应对 |
|---|---|---|
| YashanDB Python 驱动不成熟 | 连接/自省可能异常 | 备选：通过 JDBC 桥接 (jpype) 或使用 ODBC |
| `information_schema` 差异 | Schema 自省 SQL 需适配 | 先用 DatabaseMetaData 接口兜底 |
| 分页语法差异 | LIMIT/OFFSET 可能不支持 | 封装方言层，适配 ROWNUM 或游标分页 |
| Docker 镜像获取 | 官方可能不提供公开镜像 | 使用 RPM/DEB 安装或申请开发者版 |
