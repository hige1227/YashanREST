# YashanRest 技术亮点与参赛策略

---

## 一、核心定位

**YashanRest = YashanDB 的 PostgREST**

一句话描述：连接 YashanDB，自动生成 RESTful API，无需编写后端代码。

对标产品：
| | PostgREST | YashanRest |
|---|---|---|
| 数据库 | PostgreSQL | YashanDB |
| 语言 | Haskell | Go |
| 驱动 | libpq (C) | 原生 syscall |
| 部署依赖 | PostgreSQL 客户端库 | 仅 yascli.dll/so |
| 交叉编译 | 受限 | 无 CGo，任意平台 |

---

## 二、六大技术亮点

### 亮点 1：纯 Go 原生 YashanDB 驱动

**这是最有技术深度的地方。**

```
常规做法：  Go → CGo → ODBC → YashanDB    （3 层桥接）
YashanRest：Go → syscall → yascli.dll/so   （1 层直连）
```

- 零 CGo 依赖，编译产物是纯静态二进制
- 通过 `syscall.NewLazyDLL` / `syscall.NewLazyProc` 直接调用 yascli 接口
- 实现了完整的 `database/sql/driver` 接口（Driver、Conn、Stmt、Rows、Tx）
- 支持 Prepare/Exec/Query/Fetch/BindParameter 全流程
- Windows (DLL) + Linux (SO) 双平台支持，同一套代码

**关键代码路径：**
- `internal/adapter/yashan/adapter.go` — Driver + Conn 实现
- `internal/adapter/yashan/statement.go` — Stmt（Prepare/Execute）
- `internal/adapter/yashan/rows.go` — Rows（Fetch 循环）
- `internal/adapter/yashan/binding.go` — 参数绑定

**参赛展示点：** 证明 Go 语言可以直接通过 syscall 操作 YashanDB，不需要任何 C 语言桥接。这是 YashanDB 生态中唯一的纯 Go 原生驱动实现。

---

### 亮点 2：Schema 自省驱动的自动 API 生成

**连接即 API，使用者无需编写后端代码。**

启动流程：
```
1. 读取 .env → 构建连接字符串
2. 连接 YashanDB → 查询 USER_TABLES / USER_TAB_COLUMNS / USER_VIEWS / USER_CONSTRAINTS
3. 构建 Schema Registry（线程安全的内存缓存）
4. 为每个表自动注册 GET/POST/PATCH/DELETE 路由
5. 为每个视图自动注册 GET 路由
6. 自动生成 OpenAPI 3.0 文档
```

**关键代码路径：**
- `internal/introspection/scanner.go` — Schema 扫描
- `internal/introspection/registry.go` — 线程安全注册表
- `internal/api/collection.go` — 动态路由注册
- `internal/api/openapi.go` — OpenAPI 文档生成

**参赛展示点：** 在数据库中新建一张表，YashanRest 不需要重启或改配置，下次请求自动发现新表并生成 API（当前需重启，但未来可实现热更新）。

---

### 亮点 3：PostgREST 兼容查询语法

**不是自己造的语法，是业界成熟标准。**

支持完整的 PostgREST 查询能力：

| 能力 | 语法 | 示例 |
|------|------|------|
| 过滤 | `?col=op.val` | `?status=eq.active` |
| 排序 | `?order=col.dir` | `?order=total_amount.desc` |
| 分页 | `?limit=N&offset=M` | `?limit=10&offset=20` |
| 列选择 | `?select=a,b,c` | `?select=id,name,status` |
| 10 种操作符 | eq/neq/gt/gte/lt/lte/like/ilike/in/is | 全部实现 |

**关键代码路径：**
- `internal/api/querybuilder.go` — 查询构建器

**参赛展示点：** PostgREST 查询语法是 REST API 的事实标准。熟悉 PostgREST 的开发者零学习成本使用 YashanRest。

---

### 亮点 4：YashanDB PL/SQL 存储过程 → HTTP RPC

**将 YashanDB 的存储过程能力直接暴露为 HTTP API。**

```
YashanDB 存储过程 sp_create_order(p1, p2, ...)
        ↓ 自动映射
POST /api/rpc/sp_create_order
Body: {"args": [val1, val2, ...]}
```

- 支持有序参数（推荐）和命名参数
- 自动处理 YashanDB PL/SQL 语法差异（IS vs AS、END proc_name;）
- `database/sql` 不支持 OUT 参数，通过结果表间接返回

**关键代码路径：**
- `internal/api/rpc.go` — RPC 处理器
- `sql/rpc/01_stored_procedures.sql` — Demo 存储过程

**参赛展示点：** 这展示了 YashanDB 不只是存储数据，还有完整的 PL/SQL 编程能力。其他数据库的 REST 工具很少有这个功能。

---

### 亮点 5：异步审计日志中间件

**所有写操作自动记录，零业务代码侵入。**

```
POST /api/orders → AuditMiddleware 异步写入 audit_log → 业务处理器
                    ↓ 不阻塞请求
                    audit_log: {action: "POST", table: "orders",
                                new_data: "{...}", ip: "::1"}
```

- 异步写入（goroutine），不影响请求延迟
- 自动捕获请求体（通过 io.ReadAll + body restore）
- 防止 Gin 框架的 body 消费问题

**关键代码路径：**
- `internal/middleware/audit.go` — 审计中间件

**参赛展示点：** 企业级特性，证明 YashanRest 不是玩具项目。审计能力是金融/政企场景的刚需。

---

### 亮点 6：全栈 Demo 应用

**不是裸 API，有完整的充电宝海外销售场景 Demo。**

- 4 个地区、8 个客户、6 个产品、26 个订单、40 个订单项
- 3 个视图（月度销售、产品排名、订单详情）
- 2 个存储过程（创建订单、产品统计）
- React SPA 前端（Dashboard + 图表 + API Playground）
- 一键启动脚本（start.bat）

**参赛展示点：** 评委可以在 2 分钟内跑起来完整 Demo，看到从数据库到前端的全链路。

---

## 三、与 PostgREST 的功能对比

| 功能 | PostgREST | YashanRest | 备注 |
|------|-----------|------------|------|
| 集合查询 (GET) | ✅ | ✅ | 语法兼容 |
| 过滤操作符 | ✅ 10+ | ✅ 10 | eq/neq/gt/gte/lt/lte/like/ilike/in/is |
| 排序 | ✅ | ✅ | order=col.dir |
| 分页 | ✅ Range | ✅ Content-Range | 兼容 |
| 列选择 | ✅ | ✅ | select=a,b |
| 单行查询 | ✅ | ✅ | /api/table/{id} |
| 写操作 | ✅ | ✅ | POST/PATCH/DELETE |
| 存储过程 RPC | ✅ | ✅ | /api/rpc/{name} |
| 向量搜索 | ❌ | ✅ | YashanDB 特有能力 |
| OpenAPI 文档 | ✅ | ✅ | 自动生成 |
| JWT 认证 | ✅ | 🔧 预留 | 中间件就绪 |
| 多租户 | 🔧 插件 | 🔧 预留 | 中间件就绪 |
| 审计日志 | ❌ | ✅ | 内置 |
| 开发者控制台 | ❌ | ✅ | 内嵌 HTML |
| 前端 SPA | ❌ | ✅ | React + Ant Design |
| 原生驱动 | libpq (C) | syscall (Go) | 无 CGo |

---

## 四、参赛演示脚本（10 分钟）

### 开场（1 分钟）

> "YashanRest 让 YashanDB 在 30 秒内变成 REST API。不需要写后端代码，不需要配置文件，连接即服务。"

### 演示 1：开箱即用（2 分钟）

```bash
# 启动（仅需要 .env 文件指向 YashanDB）
./yashanrest

# 自动发现所有表
curl http://localhost:8080/api/admin/tables | head -5

# 立即可用的 API
curl http://localhost:8080/api/customers?limit=3
```

### 演示 2：PostgREST 兼容查询（3 分钟）

```bash
# 精确过滤
curl "http://localhost:8080/api/orders?status=eq.completed"

# 范围查询
curl "http://localhost:8080/api/orders?total_amount=gt.200&total_amount=lt.500"

# 模糊搜索
curl "http://localhost:8080/api/customers?name=like.%Corp%"

# 排序 + 分页 + 列选择
curl "http://localhost:8080/api/v_product_ranking?select=product_name,total_sold&order=total_sold.desc&limit=5"
```

### 演示 3：写操作 + 审计（2 分钟）

```bash
# 创建
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"id":300,"name":"Demo Corp","country":"Japan","region_id":1}'

# 查看审计日志
curl http://localhost:8080/api/admin/audit?limit=1
# → 自动记录了 POST 操作、数据、IP、时间

# 清理
curl -X DELETE "http://localhost:8080/api/customers?id=eq.300"
```

### 演示 4：存储过程 RPC（1 分钟）

```bash
# 调用存储过程创建订单（事务性操作）
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args":[1, 1, 1, 5, "456 Oak Avenue"]}'

# 查看产品统计
curl -X POST http://localhost:8080/api/rpc/sp_product_stats \
  -H "Content-Type: application/json" \
  -d '{"args":[1]}'
```

### 收尾（1 分钟）

> "YashanRest 用纯 Go syscall 驱动连接 YashanDB，零 CGo、零 ODBC。只需数据库连接信息，就自动生成完整的 REST API，兼容 PostgREST 查询语法，支持存储过程 RPC、向量搜索、审计日志。它是 YashanDB 生态中缺失的那块拼图。"

---

## 五、评委可能问的问题

### Q: 为什么不用 ODBC？
A: ODBC 需要安装驱动管理器、配置 DSN，部署复杂。syscall 直接调用 yascli 更轻量，无外部依赖，交叉编译友好。

### Q: 为什么不用 CGo？
A: CGo 引入 C 工具链依赖，交叉编译困难，构建速度慢。纯 Go 编译产物是静态二进制，`GOOS=linux GOARCH=amd64 go build` 即可。

### Q: 和 PostgREST 比，优势在哪？
A:
1. 原生驱动不依赖 C 库
2. 内置审计日志（企业刚需）
3. 内置开发者控制台和前端 SPA
4. 支持 YashanDB 特有能力（向量搜索、PL/SQL RPC）

### Q: 生产环境可用吗？
A: 当前是 MVP，核心功能完整。需要增强的部分已在路线图中：JWT 认证接入、连接池健壮性、Schema 热更新、RLS、速率限制等。架构上已预留了中间件扩展点。

### Q: 性能如何？
A: 纯 syscall 驱动无中间层开销，database/sql 连接池支持 50+ 并发。未来可通过 Prometheus 监控量化。

---

## 六、差异化总结

YashanRest 在 YashanDB 生态中的独特价值：

1. **唯一的纯 Go 原生驱动实现** — 不只是 REST API，底层驱动也是自己写的
2. **自动 API 生成** — 连接即服务，使用者无需编写后端代码
3. **PostgREST 语法兼容** — 成熟的行业标准
4. **存储过程 → HTTP RPC** — 展示 YashanDB 的 PL/SQL 能力
5. **内置审计** — 企业级特性
6. **全栈 Demo** — 前后端完整，开箱即用

它不只是一个 REST API 工具，更是 **YashanDB 生态的示范项目**，展示了如何用现代 Go 技术栈构建 YashanDB 应用。
