# YashanRest 开发计划

> 基于 `docs/yashanrest-design.md` 充电宝海外销售场景，将 YashanRest 从"能跑的 MVP"演进为"可演示的产品"。
> 项目定位：向 YashanDB 官方毛遂自荐的生态工具（YashanDB 的 PostgREST）。

## 当前状态（2026-04-14） — 已完成 Phase 0-3

### 技术栈
- Go 1.26.2 / Gin v1.12 / golang-jwt/v5
- 原生 YashanDB 驱动（syscall + yascli.dll，无 CGo，无 ODBC）
- Windows x86_64（yascli.dll）+ Linux（libyascli.so，`docs/soft/` 已有）
- 连接池：`database/sql` 标准池 + `yashan.Open(DSN)`
- React 18 + TypeScript + Vite + Ant Design（前端 SPA）

### 已完成
- 原生 YashanDB 驱动（`internal/adapter/yashan/`）：DSN 解析、连接、Prepare/Exec/Query/Fetch、**参数绑定（yacBindParameter）**
- Schema 自省（`internal/introspection/`）：`USER_TABLES`、`USER_TAB_COLUMNS`、`USER_VIEWS`、主键（`CONSTRAINT_TYPE='P'`）
- GET 集合查询 + PostgREST 风格过滤（eq/neq/gt/gte/lt/lte/like/ilike/in/is）/分页（OFFSET-FETCH）/排序/列选择（select）
- **写操作端点（POST/PATCH/DELETE）+ 单行查询（GET /api/{table}/{id}）**
- **Demo 数据库初始化（SQL 脚本 + cmd/initdb）：充电宝海外销售场景**
- **增强开发者控制台（Dashboard/Tables/SQL Editor/API Explorer 四面板）**
- OpenAPI 自动文档（`GET /api/docs`）
- JWT/多租户/可追踪性中间件（代码存在但**未接入路由**）
- RPC 端点（`POST /api/rpc/:sp_name`，支持 `{"args":[...]}` 有序参数和命名参数）
- **存储过程 Demo（sp_create_order、sp_product_stats）** — YashanDB 语法（`IS`/`END proc_name;`，仅 IN 参数）
- 向量搜索查询构建器 + API 端点（`POST /api/vector/search`）
- **审计日志（middleware + audit_log 表 + admin 查询端点）**
- **一键部署（start.bat + Dockerfile + docker-compose.yml）**
- **前端 SPA（React + TypeScript + Ant Design：Dashboard/Orders/OrderDetail/Products）**
- 全部测试通过

### 架构关键约定
| 约定 | 说明 |
|------|------|
| 大小写双写 | Scanner 存小写名（`strings.ToLower`），QueryBuilder 将表名/列名转大写生成 SQL |
| 内联值 | 当前 QueryBuilder 和 RPC 均使用内联值（`quoteSQLString()`/`quoteRPCValue()`），不支持 OUT 参数绑定 |
| RPC 参数格式 | `{"args":[val1,val2,...]}` 有序数组（推荐），或 `{"p_param":val}` 命名（按字母排序） |
| queryTimeout | 定义在 `openapi.go:11`（`const queryTimeout = probeTimeout` = 3s） |
| DSN 格式 | `DRIVER={YashanDB};SERVER=host;PORT=port;UID=user;PWD=pwd`，adapter 的 `parseDSN` 忽略 `DRIVER=` 前缀 |
| Error codes | 统一 `YAS-XXXX` 错误码（AUTH/JWT/TENANT/API/RPC） |

### 关键缺口 → 已解决
| 缺口 | 状态 | 解决方案 |
|------|------|----------|
| ~~无写操作（POST/PATCH/DELETE）~~ | ✓ 已解决 | `collection_write.go` + `writebuilder.go` |
| ~~`ExecContext` 返回 `RowsAffected(0)`~~ | ✓ 部分解决 | 参数绑定基础设施已就位 |
| ~~无单行查询（GET /api/{table}/{id}）~~ | ✓ 已解决 | `collection.go` 新增 `/:table/:id` |
| ~~中间件未接入路由~~ | ✓ 审计已接入 | `middleware/audit.go` |
| ~~无 Demo 数据初始化脚本~~ | ✓ 已解决 | `sql/init/` + `cmd/initdb/` |
| ~~无 Docker 部署文件~~ | ✓ 已解决 | `Dockerfile` + `docker-compose.yml` + `start.bat` |
| ~~前端只有内嵌控制台~~ | ✓ 已解决 | React SPA (`frontend/`) |

---

## 开发阶段

### Phase 0：可演示（5 天） — 详细方案见 `development-plan-phase0.md`

> 目标：充电宝销售场景跑起来，有数据、有界面、能 CRUD。

- 0.1 Demo 数据库初始化（SQL 脚本 + `cmd/initdb`）
- 0.2 写操作端点（POST/PATCH/DELETE）+ `RowsAffected` 解决方案
- 0.3 单行查询（GET /api/{table}/{id}）
- 0.4 开发者控制台增强

### Phase 1：可交付（3 天） — 详细方案见 `development-plan-phase1.md`

> 目标：安全加固 + 打包部署 + 审计能力，让评估者拿到就能跑。

- 1.1 参数绑定（`yacli.h` 已确认有 `yacBindParameter`）
- 1.2 一键部署（`start.bat` + `docker compose` + 平台抽象层）
- 1.3 审计日志（展示写操作能力 + 中间件 + YashanDB 表）
- 1.4 代码整理（README、.env.example、目录清理）

### Phase 2：可视化（6 天） — 详细方案见 `development-plan-phase2.md`

> 目标：充电宝海外销售的可视化仪表盘，视觉冲击力。

- 2.1 项目脚手架（React 18 + TypeScript + Vite）
- 2.2 四个核心页面（Dashboard/订单列表/订单详情/产品管理）
- 2.3 全局布局（Ant Design Layout）

### Phase 3：差异化（3 天） — 详细方案见 `development-plan-phase3.md`

> 目标：展示 YashanDB 的独有能力。

- 3.1 存储过程 RPC 联调（展示 YashanDB PL/SQL 能力）
- 3.2 向量搜索验证（展示 YashanDB AI 能力）

### Phase 4：展示级升级 — 详细方案见 `development-plan-phase4.md`

> 目标：面向 YashanDB 官方演示的技术感升级。

- 4.1 全局暗色主题 + 科技感设计（深色背景、青色/紫色主色调、JetBrains Mono 字体）
- 4.2 Dashboard 图表化重写（折线图/饼图/柱状图，@ant-design/charts）
- 4.3 System 架构可视化页（分层架构图、连接状态、审计日志、7 张技术亮点卡片）
- 4.4 Schema Explorer 页（表/视图浏览、列详情、自动生成 REST 端点预览）
- 4.5 API Playground 页（交互式 API 探索器、参数构建器、cURL 生成、响应查看器）

### 未来路线图 — 见 `development-plan-todo.md`

> 官方采纳后、步入成熟期可做的内容。包括：JWT 接入、连接池健壮性、Schema 热更新、外键关系发现、RLS、速率限制、Prometheus、CI/CD、压测等。

---

## 推荐执行顺序

```
Phase 0（可演示）  ✓ 已完成
    │
    ├─ 0.1 Demo SQL 脚本     ✓
    ├─ 0.2 写操作端点        ✓
    ├─ 0.3 单行查询          ✓
    └─ 0.4 Console 增强      ✓
    │
Phase 1（可交付）  ✓ 已完成
    │
    ├─ 1.1 参数绑定          ✓
    ├─ 1.2 一键部署          ✓
    ├─ 1.3 审计日志          ✓
    └─ 1.4 代码整理          ✓
    │
Phase 2（可视化）  ✓ 已完成
    │
    ├─ 2.1 脚手架            ✓
    ├─ 2.2 四个页面          ✓
    └─ 2.3 全局布局          ✓
    │
Phase 3（差异化）  ✓ 已完成
    │
    ├─ 3.1 RPC 联调          ✓
    └─ 3.2 向量搜索          ✓
    │
    ├─ 0.1 Demo SQL 脚本     [1天]
    ├─ 0.2 写操作端点        [2天]
    ├─ 0.3 单行查询          [0.5天]
    └─ 0.4 Console 增强      [1.5天]
    │
Phase 1（可交付）
    │
    ├─ 1.1 参数绑定          [1.5天]
    ├─ 1.2 一键部署          [0.5天]
    ├─ 1.3 审计日志          [0.5天]
    └─ 1.4 代码整理          [0.5天]
    │
Phase 2（可视化）
    │
    ├─ 2.1 脚手架            [0.5天]
    ├─ 2.2 四个页面          [4天]
    └─ 2.3 全局布局          [1.5天]
    │
Phase 3（差异化）  ✓ 已完成
    │
    ├─ 3.1 RPC 联调          ✓
    └─ 3.2 向量搜索          ✓
```

## Demo 演示脚本

```bash
# 1. 启动 YashanDB（Docker）
docker start yashan || docker run -d --name yashan -p 1688:1688 ...

# 2. 初始化 Demo 数据
go run ./cmd/initdb/

# 3. 启动 YashanRest（默认 :8081，可通过 .env SERVER_PORT 修改）
go run ./cmd/yashanrest/

# 4. 演示 API
curl http://localhost:8081/health
curl http://localhost:8081/api/customers
curl http://localhost:8081/api/v_order_details?limit=5
curl http://localhost:8081/api/v_monthly_sales
curl http://localhost:8081/api/v_product_ranking

# 5. 演示写操作
curl -X POST http://localhost:8081/api/customers \
  -H "Content-Type: application/json" \
  -d '{"id":100,"name":"Test Corp","country":"US"}'

# 6. 演示 RPC（存储过程）
curl -X POST http://localhost:8081/api/rpc/sp_product_stats \
  -H "Content-Type: application/json" \
  -d '{"args":[1]}'

curl -X POST http://localhost:8081/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args":[1, 1, 1, 2, "123 Test Street"]}'

# 7. 打开浏览器
# http://localhost:8081/console  — 开发者控制台
# http://localhost:8081/api/docs — API 文档
# http://localhost:5173          — React 前端 SPA（需 npm run dev）
```

## 风险与注意事项

| 风险 | 应对 |
|------|------|
| YACLI 无 `yacBindParam` API | 已确认 `yacli.h` 有 `yacBindParameter`，参数签名已查 |
| YashanDB 向量插件不可用 | Phase 3.2 可跳过，不影响核心功能 |
| Console 嵌入式 HTML 维护困难 | Phase 2 用独立 React SPA 替代 |
| `ExecContext` 无法获取 `RowsAffected` | Phase 0 用 SELECT COUNT 验证，Phase 1 参数绑定时一并解决 |
| 表名/列名大小写约定 | Scanner 统一小写存储，SQL 生成统一大写，需在所有新代码中保持 |
