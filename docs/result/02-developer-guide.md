# YashanRest 开发者文档

> YashanDB 的 PostgREST —— 自动生成 RESTful API，无需编写后端代码

---

## 快速开始

### 前置条件

- YashanDB 实例（已运行，端口可达）
- Go 1.26+（仅编译时需要）或预编译二进制文件

### 30 秒启动

```bash
# 1. 配置数据库连接
cat > .env <<EOF
YASDB_HOST=127.0.0.1
YASDB_PORT=1688
YASDB_USER=yashanrest
YASDB_PASSWORD=YashanRest2026
SERVER_PORT=8080
EOF

# 2. 初始化 Demo 数据（可选）
go run ./cmd/initdb/

# 3. 启动
go run ./cmd/yashanrest/

# 4. 验证
curl http://localhost:8080/health
curl http://localhost:8080/api/customers?limit=5
```

---

## API 总览

YashanRest 启动后自动发现数据库中当前用户的所有表和视图，为每个表/视图生成标准 REST 端点。

### 端点列表

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/{table}` | GET | 查询集合（支持过滤/排序/分页/列选择） |
| `/api/{table}/{id}` | GET | 按 ID 查询单行 |
| `/api/{table}` | POST | 创建记录 |
| `/api/{table}?filter` | PATCH | 按条件更新记录 |
| `/api/{table}?filter` | DELETE | 按条件删除记录 |
| `/api/rpc/{sp_name}` | POST | 调用存储过程 |
| `/api/vector/search` | POST | 向量相似搜索 |
| `/api/admin/tables` | GET | Schema 元数据 |
| `/api/admin/query` | POST | 执行 SELECT 查询 |
| `/api/admin/audit` | GET | 审计日志 |
| `/api/docs` | GET | OpenAPI 3.0 规范 |
| `/health` | GET | 健康检查 |
| `/console` | GET | 开发者控制台 |

---

## 集合查询（GET）

### 基础查询

```bash
# 查询所有客户
curl http://localhost:8080/api/customers

# 限制返回条数
curl http://localhost:8080/api/customers?limit=10

# 分页
curl http://localhost:8080/api/customers?limit=10&offset=20

# 排序（降序）
curl http://localhost:8080/api/orders?order=total_amount.desc

# 多字段排序
curl http://localhost:8080/api/orders?order=status.desc,total_amount.asc
```

### 列选择

```bash
# 只返回指定列
curl "http://localhost:8080/api/customers?select=id,name,country"
```

### 过滤（PostgREST 兼容语法）

所有过滤操作符格式为 `?列名=操作符.值`：

| 操作符 | 说明 | 示例 |
|--------|------|------|
| `eq` | 等于 | `?status=eq.active` |
| `neq` | 不等于 | `?status=neq.cancelled` |
| `gt` | 大于 | `?total_amount=gt.100` |
| `gte` | 大于等于 | `?total_amount=gte.100` |
| `lt` | 小于 | `?total_amount=lt.500` |
| `lte` | 小于等于 | `?total_amount=lte.500` |
| `like` | 模糊匹配 | `?name=like.%Power%` |
| `ilike` | 不区分大小写 | `?name=ilike.%power%` |
| `in` | 包含 | `?status=in.(pending,shipped)` |
| `is` | IS 判断 | `?notes=is.null` |

```bash
# 组合过滤
curl "http://localhost:8080/api/orders?status=eq.completed&total_amount=gt.100"

# LIKE 查询
curl "http://localhost:8080/api/customers?name=like.%Corp%"

# IN 查询
curl "http://localhost:8080/api/orders?status=in.(pending,shipped)"
```

### 视图查询

视图（VIEW）与表使用完全相同的 API，只读：

```bash
# 月度销售视图
curl http://localhost:8080/api/v_monthly_sales

# 产品排名视图
curl "http://localhost:8080/api/v_product_ranking?order=total_sold.desc&limit=10"

# 订单详情视图
curl "http://localhost:8080/api/v_order_details?limit=100"
```

### 分页响应

响应头包含分页信息：

```
Content-Range: 0-9/26
```

格式：`起始行-结束行/总行数`

---

## 单行查询（GET by ID）

```bash
# 按主键查询单条记录
curl http://localhost:8080/api/customers/1
curl http://localhost:8081/api/products/3
```

返回单个对象（而非数组），找不到返回 404。

---

## 创建记录（POST）

```bash
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{
    "id": 100,
    "name": "New Customer",
    "country": "US",
    "region_id": 1
  }'
```

- 请求体为 JSON，键名为列名（不区分大小写）
- 返回创建的记录
- 审计日志自动记录

---

## 更新记录（PATCH）

```bash
# 必须带过滤条件
curl -X PATCH "http://localhost:8080/api/customers?id=eq.100" \
  -H "Content-Type: application/json" \
  -d '{"country": "UK"}'

# 按状态批量更新
curl -X PATCH "http://localhost:8080/api/orders?status=eq.pending" \
  -H "Content-Type: application/json" \
  -d '{"status": "cancelled"}'
```

- **必须**提供至少一个过滤条件（防止误操作全表更新）
- 不提供过滤条件返回 400 错误

---

## 删除记录（DELETE）

```bash
curl -X DELETE "http://localhost:8080/api/customers?id=eq.100"
```

- **必须**提供至少一个过滤条件
- 不提供过滤条件返回 400 错误

---

## 存储过程 RPC（POST /api/rpc）

将 YashanDB 存储过程暴露为 HTTP 端点。

### 有序参数（推荐）

```bash
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [1, 1, 1, 2, "123 Test Street"]}'
```

参数按数组顺序传递，对应存储过程的 IN 参数。

### 命名参数

```bash
curl -X POST http://localhost:8080/api/rpc/sp_product_stats \
  -H "Content-Type: application/json" \
  -d '{"p_product_id": 1}'
```

参数按字母排序后传入存储过程。

### 内置存储过程

| 名称 | 参数 | 说明 |
|------|------|------|
| `sp_create_order` | customer_id, region_id, product_id, quantity, address | 创建订单（含行项目） |
| `sp_product_stats` | product_id | 查询产品销售统计 |

### 自定义存储过程

在 YashanDB 中创建的任何存储过程（仅 IN 参数）都可通过 `/api/rpc/{名称}` 调用：

```sql
-- 创建存储过程（YashanDB PL/SQL 语法）
CREATE OR REPLACE PROCEDURE my_procedure(
    p_param1 NUMBER,
    p_param2 VARCHAR2
) IS
    v_result NUMBER;
BEGIN
    -- 业务逻辑
    COMMIT;
END my_procedure;
/

-- 立即可用
-- curl -X POST http://localhost:8080/api/rpc/my_procedure \
--   -H "Content-Type: application/json" \
--   -d '{"args": [1, "test"]}'
```

> **注意：** YashanDB PL/SQL 使用 `IS`（不是 `AS`），结束用 `END proc_name;`，分隔符用 `/`。`database/sql` 不支持 OUT 参数，需要 OUT 时通过结果表间接返回。

---

## 向量搜索（POST /api/vector/search）

```bash
curl -X POST http://localhost:8080/api/vector/search \
  -H "Content-Type: application/json" \
  -d '{
    "table": "documents",
    "column": "embedding",
    "query_vector": [0.1, 0.2, 0.3, ...],
    "limit": 10,
    "metric": "cosine"
  }'
```

参数说明：
- `table`: 目标表名
- `column`: 向量列名
- `query_vector`: 查询向量（浮点数组）
- `limit`: 返回数量
- `metric`: 距离度量（cosine / euclidean / inner）

> 需要 YashanDB 向量扩展支持。

---

## 管理端点

### Schema 元数据

```bash
curl http://localhost:8080/api/admin/tables
```

返回所有表/视图及其列信息：

```json
[
  {
    "name": "customers",
    "type": "table",
    "columns": [
      {"name": "id", "type": "NUMBER", "nullable": false, "is_pk": true, "position": 0},
      {"name": "name", "type": "VARCHAR", "nullable": false, "is_pk": false, "position": 1}
    ]
  }
]
```

### SQL 查询

```bash
curl -X POST http://localhost:8080/api/admin/query \
  -H "Content-Type: application/json" \
  -d '{"sql": "SELECT COUNT(*) FROM orders"}'
```

- 仅允许 SELECT 语句
- 最多返回 100 行

### 审计日志

```bash
# 最近 50 条
curl http://localhost:8080/api/admin/audit

# 按表过滤
curl "http://localhost:8080/api/admin/audit?table=orders&limit=20"
```

所有写操作（POST/PATCH/DELETE）自动记录到 `audit_log` 表。

---

## OpenAPI 文档

```bash
curl http://localhost:8080/api/docs
```

返回 OpenAPI 3.0 JSON 规范，包含所有发现的表/视图的完整端点定义。可直接导入 Swagger UI、Postman 等工具。

---

## 健康检查

```bash
curl http://localhost:8080/health
```

```json
{
  "status": "ok",
  "db": "connected",
  "version": "Enterprise Edition Release 23.4.1.109 x86_64"
}
```

---

## 错误处理

所有错误返回统一格式：

```json
{
  "message": "人类可读的错误描述",
  "hint": "解决建议",
  "code": "YAS-XXXX"
}
```

错误码规范：

| 前缀 | 范围 | 说明 |
|------|------|------|
| `YAS-AUTH` | 认证相关 | JWT 验证失败 |
| `YAS-JWT` | JWT 相关 | Token 过期/无效 |
| `YAS-TENANT` | 多租户 | 租户隔离 |
| `YAS-API` | API 相关 | 参数错误/资源不存在 |
| `YAS-RPC` | RPC 相关 | 存储过程调用失败 |

HTTP 状态码：
- `200`: 成功
- `400`: 请求参数错误
- `404`: 资源不存在
- `500`: 服务器内部错误

---

## 开发者控制台

浏览器访问 `http://localhost:8080/console`，内置四面板开发工具：

1. **Dashboard** — 数据库统计概览
2. **Tables** — 表结构浏览器
3. **SQL Editor** — SQL 查询编辑器（SELECT only）
4. **API Explorer** — API 接口测试

---

## 最佳实践

### 命名约定

- 表名/列名不区分大小写（内部统一大写处理）
- API 路径使用小写：`/api/customers`、`/api/v_monthly_sales`
- 过滤操作符使用小写：`eq`、`neq`、`like` 等

### 性能建议

- 使用 `select` 参数只查询需要的列
- 始终设置 `limit`（默认 100，最大 1000）
- 大数据集使用 `offset` 分页
- 为常用过滤列创建索引

### 安全建议

- 生产环境启用 JWT 认证
- 使用最小权限的数据库用户
- 配置 `YASDB_MAX_OPEN_CONNS` 限制连接数
- 启用审计日志追踪写操作
