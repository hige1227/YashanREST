# YashanRest 构建与交付指南

> 面向 YashanDB 官方团队的产物交付说明。

---

## 1. 项目定位

YashanRest 是 YashanDB 的 **REST API 网关**，定位对标 PostgREST（PostgreSQL 生态）。

核心理念：**连接 YashanDB，自动生成 RESTful API，无需编写后端代码。**

---

## 2. 技术架构

```
┌─────────────────────────────────────────┐
│  Client (浏览器 / curl / SDK)            │
├─────────────────────────────────────────┤
│  Go HTTP Server (Gin v1.12)             │
│  ┌───────┬───────┬───────┬───────────┐  │
│  │Audit  │ JWT   │Tenant │Trace      │  │
│  │MW     │ MW    │ MW    │MW         │  │
│  └───────┴───────┴───────┴───────────┘  │
│  ┌───────────────────────────────────┐   │
│  │ 动态路由 (Schema 自省驱动)         │   │
│  └───────────────────────────────────┘   │
│  ┌───────────────────────────────────┐   │
│  │ Query Builder (PostgREST 兼容)    │   │
│  └───────────────────────────────────┘   │
│  ┌───────────────────────────────────┐   │
│  │ database/sql 连接池               │   │
│  └───────────────────────────────────┘   │
│  ┌───────────────────────────────────┐   │
│  │ YashanDB 原生驱动 (syscall)       │   │
│  │ 无 CGo / 无 ODBC                  │   │
│  └───────────────────────────────────┘   │
├─────────────────────────────────────────┤
│  YashanDB (yascli.dll / libyascli.so)   │
└─────────────────────────────────────────┘
```

### 关键技术决策

| 决策 | 理由 |
|------|------|
| 纯 Go syscall 驱动 | 无 CGo 依赖，交叉编译简单，部署无 C 运行时要求 |
| 不用 ODBC | 避免 ODBC 驱动管理器配置，减少部署复杂度 |
| database/sql 标准接口 | 兼容 Go 生态所有连接池工具和 ORM |
| Gin 框架 | 高性能 HTTP 路由，中间件生态成熟 |
| Schema 自省驱动路由 | 连接即 API，数据库 schema 变更自动反映 |

---

## 3. 构建产物

### 3.1 本地构建（Windows）

```bash
# 前置：Go 1.26+、yascli.dll 在系统 PATH 或项目目录

# 构建 API 服务（剥离符号信息，防止逆向）
go build -ldflags="-s -w" -o yashanrest.exe ./cmd/yashanrest/

# 构建数据库初始化工具
go build -ldflags="-s -w" -o initdb.exe ./cmd/initdb/

# 运行
initdb.exe          # 初始化 Demo 数据
yashanrest.exe      # 启动 API 服务
```

### 3.2 交叉编译（Linux）

```bash
# Linux x86_64（无需 Linux 环境，Windows 上直接编译）
set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o yashanrest ./cmd/yashanrest/
go build -ldflags="-s -w" -o initdb ./cmd/initdb/

# 运行时需要 libyascli.so 在 LD_LIBRARY_PATH 中
```

### 3.3 Docker 构建

```bash
# 构建镜像（包含 YashanDB 客户端库）
docker build -t yashanrest:latest .

# 单独运行（需已有 YashanDB 实例）
docker run -d -p 8080:8080 \
  -e YASDB_HOST=172.17.0.1 \
  -e YASDB_PORT=1688 \
  -e YASDB_USER=yashanrest \
  -e YASDB_PASSWORD=yourpassword \
  yashanrest:latest

# 或用 docker-compose 一键启动（含 YashanDB）
docker compose up -d
```

### 3.4 产物清单

交付给官方时，建议提供：

```
yashanrest-delivery/
├── yashanrest.exe          # Windows 可执行文件
├── yashanrest              # Linux 可执行文件
├── initdb.exe              # Windows 初始化工具
├── initdb                  # Linux 初始化工具
├── yascli.dll              # Windows YashanDB 客户端库
├── libyascli.so            # Linux YashanDB 客户端库
├── .env.example            # 配置模板
├── sql/                    # Demo 数据 SQL 脚本
│   ├── init/               # 建表 + 初始数据
│   └── rpc/                # 存储过程
├── Dockerfile              # Docker 构建
├── docker-compose.yml      # 一键部署
├── docs/
│   ├── developer-guide.md  # 开发者文档
│   └── highlights.md       # 技术亮点
└── frontend/dist/          # 前端静态产物（可选）
```

---

## 4. 配置

所有配置通过环境变量或 `.env` 文件：

```ini
# YashanDB 连接
YASDB_HOST=127.0.0.1       # 数据库主机
YASDB_PORT=1688            # 数据库端口
YASDB_USER=yashanrest      # 数据库用户
YASDB_PASSWORD=yourpass    # 数据库密码
YASDB_DATABASE=yashandb    # 数据库名（可选）

# 连接池
YASDB_MAX_OPEN_CONNS=50    # 最大打开连接数
YASDB_MAX_IDLE_CONNS=10    # 最大空闲连接数

# JWT 认证（预留）
JWT_PUBLIC_KEY_PATH=./keys/public.pem
JWT_ALGORITHM=RS256

# 服务
SERVER_PORT=8080           # HTTP 服务端口
```

---

## 5. 部署模式

### 模式 A：单机直连

最简部署，YashanRest 直接连接已有 YashanDB 实例。

```
[Browser] → [YashanRest :8080] → [YashanDB :1688]
```

```bash
# 1. 编辑 .env，填入 YashanDB 连接信息
# 2. 启动
./yashanrest
# 3. 访问
# API:     http://localhost:8080/api/{table}
# 控制台:  http://localhost:8080/console
# 文档:    http://localhost:8080/api/docs
```

### 模式 B：Docker Compose

包含 YashanDB + YashanRest 的完整环境。

```
[Browser] → [YashanRest :8080] → [YashanDB :1688]
                ↑ docker compose 一键管理
```

```bash
docker compose up -d
```

### 模式 C：前端 SPA 分离部署

生产环境推荐前端独立部署（Nginx 反代）。

```
[Browser] → [Nginx :80]
              ├─ /          → frontend/dist/
              ├─ /api/*     → proxy_pass yashanrest:8080
              └─ /health    → proxy_pass yashanrest:8080
```

---

## 6. 运行验证

```bash
# 健康检查
curl http://localhost:8080/health
# → {"status":"ok","db":"connected","version":"Enterprise Edition Release 23.4.1.109 x86_64"}

# Schema 发现
curl http://localhost:8080/api/admin/tables | python -m json.tool | head -5

# API 查询
curl http://localhost:8080/api/customers?limit=3

# OpenAPI 文档
curl http://localhost:8080/api/docs | python -m json.tool | head -10
```
