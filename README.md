# YashanRest

> YashanDB 的 PostgREST — 自动为 YashanDB 数据库生成 RESTful API。

YashanRest 是一个零配置的 REST API 网关，能够自动从 YashanDB 数据库 Schema 生成 RESTful API，无需编写任何后端代码。

## 功能亮点

- **零配置 CRUD** — 自动从数据库 Schema 生成 API（GET/POST/PATCH/DELETE）
- **PostgREST 风格查询** — 过滤、分页、排序、列选择
- **单行查询** — 通过主键直接获取记录 `GET /api/{table}/{id}`
- **存储过程 RPC** — `POST /api/rpc/{sp_name}` 调用存储过程
- **OpenAPI 自动文档** — `GET /api/docs` 生成完整 API 文档
- **开发者控制台** — 内置 Schema 浏览器、SQL Editor、API Explorer
- **审计日志** — 写操作自动记录审计日志
- **原生驱动** — 纯 Go 实现（syscall + yascli.dll），无 CGo、无 ODBC

## 快速开始

### Windows

```bash
# 1. 确保 YashanDB 已启动（Docker）
docker start yashandb || docker run -d --name yashandb -p 1688:1688 yashandb:yashandb-image-23.4.1.109-linux-x86_64

# 2. 配置环境
cp .env.example .env
# 编辑 .env 设置 YASDB_PASSWORD

# 3. 一键启动
start.bat
```

### Docker Compose (Linux)

```bash
docker compose up -d
```

### 手动启动

```bash
# 初始化 Demo 数据
go run ./cmd/initdb/

# 启动 API 服务
go run ./cmd/yashanrest/
```

## API 示例

```bash
# 健康检查
curl http://localhost:8080/health

# 查询所有客户
curl http://localhost:8080/api/customers

# 过滤 + 分页 + 排序
curl "http://localhost:8080/api/customers?country=eq.US&limit=10&order=name.asc"

# 列选择
curl "http://localhost:8080/api/customers?select=id,name"

# 单条记录（主键查询）
curl http://localhost:8080/api/customers/1

# 新增
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"id":100,"name":"Test Corp","country":"US","region_id":1}'

# 更新
curl -X PATCH "http://localhost:8080/api/customers?id=eq.100" \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Corp"}'

# 删除
curl -X DELETE "http://localhost:8080/api/customers?id=eq.100"

# 查询视图
curl http://localhost:8080/api/v_order_details?limit=5
curl http://localhost:8080/api/v_monthly_sales
curl http://localhost:8080/api/v_product_ranking?order=total_sold.desc&limit=10

# 存储过程 RPC
curl -X POST http://localhost:8080/api/rpc/sp_monthly_report \
  -H "Content-Type: application/json" \
  -d '{"p_month":"2026-03"}'

# 审计日志
curl http://localhost:8080/api/admin/audit?table=customers&limit=10
```

## 查询语法

| 参数 | 说明 | 示例 |
|------|------|------|
| `col=eq.val` | 等于 | `?country=eq.US` |
| `col=neq.val` | 不等于 | `?status=neq.cancelled` |
| `col=gt.val` | 大于 | `?price=gt.50` |
| `col=like.*pattern*` | 模糊匹配 | `?name=like.*Acme*` |
| `col=in.a,b,c` | 包含 | `?status=in.pending,shipped` |
| `limit=N` | 限制行数 | `?limit=20` |
| `offset=N` | 偏移行数 | `?offset=40` |
| `order=col.dir` | 排序 | `?order=name.asc` |
| `select=col1,col2` | 列选择 | `?select=id,name` |

## Demo 场景

项目包含一个充电宝海外销售的 Demo 数据库：

- **5 张表**: regions, customers, products, orders, order_items
- **3 个视图**: v_order_details, v_monthly_sales, v_product_ranking
- **25+ 条订单**: 跨月份、多区域、不同状态

## 技术架构

```
┌─────────────────────────────────────┐
│         HTTP API (Gin)              │
│  ┌──────────┬──────────┬──────────┐ │
│  │ Collection│  Write   │   RPC    │ │
│  │  (GET)   │(POST/PUT/│ (Stored  │ │
│  │          │ DELETE)  │ Procedure)│ │
│  └────┬─────┴────┬─────┴────┬─────┘ │
│       │          │          │        │
│  ┌────▼──────────▼──────────▼─────┐ │
│  │    Query Builder + Filters     │ │
│  └────────────┬───────────────────┘ │
│               │                      │
│  ┌────────────▼───────────────────┐ │
│  │   Schema Registry (Introspect) │ │
│  └────────────┬───────────────────┘ │
│               │                      │
│  ┌────────────▼───────────────────┐ │
│  │   Native YashanDB Driver       │ │
│  │   (syscall + yascli.dll/so)    │ │
│  └────────────┬───────────────────┘ │
└───────────────┼──────────────────────┘
                │
        ┌───────▼───────┐
        │   YashanDB    │
        └───────────────┘
```

## 目录结构

```
YashanRest/
├── cmd/
│   ├── yashanrest/     # 主程序
│   └── initdb/         # 数据初始化
├── internal/
│   ├── adapter/yashan/ # 原生 YashanDB 驱动
│   ├── api/            # HTTP 层 (路由、Handler、Console)
│   ├── config/         # 配置
│   ├── core/           # 引擎
│   ├── dbpool/         # 连接池
│   ├── introspection/  # Schema 自省
│   ├── middleware/      # 审计等中间件
│   └── query/          # 查询构建
├── sql/
│   ├── init/           # 建表 + 种子数据
│   └── audit/          # 审计表
├── start.bat           # Windows 一键启动
├── Dockerfile          # Docker 构建
├── docker-compose.yml  # Docker Compose
├── .env.example        # 环境变量模板
└── README.md
```

## 配置

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| `YASDB_HOST` | 127.0.0.1 | YashanDB 主机 |
| `YASDB_PORT` | 1688 | YashanDB 端口 |
| `YASDB_USER` | sys | 数据库用户 |
| `YASDB_PASSWORD` | (必填) | 数据库密码 |
| `SERVER_PORT` | 8080 | HTTP 端口 |

## 技术栈

- Go 1.26 / Gin / golang-jwt
- 原生 YashanDB 驱动（syscall，无 CGo）
- Windows (yascli.dll) + Linux (libyascli.so)

## License

MIT
