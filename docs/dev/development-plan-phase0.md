# Phase 0：可演示 — 详细实施方案

> 目标：充电宝销售场景跑起来，有数据、有界面、能 CRUD。
> 预计工期：5 天

---

## 0.1 Demo 数据库初始化 [1天]

### 目标
`go run ./cmd/initdb/` 一键建库建表填数据。

### 产出文件
| 文件 | 说明 |
|------|------|
| `sql/init/01_schema.sql` | 5 张表 DDL |
| `sql/init/02_views.sql` | 3 个视图 |
| `sql/init/03_seed_data.sql` | 充电宝海外销售模拟数据（≥20 条订单） |
| `cmd/initdb/main.go` | 读取 SQL 文件并执行 |

### 0.1.1 表结构设计（01_schema.sql）

```sql
-- regions: 销售区域
CREATE TABLE regions (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(100) NOT NULL,  -- e.g. "Southeast Asia", "Europe"
    code        VARCHAR2(10) NOT NULL,   -- e.g. "SEA", "EUR"
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- customers: 客户
CREATE TABLE customers (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(200) NOT NULL,
    country     VARCHAR2(100),
    region_id   NUMBER REFERENCES regions(id),
    contact_email VARCHAR2(200),
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- products: 充电宝产品
CREATE TABLE products (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(200) NOT NULL,    -- e.g. "PowerCore 20000mAh"
    sku         VARCHAR2(50) NOT NULL,
    capacity    VARCHAR2(20),              -- e.g. "20000mAh"
    price       NUMBER(10,2) NOT NULL,
    weight_kg   NUMBER(5,2),
    status      VARCHAR2(20) DEFAULT 'active',  -- active/discontinued
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- orders: 订单
CREATE TABLE orders (
    id          NUMBER PRIMARY KEY,
    customer_id NUMBER NOT NULL REFERENCES customers(id),
    region_id   NUMBER REFERENCES regions(id),
    order_date  TIMESTAMP DEFAULT SYSTIMESTAMP,
    status      VARCHAR2(20) DEFAULT 'pending',  -- pending/shipped/delivered/cancelled
    total_amount NUMBER(12,2),
    shipping_address VARCHAR2(500),
    notes       VARCHAR2(1000)
);

-- order_items: 订单明细
CREATE TABLE order_items (
    id          NUMBER PRIMARY KEY,
    order_id    NUMBER NOT NULL REFERENCES orders(id),
    product_id  NUMBER NOT NULL REFERENCES products(id),
    quantity    NUMBER NOT NULL,
    unit_price  NUMBER(10,2) NOT NULL,
    line_total  NUMBER(12,2)              -- quantity * unit_price
);
```

### 0.1.2 视图设计（02_views.sql）

```sql
-- v_order_details: 订单详情（含客户/产品名）
CREATE OR REPLACE VIEW v_order_details AS
SELECT
    o.id AS order_id,
    c.name AS customer_name,
    c.country,
    r.name AS region_name,
    p.name AS product_name,
    p.sku,
    oi.quantity,
    oi.unit_price,
    oi.line_total,
    o.order_date,
    o.status,
    o.total_amount
FROM orders o
JOIN customers c ON o.customer_id = c.id
JOIN regions r ON o.region_id = r.id
JOIN order_items oi ON o.id = oi.order_id
JOIN products p ON oi.product_id = p.id;

-- v_monthly_sales: 月度销售汇总
CREATE OR REPLACE VIEW v_monthly_sales AS
SELECT
    TO_CHAR(o.order_date, 'YYYY-MM') AS month,
    r.name AS region,
    COUNT(DISTINCT o.id) AS order_count,
    SUM(oi.line_total) AS total_sales,
    SUM(oi.quantity) AS total_quantity
FROM orders o
JOIN order_items oi ON o.id = oi.order_id
JOIN regions r ON o.region_id = r.id
WHERE o.status != 'cancelled'
GROUP BY TO_CHAR(o.order_date, 'YYYY-MM'), r.name;

-- v_product_ranking: 产品销量排行
CREATE OR REPLACE VIEW v_product_ranking AS
SELECT
    p.id AS product_id,
    p.name AS product_name,
    p.capacity,
    SUM(oi.quantity) AS total_sold,
    SUM(oi.line_total) AS total_revenue,
    COUNT(DISTINCT o.id) AS order_count
FROM products p
JOIN order_items oi ON p.id = oi.product_id
JOIN orders o ON oi.order_id = o.id
WHERE o.status != 'cancelled'
GROUP BY p.id, p.name, p.capacity;
```

### 0.1.3 种子数据（03_seed_data.sql）

- 4 个区域：Southeast Asia、Europe、North America、Middle East
- 8 个客户：分布在各区域
- 6 个产品：不同容量的充电宝（5000/10000/20000/30000mAh + 车载 + 无线）
- 20+ 条订单：跨月份、不同状态、不同区域
- 每个订单 1-3 个明细行

### 0.1.4 initdb 工具（cmd/initdb/main.go）

```go
// 伪代码流程
func main() {
    // 1. 加载 .env 配置（复用 config.LoadEnvFile + config.Load）
    // 2. 连接 YashanDB（复用 yashan.Open + sql.Open）
    // 3. 按顺序执行 SQL 文件：
    //    - sql/init/01_schema.sql
    //    - sql/init/02_views.sql
    //    - sql/init/03_seed_data.sql
    // 4. 每个文件按 ";" 分割为独立语句执行
    // 5. 报告执行结果
}
```

**关键决策**：
- SQL 文件按 `;` 分割执行，忽略空行和 `--` 注释
- 不使用事务包裹整个文件（DDL 会隐式提交），每个文件独立
- 错误处理：遇到 "ORA-00955 name already exists" 等幂等错误时跳过

### 验证标准
```bash
go run ./cmd/initdb/
# 预期输出：
# ✓ 01_schema.sql: 5 tables created
# ✓ 02_views.sql: 3 views created
# ✓ 03_seed_data.sql: seed data inserted
```

---

## 0.2 写操作端点 [2天]

### 目标
支持 POST/PATCH/DELETE 操作，完成 CRUD 闭环。

### 产出文件
| 文件 | 说明 |
|------|------|
| `internal/api/collection_write.go` | 写操作 handler（POST/PATCH/DELETE） |
| `internal/query/writebuilder.go` | INSERT/UPDATE/DELETE SQL 构建 |

### 0.2.1 新增路由

在 `collection.go` 的 `registerCollectionRoutes` 中新增：

```go
api.POST("/:table", h.handleCreate)        // POST /api/{table}
api.PATCH("/:table", h.handleUpdate)       // PATCH /api/{table}?id=eq.1
api.DELETE("/:table", h.handleDelete)      // DELETE /api/{table}?id=eq.1
```

### 0.2.2 POST /api/{table} — 新增

**请求**：
```bash
curl -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"id":100,"name":"Test Corp","country":"US"}'
```

**处理流程**：
1. 解析 JSON body → `map[string]interface{}`
2. 通过 registry 校验表存在、列存在
3. 根据 `ColumnInfo.DataType` 做类型转换（NUMBER→整数、TIMESTAMP→时间等）
4. 构建 INSERT SQL：
   ```sql
   INSERT INTO "CUSTOMERS" ("ID", "NAME", "COUNTRY") VALUES (100, 'Test Corp', 'US')
   ```
5. 通过 `db.ExecContext()` 执行
6. 返回 `201 Created` + 写入的行数据（重新 SELECT 回来）

**WriteBuilder**：

```go
// writebuilder.go
type WriteBuilder struct {
    table   string
    columns []string
    values  []string  // 内联值（当前不支持参数绑定）
}

func (wb *WriteBuilder) BuildInsert() (string, error) { ... }
func (wb *WriteBuilder) BuildUpdate(filters []Filter) (string, error) { ... }
func (wb *WriteBuilder) BuildDelete(filters []Filter) (string, error) { ... }
```

**类型安全**：
- 所有列名通过 `ValidateColumnName()` 白名单校验（只允许 `[a-zA-Z0-9_]`）
- 字符串值通过 `quoteSQLString()` 转义（`'` → `''`）
- 数值类型校验（确保不含非数字字符）
- NULL 处理：JSON 中 `null` 值或省略的列不写入 INSERT

### 0.2.3 PATCH /api/{table}?id=eq.1 — 更新

**请求**：
```bash
curl -X PATCH http://localhost:8080/api/customers?id=eq.100 \
  -H "Content-Type: application/json" \
  -d '{"name":"Test Corp Updated"}'
```

**处理流程**：
1. 解析过滤条件（复用 `query.ParseFilters`）
2. 解析 JSON body，仅提取需要更新的列
3. 构建 UPDATE SQL：
   ```sql
   UPDATE "CUSTOMERS" SET "NAME" = 'Test Corp Updated' WHERE "ID" = '100'
   ```
4. 执行
5. 返回 `200 OK` + 更新后的行数据

**注意**：
- PATCH 至少需要一个过滤条件，否则返回 `400`
- 视图（`table.Type == "view"`）不允许写操作，返回 `405 Method Not Allowed`

### 0.2.4 DELETE /api/{table}?id=eq.1 — 删除

**请求**：
```bash
curl -X DELETE http://localhost:8080/api/customers?id=eq.100
```

**处理流程**：
1. 解析过滤条件
2. 至少需要一个过滤条件，否则返回 `400`（防止全表删除）
3. 构建 DELETE SQL：
   ```sql
   DELETE FROM "CUSTOMERS" WHERE "ID" = '100'
   ```
4. 执行
5. 返回 `204 No Content` 或 `200` + 删除行数

### 0.2.5 RowsAffected 解决方案

**问题**：`adapter.go:334` 的 `ExecContext` 始终返回 `driver.RowsAffected(0)`。

**Phase 0 方案（快速解决）**：
- 写操作执行后，通过 SELECT COUNT 验证数据变化
- POST：执行后 `GET /api/{table}/{id}` 确认数据存在，返回数据
- PATCH/DELETE：执行前 COUNT，执行后 COUNT，差值作为 affected rows
- 在 `collection_write.go` 中封装辅助函数 `verifyAndCount()`

**Phase 1 方案（根本解决）**：研究 YACLI 是否有 `yacRowCount` 或类似 API。

### 0.2.6 统一错误处理

| YashanDB 错误 | HTTP 状态码 | 错误码 |
|---------------|------------|--------|
| 唯一约束冲突 (ORA-00001) | 409 Conflict | YAS-WRITE001 |
| 外键违规 (ORA-02291/02292) | 422 Unprocessable | YAS-WRITE002 |
| 表不存在 | 404 Not Found | YAS-API001 |
| 视图不允许写操作 | 405 Method Not Allowed | YAS-WRITE003 |
| 无过滤条件的 PATCH/DELETE | 400 Bad Request | YAS-WRITE004 |
| JSON 解析失败 | 400 Bad Request | YAS-WRITE005 |
| 空请求体 (POST) | 400 Bad Request | YAS-WRITE006 |

### 验证标准
```bash
# 新增
curl -s -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"id":100,"name":"Test Corp","country":"US","region_id":1}'
# → 201 + 返回插入的数据

# 查询确认
curl -s http://localhost:8080/api/customers?id=eq.100
# → 200 + [{...}]

# 更新
curl -s -X PATCH http://localhost:8080/api/customers?id=eq.100 \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Corp"}'
# → 200 + 返回更新后的数据

# 删除
curl -s -X DELETE http://localhost:8080/api/customers?id=eq.100
# → 204 或 200

# 错误场景
curl -s -X POST http://localhost:8080/api/customers \
  -H "Content-Type: application/json" \
  -d '{"id":1,"name":"dup"}'
# → 409 唯一约束冲突

curl -s -X DELETE http://localhost:8080/api/customers
# → 400 无过滤条件

curl -s -X PATCH http://localhost:8080/api/v_order_details?id=eq.1 \
  -d '{"status":"x"}'
# → 405 视图不可写
```

---

## 0.3 单行查询 [0.5天]

### 目标
`GET /api/{table}/{id}` 通过主键查单行。

### 产出文件
| 文件 | 说明 |
|------|------|
| `internal/api/collection.go`（修改） | 新增 `GET /:table/:id` 路由和 handler |

### 0.3.1 新增路由

```go
api.GET("/:table/:id", h.handleSingleRow)
```

### 0.3.2 处理流程

1. 解析 `:table` 参数 → 查 registry
2. 解析 `:id` 参数（路径中的值）
3. 从 `TableInfo.Columns` 中找到 `IsPK == true` 的列
4. 如果无主键 → 返回 `400 Bad Request`（"Table has no primary key"）
5. 如果主键为复合键 → 返回 `400 Bad Request`（"Composite primary key not supported for single-row lookup"）
6. 构建 SQL：
   ```sql
   SELECT * FROM "CUSTOMERS" WHERE "ID" = '1'
   ```
7. 返回单条 JSON（不是数组）或 `404 Not Found`

### 0.3.3 边界情况

| 情况 | 处理 |
|------|------|
| 表无主键 | 400 + "Table '{table}' has no primary key" |
| 复合主键 | 400 + "Use filter query instead: GET /api/{table}?col1=eq.v1&col2=eq.v2" |
| ID 不存在 | 404 + "Resource not found" |
| 视图 | 检查视图底层表的主键，若能获取则允许；否则 400 |

### 验证标准
```bash
curl http://localhost:8080/api/customers/1
# → 200 + {"id":1, "name":"...", ...}

curl http://localhost:8080/api/customers/99999
# → 404

curl http://localhost:8080/api/v_order_details/1
# → 200 或 400（取决于视图是否有可识别的主键）
```

---

## 0.4 开发者控制台增强 [1.5天]

### 目标
`/console` 页面能看到充电宝销售数据、执行 CRUD、浏览 Schema。

### 产出文件
| 文件 | 说明 |
|------|------|
| `internal/api/console.go`（大幅修改） | 增强版嵌入式 HTML 控制台 |

### 0.4.1 四个功能面板

#### Dashboard（首页）
- 显示连接状态（`/health`）
- 显示表/视图数量
- 最近 5 条查询快捷入口

#### Tables（Schema 浏览器）
- 左侧：表/视图列表（从 `/api/docs` 获取 schema）
- 右侧：选中表的列信息（列名、类型、是否可空、是否主键）
- 点击表名自动查询数据（`GET /api/{table}?limit=20`）

#### SQL Editor
- 文本输入区输入 SQL
- 执行按钮 → 调用 `/api/rpc/exec` 或直接通过后台执行
- 结果以表格展示
- **注意**：需要新增一个通用 SQL 执行端点，或复用 RPC

#### API Explorer
- 所有端点列表（GET/POST/PATCH/DELETE）
- 每个端点的参数表单
- 发送按钮 + 响应展示
- 写操作测试（POST/PATCH/DELETE 按钮）

### 0.4.2 技术方案

由于 Phase 2 会用 React SPA 替代，Phase 0 的控制台采用**嵌入式单文件 HTML**：
- 使用 CDN 引入 Vue 3 或纯原生 JS（无构建步骤）
- 内嵌 CSS（深色主题，与当前控制台风格一致）
- 所有 API 调用使用 `fetch()`

### 0.4.3 新增后端端点

```
GET  /api/admin/tables          — 返回所有表/视图及列信息（从 registry）
POST /api/admin/query           — 通用 SQL 执行（仅 SELECT，安全过滤）
```

**安全限制**：
- `/api/admin/query` 只允许 SELECT 语句（正则 `^\\s*SELECT\\s`）
- 结果最多返回 100 行
- 仅在开发模式下启用（通过 `config.EnableAdmin` 控制）

### 验证标准
- 浏览器打开 `http://localhost:8080/console`
- Dashboard 显示 YashanDB 连接状态
- Tables 面板列出 5 张表 + 3 个视图及其列
- SQL Editor 能执行 `SELECT * FROM customers` 并显示结果
- API Explorer 能发送 POST/PATCH/DELETE 请求并查看响应

---

## Phase 0 总体验收清单

- [ ] `go run ./cmd/initdb/` 成功创建所有表、视图、种子数据
- [ ] `GET /api/customers` 返回种子数据
- [ ] `GET /api/customers/1` 返回单条记录
- [ ] `POST /api/customers` 成功插入新记录
- [ ] `PATCH /api/customers?id=eq.1` 成功更新记录
- [ ] `DELETE /api/customers?id=eq.1` 成功删除记录
- [ ] 写操作错误正确返回 409/422/405/400
- [ ] `/console` 显示增强版控制台（四个面板）
- [ ] `/api/docs` 包含写操作的 OpenAPI 文档
- [ ] 所有现有测试仍通过
