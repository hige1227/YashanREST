# YashanRest 未来路线图（TODO）

> 以下内容为官方采纳后、步入成熟期可做的特性。
> 当前阶段（Phase 0-3）专注于功能展示和差异化能力。

---

## 中间件与安全

### JWT 认证接入
- **状态**：中间件代码已完成（`internal/middleware/jwt.go`），未接入路由
- **内容**：
  - `config.go` 新增 JWT 配置字段（`JWT_ENABLED`, `JWT_PUBLIC_KEY_PATH`, `JWT_ALGORITHM`）
  - `router.go` 中间件链：`Recovery → Logger → JWT(可选) → Tenant(可选) → Traceability`
  - 公钥路径配置化
  - 生成 RSA 密钥对脚本 `scripts/gen-keys.sh`
  - 访问控制策略：GET 可匿名（可配置），写操作需认证，RPC 需认证
- **价值**：生产环境必备，展示时有截图/说明即可

### 多租户行级安全（RLS）
- **方案 A（推荐）**：Schema 隔离，每个租户一个 Schema，`ALTER SESSION SET CURRENT_SCHEMA = tenant_x`
- **方案 B**：应用层过滤，自动添加 `WHERE tenant_id = :current_tenant`
- **已有基础**：`middleware/tenant.go`（`TenantRoute` + `SetSessionSchema`）
- **价值**：SaaS 场景必需

### 速率限制
- 基于 `golang.org/x/time/rate` 令牌桶
- 分场景限制：GET 100/s，写操作 20/s，RPC 10/s，Admin 5/s
- **价值**：防滥用，生产部署需要

---

## 数据库能力

### 连接池健壮性
- `yasConn` 所有失败路径返回 `driver.ErrBadConn`
- `QueryContext`/`ExecContext` 在连接失效时重试一次
- 连接最大生命周期 30 分钟（当前 0/无限）
- 连接健康检查协程（每 60s ping 一次）
- 连接池指标暴露（`/health` 中包含 pool stats）
- **价值**：长时间运行稳定性

### Schema 热更新
- 定时刷新 Schema 缓存（可配置间隔，默认 5 分钟）
- `POST /api/admin/refresh-schema` 手动刷新
- 表结构变更后无需重启服务
- **价值**：开发阶段便利性

### 外键关系发现
- 扫描 `USER_CONSTRAINTS` 的外键（`CONSTRAINT_TYPE = 'R'`）
- 自动生成嵌套资源端点（如 `GET /api/customers/1/orders`）
- `include` 参数支持（`GET /api/customers/1?include=orders`）
- `TableInfo` 新增 `ForeignKeys` / `ReferencedBy` 字段
- **价值**：PostgREST 兼容性，API 自动化

---

## 运维与可观测性

### Prometheus 指标导出
- HTTP 指标：`yashanrest_http_requests_total{method,path,status}`、`yashanrest_http_request_duration_seconds`
- 数据库指标：`yashanrest_db_pool_open_connections`、`yashanrest_db_query_duration_seconds`
- 业务指标：`yashanrest_api_queries_total{table,operation}`、`yashanrest_api_errors_total{code}`
- 端点：`GET /metrics`（Prometheus text format）

### 健康检查增强
- `/health` 返回详细状态：DB 版本、延迟、连接池状态、Schema 统计、uptime
- K8s 探针端点：`/health/live`（进程存活）、`/health/ready`（DB 连通 + Schema 加载）

### CI/CD 流水线
- GitHub Actions：`go test ./... -v -race`、`go vet`、golangci-lint
- Tag 触发 Release：构建 Windows exe + Linux Docker 镜像 + GitHub Release

### 性能基准测试
- Go Benchmark：`BenchmarkCollectionQuery`
- k6 负载测试：20→50 VU 渐进，P95 < 500ms，错误率 < 1%
- 目标：GET P95 < 200ms，POST P95 < 300ms，50 并发无超时，稳态内存 < 200MB

---

## 优先级参考

当官方采纳后，建议按以下顺序实施：

```
1. JWT 认证接入          ← 安全底线
2. 连接池健壮性          ← 稳定性底线
3. CI/CD 流水线          ← 工程化底线
4. Schema 热更新         ← 开发体验
5. 外键关系发现          ← API 完整性
6. Prometheus + 健康检查  ← 可观测性
7. 速率限制              ← 安全加固
8. RLS 行级安全          ← 多租户支持
9. 性能基准测试          ← 性能基线
```
