# Phase 1A 技术总结：充电宝海外销售平台

> PostgreSQL + PostgREST + Vue 3 — 零 Java 代码全栈演示

## 1. 项目定位

本项目是 PG 赋能计划（pg-empowerment）Phase 1A 的核心交付物，旨在证明：

**DBA 通过 PostgreSQL 生态工具，可以帮业务团队省掉整个后端开发层。**

传统开发一个带看板、订单管理、产品查询的销售平台，后端至少需要 2000+ 行 Java 代码（Controller / Service / DAO / DTO）。本 Demo 使用 PG + PostgREST 实现了相同功能，**后端 Java 代码为 0 行**。

## 2. 架构概览

```
┌─────────────┐     ┌──────────────┐     ┌──────────────────┐
│  Vue 3 前端  │────▶│   Nginx      │────▶│   PostgREST v12  │
│  Element Plus│     │  (反向代理)   │     │  (HTTP → SQL)    │
│  ECharts     │     │  /api/ → :3000│    │                  │
└─────────────┘     └──────────────┘     └────────┬─────────┘
                                                   │
                                          ┌────────▼─────────┐
                                          │  PostgreSQL 16   │
                                          │  pgvector        │
                                          │  pg_trgm         │
                                          │  pg_stat_stmts   │
                                          └──────────────────┘
```

### 服务清单

| 服务 | 镜像 | 端口 | 作用 |
|------|------|------|------|
| postgres | pgvector/pgvector:pg16 | 5433:5432 | 数据库 |
| postgrest | postgrest/postgrest:v12.2.3 | 3001:3000 | 自动 REST API |
| frontend | 自建 (Node build + Nginx) | 80:80 | 前端 + 反向代理 |
| swagger | swaggerapi/swagger-ui | 8080:8080 | API 文档可视化 |

一键启动：

```bash
cd docs/pg-empowerment/phase1a-postgrest-demo
docker compose up -d --build
```

## 3. PostgREST 工作原理

PostgREST 是一个用 Haskell 编写的轻量级 Web 服务，核心原理如下：

### 3.1 Schema 内省

启动时读取 PostgreSQL 的系统目录（`pg_catalog` / `information_schema`），获取：

- 所有表和视图的结构（列名、数据类型）
- 主键和唯一约束
- 外键关系（用于自动 JOIN）
- 角色权限（GRANT/REVOKE）

在内存中构建 Schema Cache，作为 HTTP → SQL 翻译的基础。

### 3.2 URL → SQL 自动翻译

PostgREST 将 URL 参数翻译为标准 SQL，并做类型检查和参数化查询（防 SQL 注入）：

| URL 参数 | 生成的 SQL | 说明 |
|----------|-----------|------|
| `?status=eq.shipped` | `WHERE status = 'shipped'` | 等值过滤 |
| `?price=gt.100` | `WHERE price > 100` | 范围过滤（知道 price 是 numeric） |
| `?name=like.*solar*` | `WHERE name LIKE '%solar%'` | 模糊搜索 |
| `?order=date.desc` | `ORDER BY date DESC` | 排序 |
| `?limit=10&offset=20` | `LIMIT 10 OFFSET 20` | 分页 |
| `?select=id,name,customers(country)` | `SELECT ... JOIN customers ...` | 自动关联 |

### 3.3 表/视图 → API 端点

- **TABLE** → 自动生成 GET / POST / PATCH / DELETE
- **VIEW** → 只生成 GET（视图默认只读）
- **VIEW + INSTEAD OF 触发器** → 也支持写入

本 Demo 使用 6 个 SQL 视图暴露分析接口，PostgREST 自动为每个视图生成 GET 端点。

### 3.4 权限模型

PostgREST 不自己做权限，完全依赖 PG 原生 ROLE 体系：

```sql
-- 匿名角色：只读
CREATE ROLE web_anon NOLOGIN;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO web_anon;

-- 认证角色：可读写（本 Demo 未使用）
CREATE ROLE web_user NOLOGIN;
GRANT ALL ON orders TO web_user;
```

`GRANT SELECT` = 只读 API，不需要应用层鉴权代码。

### 3.5 分页与计数

使用 HTTP 标准 `Content-Range` 头返回总数：

```
请求：GET /orders?limit=10&offset=0
       Prefer: count=exact

响应头：Content-Range: 0-9/50    ← 共 50 条记录
```

底层使用 `COUNT(*) OVER()` 窗口函数，一次查询拿到数据和总数。

## 4. 核心 PG 特性展示

### 4.1 JSONB 灵活存储

产品的 specs 字段使用 JSONB 类型，不同品类充电宝存储完全不同的规格参数：

```sql
-- Slim 产品
{"capacity": "5000mAh", "weight": "113g", "ports": "USB-C", "thickness": "6.5mm"}

-- Solar 产品
{"capacity": "20000mAh", "solar_panel": "monocrystalline", "waterproof": "IP67"}

-- MagSafe 产品
{"capacity": "5000mAh", "magsafe_compatible": true, "wireless_power": "15W"}
```

传统方式需要 EAV 表（Entity-Attribute-Value）或大量可空字段。JSONB 方案无需 DDL 变更，可用 GIN 索引加速查询。

### 4.2 SQL 视图 + 窗口函数

6 个分析视图，0 行后端代码：

| 视图 | PG 特性 | 用途 |
|------|---------|------|
| `monthly_dashboard` | 物化视图 + 聚合函数 | 月度看板（预计算） |
| `country_sales_ranking` | `RANK() OVER (PARTITION BY month)` | 国家销售排名 |
| `product_ranking` | `SUM() + GROUP BY` | 产品排行榜 |
| `order_details` | `JOIN + json_agg()` | 订单详情（含明细行聚合） |
| `channel_analysis` | `聚合 + GROUP BY` | 渠道分析 |
| `order_status_summary` | `COUNT + GROUP BY` | 订单状态汇总 |

关键示例——国家排名视图使用窗口函数：

```sql
CREATE VIEW country_sales_ranking AS
SELECT
  DATE_TRUNC('month', o.order_date)::date AS month,
  c.country,
  SUM(o.total_amount) AS monthly_sales,
  COUNT(*) AS order_count,
  RANK() OVER (
    PARTITION BY DATE_TRUNC('month', o.order_date)
    ORDER BY SUM(o.total_amount) DESC
  ) AS rank
FROM orders o
JOIN customers c ON o.customer_id = c.id
GROUP BY month, c.country;
```

### 4.3 物化视图

`monthly_dashboard` 使用物化视图预计算，适合数据量大但更新频率低的看板场景：

```sql
CREATE MATERIALIZED VIEW monthly_dashboard AS
SELECT ... FROM orders GROUP BY month;

-- 无锁刷新（不阻塞读查询）
REFRESH MATERIALIZED VIEW CONCURRENTLY monthly_dashboard;
```

## 5. 前端技术要点

### 5.1 技术栈

- **Vue 3** + Composition API (`<script setup>`)
- **Element Plus** — UI 组件库
- **ECharts** (vue-echarts) — 图表
- **vue-i18n v9** — 国际化
- **Vite 6** — 构建工具

### 5.2 国际化（i18n）

支持三种语言：英文（默认）、中文、巴西葡萄牙语。

实现要点：

- `src/locales/` 下 4 个文件：`en.js`、`zh-CN.js`、`pt-BR.js`、`index.js`
- 约 130 个翻译词条，覆盖所有页面
- Element Plus 组件（日期选择器、分页等）通过 `<el-config-provider>` 联动切换
- ECharts 图表标签在 `computed` 中调用 `t()`，语言切换时自动刷新
- 语言选择持久化到 `localStorage`

### 5.3 API 调用

前端所有 API 调用通过 `/api/` 前缀，Nginx 反向代理到 PostgREST：

```
前端请求：GET /api/orders?status=eq.shipped&limit=10
  ↓ Nginx 反向代理（去掉 /api 前缀）
PostgREST：GET /orders?status=eq.shipped&limit=10
  ↓ 翻译为 SQL
PG：SELECT * FROM orders WHERE status='shipped' LIMIT 10
```

## 6. 生产落地建议

### 6.1 外键约束

本 Demo 为展示 PostgREST Resource Embedding 能力定义了外键。**生产环境建议**：

- **不建外键约束**——避免高并发写入时的性能开销
- **使用 SQL 视图封装 JOIN 逻辑**——DBA 精确控制暴露数据
- 关联关系体现在字段设计和视图定义中，而非数据库约束

视图方案的优势：
- 可以只暴露需要的字段（安全）
- 可以内嵌业务过滤逻辑
- 不影响写入性能
- 对微服务/分库架构兼容

### 6.2 安全加固

| 项目 | Demo 状态 | 生产建议 |
|------|-----------|----------|
| API 认证 | 匿名访问 (web_anon) | 接入 JWT / OAuth，使用 PostgREST 的 jwt-secret 配置 |
| HTTPS | 无 | Nginx 配置 SSL 证书 |
| 行级安全 | 未启用 | 启用 PG RLS (Row Level Security)，按用户过滤数据 |
| 速率限制 | 无 | Nginx limit_req 或 API 网关 |
| PostgREST 暴露端口 | 3001 对外 | 生产环境仅 Nginx 可达，不对外暴露 |

### 6.3 性能优化

- 物化视图定期刷新（`pg_cron` 或定时任务）
- JSONB 字段建 GIN 索引
- `pg_stat_statements` 监控慢查询
- PostgREST `PGRST_DB_POOL` 根据连接数调优
- Nginx 启用 gzip 压缩和静态资源缓存

## 7. 演示数据

| 数据 | 数量 |
|------|------|
| 海外客户 | 20（覆盖 10 个国家） |
| 充电宝产品 | 15（9 个品类） |
| 订单 | 50 |
| 订单明细 | 100+ |
| 时间跨度 | 2025-10 ~ 2026-03 |

## 8. 核心数字

| 指标 | 传统 Spring Boot | 本 Demo |
|------|-------------------|---------|
| 后端 Java 代码 | ~2000+ 行 | **0 行** |
| Controller 方法 | 20+ 个 | **0 个** |
| API 端点 | 手写 | **自动生成 11 个** |
| 分析视图 | 后端计算 | **6 个 SQL 视图** |
| 部署步骤 | JDK + Maven + 打包 + Tomcat + ... | **docker compose up -d** |
| 国际化 | 手动集成 | **3 语支持** |
