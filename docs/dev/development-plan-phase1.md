# Phase 1：可交付 — 详细实施方案

> 目标：安全加固 + 打包部署 + 审计能力，让评估者拿到就能跑。
> 预计工期：3 天

---

## 1.1 参数绑定 [1.5天]

### 目标
利用 `yacBindParameter` API 实现参数化查询，消除 SQL 注入风险，同时解决 `RowsAffected` 问题。

### 已确认的 API（yacli.h）

```c
// yacli.h:372 — 参数绑定
YacResult yacBindParameter(
    YacHandle hStmt,          // 语句句柄
    YacUint16 id,             // 参数序号（1-based）
    YacParamDirection direction, // 输入/输出方向
    YacUint32 extType,        // 数据类型
    YacPointer value,         // 值缓冲区
    YacInt32 bindSize,        // 绑定大小
    YacInt32 bufLength,       // 缓冲区长度
    YacInt32* indicator       // NULL 指示器
);

// yacli.h:373 — 按名称绑定
YacResult yacBindParameterByName(
    YacHandle hStmt,
    YacChar* name,
    YacParamDirection direction,
    YacUint32 extType,
    YacPointer value,
    YacInt32 bindSize,
    YacInt32 bufLength,
    YacInt32* indicator
);

// yacli.h:195 — 绑定方向
typedef enum EnYacParamDirection {
    YAC_PARAM_INPUT         = 1,
    YAC_PARAM_OUTPUT        = 4,
    YAC_PARAM_INPUT_OUTPUT  = 2,
};
```

### 产出文件
| 文件 | 说明 |
|------|------|
| `internal/adapter/yashan/adapter.go`（修改） | 加载 `yacBindParameter`，实现参数绑定 |
| `internal/query/querybuilder.go`（修改） | 切换为 `:1`, `:2` 占位符 + 返回 args |
| `internal/query/writebuilder.go`（修改） | INSERT/UPDATE/DELETE 参数化 |

### 1.1.1 加载 yacBindParameter

```go
// adapter.go — loadYascli() 中新增
var procBindParam *syscall.Proc

func loadYascli() error {
    // ... 现有加载逻辑 ...
    procBindParam = yascli.MustFindProc("yacBindParameter")
}
```

### 1.1.2 yasStmt.Exec 改造

```go
func (s *yasStmt) Exec(args []driver.Value) (driver.Result, error) {
    // 绑定参数
    for i, arg := range args {
        if err := bindValue(s.hStmt, uint16(i+1), arg); err != nil {
            return nil, err
        }
    }
    // 执行
    ret, _, _ := procExecute.Call(s.hStmt)
    if int32(ret) != yacSuccess {
        return nil, fmt.Errorf("execute failed: %s", getDiagError())
    }

    // TODO: 如果 YACLI 有 yacRowCount API 则获取真实行数
    return driver.RowsAffected(0), nil
}

func bindValue(hStmt uintptr, idx uint16, val interface{}) error {
    var extType uint32
    var buf []byte
    var indicator int32

    switch v := val.(type) {
    case string:
        extType = yacSQLTVarchar  // 26
        buf = []byte(v)
    case int64:
        extType = yacSQLTVarchar  // 转字符串统一处理
        buf = []byte(strconv.FormatInt(v, 10))
    case float64:
        extType = yacSQLTVarchar
        buf = []byte(strconv.FormatFloat(v, 'f', -1, 64))
    case nil:
        indicator = yacNullData
        buf = make([]byte, 1)
    default:
        extType = yacSQLTVarchar
        buf = []byte(fmt.Sprintf("%v", v))
    }

    ret, _, _ := procBindParam.Call(
        hStmt,
        uintptr(idx),           // 参数序号
        uintptr(1),             // YAC_PARAM_INPUT
        uintptr(extType),       // 数据类型
        uintptr(unsafe.Pointer(&buf[0])), // 值
        uintptr(len(buf)),      // bindSize
        uintptr(len(buf)),      // bufLength
        uintptr(unsafe.Pointer(&indicator)), // indicator
    )
    if int32(ret) != yacSuccess {
        return fmt.Errorf("bind param %d failed: %s", idx, getDiagError())
    }
    return nil
}
```

### 1.1.3 QueryBuilder 参数化

```go
// 从内联值：
//   WHERE "ID" = '100'

// 切换为占位符：
//   WHERE "ID" = :1
//   args = ["100"]

func (qb *QueryBuilder) buildWhere() (string, []interface{}, error) {
    // ...
    var conditions []string
    var args []interface{}
    paramIdx := 1

    for _, f := range qb.filters {
        switch f.Operator {
        case OpEq:
            conditions = append(conditions, fmt.Sprintf(`%s = :%d`, quotedCol, paramIdx))
            args = append(args, f.Value)
            paramIdx++
        // ... 其他操作符类似 ...
        }
    }
    return strings.Join(conditions, " AND "), args, nil
}
```

### 1.1.4 RowsAffected 解决

优先检查 `yacli.h` 是否有行数相关 API（`yacRowCount` 或类似）。如果有：
```go
var procRowCount *syscall.Proc
func getRowCount(hStmt uintptr) int64 { ... }
```

如果没有，保持 Phase 0 的 SELECT COUNT 方案。

### 验证标准
```bash
# 注入攻击不再可能
curl "http://localhost:8080/api/customers?name=eq.';DROP TABLE customers;--"
# → 400 或安全过滤（不执行注入）

# RPC 参数绑定工作
curl -X POST http://localhost:8080/api/rpc/sp_monthly_report \
  -d '{"p_month":"2026-03"}'
# → 200 + 结果
```

---

## 1.2 一键部署 [0.5天]

### 目标
`start.bat` 和 `docker compose up` 两种方式都能一键启动。

### 产出文件
| 文件 | 说明 |
|------|------|
| `start.bat` / `stop.bat` | Windows 一键启动/停止 |
| `Dockerfile` | Linux 多阶段构建 |
| `docker-compose.yml` | YashanDB + YashanRest |
| `internal/adapter/yashan/adapter_windows.go` | Windows 平台 DLL 加载 |
| `internal/adapter/yashan/adapter_linux.go` | Linux 平台 .so 加载 |

### 1.2.1 平台抽象层

当前 `adapter.go` 硬编码 `syscall.LoadDLL`，需用 build tag 分离：

```
internal/adapter/yashan/
├── adapter.go              # 共享逻辑（yasConn, yasStmt, yasRows）
├── adapter_windows.go      # +build windows — syscall.LoadDLL
├── adapter_linux.go        # +build linux   — syscall.Dlopen
```

**adapter_windows.go**：
```go
//go:build windows
package yashan
import "syscall"
func loadLibrary(name string) (uintptr, error) { ... syscall.LoadDLL ... }
```

**adapter_linux.go**：
```go
//go:build linux
package yashan
import "syscall"
func loadLibrary(name string) (uintptr, error) { ... syscall.Dlopen ... }
```

**库搜索路径**：
| 平台 | 路径 |
|------|------|
| Windows | `local\yasclient\bin\yascli.dll` |
| Linux | 解压 `docs/soft/yashandb-client-*.tar.gz` → `lib/libyascli.so` |

### 1.2.2 start.bat（Windows）

```bat
@echo off
chcp 65001 >nul 2>&1
title YashanRest Demo

echo [1/5] Checking .env...
if not exist .env ( copy .env.example .env >nul )

echo [2/5] Starting YashanDB...
docker start yashandb >nul 2>&1 || (
    docker run -d --name yashandb -p 1688:1688 ^
        yashandb:yashandb-image-23.4.1.109-linux-x86_64
    timeout /t 30 /nobreak >nul
)

echo [3/5] Waiting for database...
:retry
go run ./cmd/initdb/ --check-only 2>nul || ( timeout /t 5 /nobreak >nul && goto retry )

echo [4/5] Initializing demo data...
go run ./cmd/initdb/

echo [5/5] Starting API server...
echo.
echo   Console: http://localhost:8080/console
echo   Docs:    http://localhost:8080/api/docs
echo   Health:  http://localhost:8080/health
echo.
go run ./cmd/yashanrest/
```

### 1.2.3 Docker Compose（Linux）

```dockerfile
# Dockerfile
FROM alpine AS yasclient
COPY docs/soft/yashandb-client-*-linux-x86_64.tar.gz /tmp/yasclient.tar.gz
RUN mkdir -p /opt/yasclient && tar xzf /tmp/yasclient.tar.gz -C /opt/yasclient

FROM golang:1.26 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o yashanrest ./cmd/yashanrest/
RUN CGO_ENABLED=0 GOOS=linux go build -o initdb ./cmd/initdb/

FROM debian:bookworm-slim
COPY --from=yasclient /opt/yasclient/lib/*.so* /usr/lib/
RUN ldconfig
COPY --from=builder /src/yashanrest .
COPY --from=builder /src/initdb .
COPY --from=builder /src/sql/ ./sql/
COPY .env.example .env
HEALTHCHECK --interval=30s --timeout=5s CMD curl -f http://localhost:8080/health
EXPOSE 8080
CMD ["sh", "-c", "./initdb && ./yashanrest"]
```

```yaml
# docker-compose.yml
version: "3.8"
services:
  yashandb:
    image: yashandb:yashandb-image-23.4.1.109-linux-x86_64
    ports: ["1688:1688"]
    volumes: [yashandb_data:/home/yashan]

  yashanrest:
    build: .
    ports: ["8080:8080"]
    depends_on: [yashandb]
    environment:
      - YASDB_HOST=yashandb
      - YASDB_PORT=1688
      - YASDB_USER=sys
      - YASDB_PASSWORD=mysecret

volumes:
  yashandb_data:
```

### 验证标准
```bash
# Windows
start.bat  →  http://localhost:8080/health 返回 ok

# Linux
docker compose up -d  →  http://localhost:8080/health 返回 ok
```

---

## 1.3 审计日志 [0.5天]

### 目标
所有写操作自动记录审计日志，一举三得：展示写操作能力 + 中间件 + YashanDB 表。

### 产出文件
| 文件 | 说明 |
|------|------|
| `sql/audit/01_audit_table.sql` | 审计日志表 DDL |
| `internal/middleware/audit.go` | 审计中间件 |
| `internal/api/admin.go` | 审计日志查询端点 |

### 1.3.1 审计表

```sql
CREATE TABLE audit_log (
    id           NUMBER PRIMARY KEY,
    action_time  TIMESTAMP DEFAULT SYSTIMESTAMP,
    action       VARCHAR2(20),        -- INSERT/UPDATE/DELETE
    table_name   VARCHAR2(200),
    record_key   VARCHAR2(200),       -- 主键值
    old_data     VARCHAR2(4000),      -- 变更前 JSON 摘要
    new_data     VARCHAR2(4000),      -- 变更后 JSON 摘要
    ip_address   VARCHAR2(50),
    request_id   VARCHAR2(100)
)
```

> 使用 `VARCHAR2(4000)` 而非 `CLOB`，简化驱动处理。记录摘要而非完整数据。

### 1.3.2 审计中间件

```go
// audit.go
func AuditMiddleware(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 仅对写操作记录
        if c.Request.Method == "GET" {
            c.Next()
            return
        }

        // 记录关键信息到 context
        c.Set("audit_action", c.Request.Method)
        c.Set("audit_table", c.Param("table"))
        c.Set("audit_ip", c.ClientIP())

        c.Next()

        // 异步写入审计表
        go writeAuditLog(db, auditEntry{
            Action:    c.Request.Method,
            Table:     c.Param("table"),
            IPAddress: c.ClientIP(),
            Status:    c.Writer.Status(),
        })
    }
}

func writeAuditLog(db *sql.DB, entry auditEntry) {
    // INSERT INTO audit_log (id, action, table_name, ip_address, ...)
    // VALUES (seq.NEXTVAL, :1, :2, :3, ...)
}
```

### 1.3.3 查询端点

```
GET /api/admin/audit?table=customers&limit=20
```

返回审计记录列表，按时间倒序。

### 验证标准
```bash
# 执行写操作
curl -X POST http://localhost:8080/api/customers -d '{"id":999,"name":"test"}'

# 查看审计日志
curl http://localhost:8080/api/admin/audit?table=customers&limit=10
# → 包含刚才的 INSERT 记录
```

---

## 1.4 代码整理 [0.5天]

### 目标
项目干净整洁，README 一目了然。

### 产出文件
| 文件 | 说明 |
|------|------|
| `README.md` | 项目介绍 + 快速开始 + 功能展示 + 架构图 |
| `.env.example` | 环境变量模板（更新） |
| `.gitignore` | 忽略规则（更新） |

### 1.4.1 README.md 结构

```markdown
# YashanRest

> YashanDB 的 PostgREST — 自动为 YashanDB 数据库生成 RESTful API。

## 功能亮点
- 零配置 CRUD（自动从数据库 Schema 生成 API）
- PostgREST 风格查询（过滤、分页、排序、列选择）
- 存储过程 RPC
- 向量搜索
- OpenAPI 自动文档
- 开发者控制台
- [截图]

## 快速开始
### Windows
    start.bat
### Docker
    docker compose up -d

## API 示例
    GET  /api/customers?country=eq.US&limit=10&order=name.asc
    POST /api/customers  -d '{"name":"Acme"}'
    GET  /api/v_monthly_sales

## 技术架构
    [架构图]

## 路线图
    见 docs/dev/development-plan-todo.md
```

### 1.4.2 .env.example 更新

```
# YashanDB
YASDB_HOST=127.0.0.1
YASDB_PORT=1688
YASDB_USER=sys
YASDB_PASSWORD=change_me

# Server
SERVER_PORT=8080

# Features
ENABLE_ADMIN=true
ANONYMOUS_READ=true
```

### 1.4.3 目录清理

确保目录结构清晰：
```
YashanRest/
├── cmd/
│   ├── yashanrest/     # 主程序
│   └── initdb/         # 数据初始化
├── internal/
│   ├── adapter/yashan/ # 驱动
│   ├── api/            # HTTP 层
│   ├── config/         # 配置
│   ├── core/           # 引擎
│   ├── dbpool/         # 连接池
│   ├── introspection/  # Schema 自省
│   ├── middleware/      # 中间件
│   └── query/          # 查询构建
├── sql/
│   ├── init/           # 建表 + 种子数据
│   └── audit/          # 审计表
├── local/
│   ├── yasclient/      # Windows yascli.dll
│   └── (yasclient-linux/)  # Linux libyascli.so
├── docs/
│   └── dev/            # 开发文档
├── start.bat
├── Dockerfile
├── docker-compose.yml
├── .env.example
└── README.md
```

---

## Phase 1 总体验收清单

- [ ] `yacBindParameter` 加载成功，参数绑定工作
- [ ] 所有查询使用参数化（无 SQL 拼接）
- [ ] RPC 端点的参数绑定可用
- [ ] `start.bat` 双击即启动完整 Demo
- [ ] `docker compose up` 一键启动（Linux）
- [ ] 驱动支持 Windows + Linux（build tag）
- [ ] 写操作自动记录审计日志
- [ ] `GET /api/admin/audit` 可查询审计记录
- [ ] README 清晰完整
- [ ] 所有现有测试仍通过
