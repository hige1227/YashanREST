# Phase 3：差异化 — 详细实施方案

> 目标：展示 YashanDB 的独有能力，超越基础 CRUD。
> 预计工期：3 天

---

## 3.1 存储过程 RPC 联调 [2天]

### 目标
RPC 端点真正可用，通过存储过程展示 YashanDB 的 PL/SQL 能力。

### 背景
- `rpc.go` 已实现 `POST /api/rpc/:sp_name`，使用 `:N` 占位符
- Phase 1 参数绑定完成后，RPC 才能真正调用存储过程
- 需要创建 Demo 存储过程

### 为什么重要
存储过程是企业数据库的核心能力。PostgREST 有 RPC，YashanRest 也必须有——这告诉官方"你们的 PL/SQL 通过 REST 也能用"。

### 产出文件
| 文件 | 说明 |
|------|------|
| `sql/rpc/sp_create_order.sql` | 创建订单存储过程 |
| `sql/rpc/sp_monthly_report.sql` | 月度报表存储过程 |
| `sql/rpc/sp_product_stats.sql` | 产品统计存储过程 |
| `internal/api/rpc.go`（修改） | 参数绑定适配 + OUT 参数 + 结果集格式化 |

### 3.1.1 Demo 存储过程

#### sp_create_order — 一键创建订单

```sql
CREATE OR REPLACE PROCEDURE sp_create_order(
    p_customer_id  IN  NUMBER,
    p_region_id    IN  NUMBER,
    p_product_id   IN  NUMBER,
    p_quantity     IN  NUMBER,
    p_address      IN  VARCHAR2,
    p_order_id     OUT NUMBER
) AS
    v_order_id  NUMBER;
    v_price     NUMBER(10,2);
    v_total     NUMBER(12,2);
BEGIN
    -- 生成订单 ID
    SELECT NVL(MAX(id), 0) + 1 INTO v_order_id FROM orders;

    -- 获取产品单价
    SELECT price INTO v_price FROM products WHERE id = p_product_id;
    v_total := p_quantity * v_price;

    -- 创建订单
    INSERT INTO orders (id, customer_id, region_id, shipping_address, status, total_amount)
    VALUES (v_order_id, p_customer_id, p_region_id, p_address, 'pending', v_total);

    -- 创建订单项
    INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, line_total)
    VALUES (
        (SELECT NVL(MAX(id), 0) + 1 FROM order_items),
        v_order_id, p_product_id, p_quantity, v_price, v_total
    );

    COMMIT;
    p_order_id := v_order_id;
END;
```

#### sp_monthly_report — 月度报表

```sql
CREATE OR REPLACE PROCEDURE sp_monthly_report(
    p_month IN VARCHAR2,
    p_cursor OUT SYS_REFCURSOR
) AS
BEGIN
    OPEN p_cursor FOR
        SELECT
            r.name AS region,
            COUNT(DISTINCT o.id) AS order_count,
            SUM(oi.line_total) AS total_sales,
            SUM(oi.quantity) AS total_quantity
        FROM orders o
        JOIN order_items oi ON o.id = oi.order_id
        JOIN regions r ON o.region_id = r.id
        WHERE TO_CHAR(o.order_date, 'YYYY-MM') = p_month
          AND o.status != 'cancelled'
        GROUP BY r.name
        ORDER BY total_sales DESC;
END;
```

#### sp_product_stats — 产品统计

```sql
CREATE OR REPLACE PROCEDURE sp_product_stats(
    p_product_id IN NUMBER,
    p_total_sold OUT NUMBER,
    p_total_revenue OUT NUMBER,
    p_avg_quantity OUT NUMBER
) AS
BEGIN
    SELECT
        NVL(SUM(oi.quantity), 0),
        NVL(SUM(oi.line_total), 0),
        NVL(AVG(oi.quantity), 0)
    INTO p_total_sold, p_total_revenue, p_avg_quantity
    FROM order_items oi
    JOIN orders o ON oi.order_id = o.id
    WHERE oi.product_id = p_product_id
      AND o.status != 'cancelled';
END;
```

### 3.1.2 RPC 端点改造

**当前问题**：
- `rpc.go` 构建 `CALL "sp_name"(:1, :2)` 但未真正绑定参数
- 没有处理 OUT 参数
- 没有处理游标返回的结果集

**Phase 1 参数绑定完成后的改造**：

```go
// rpc.go — 改造 handleRPC
func (h *rpcHandler) handleRPC(c *gin.Context) {
    spName := c.Param("sp_name")
    var body map[string]interface{}
    c.ShouldBindJSON(&body)

    // 1. 构建 CALL 语句
    keys := sortedKeys(body)
    placeholders := make([]string, len(keys))
    for i := range keys {
        placeholders[i] = fmt.Sprintf(":%d", i+1)
    }
    callStmt := fmt.Sprintf(`CALL "%s"(%s)`, spName, strings.Join(placeholders, ", "))

    // 2. 准备 + 绑定参数
    stmt, err := h.db.PrepareContext(ctx, callStmt)
    // ... 绑定 IN 参数 ...

    // 3. 执行
    // 4. 收集 OUT 参数（如果有）
    // 5. 收集结果集（如果是游标）
    // 6. 格式化返回
}
```

### 3.1.3 返回格式

```json
// 有结果集（游标）
{
    "result": [
        {"region": "Southeast Asia", "order_count": 5, "total_sales": 12500},
        {"region": "Europe", "order_count": 3, "total_sales": 8200}
    ]
}

// 有 OUT 参数
{
    "output": {
        "p_order_id": 42
    }
}

// 两者都有
{
    "result": [...],
    "output": {
        "p_order_id": 42,
        "p_total_sold": 150,
        "p_total_revenue": 45000
    }
}
```

### 验证标准
```bash
# 创建订单
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"p_customer_id":1,"p_region_id":1,"p_product_id":1,"p_quantity":5,"p_address":"123 Main St"}'
# → 200 + {"output":{"p_order_id":42}}

# 月度报表
curl -X POST http://localhost:8080/api/rpc/sp_monthly_report \
  -H "Content-Type: application/json" \
  -d '{"p_month":"2026-03"}'
# → 200 + {"result":[...]}

# 产品统计
curl -X POST http://localhost:8080/api/rpc/sp_product_stats \
  -H "Content-Type: application/json" \
  -d '{"p_product_id":1}'
# → 200 + {"output":{"p_total_sold":150,"p_total_revenue":45000,"p_avg_quantity":10}}
```

---

## 3.2 向量搜索验证 [1天]

### 目标
端到端验证 YashanDB 向量能力，实现相似度搜索 Demo。

### 为什么重要
向量搜索是 AI 时代的数据库热点。PostgreSQL 有 `pgvector`，如果 YashanDB 也有，YashanRest 做出 Demo 就是**差异化杀手锏**。

### 背景
- `internal/query/vector.go` 已有向量搜索查询构建器
- 未验证 YashanDB 是否支持 `VECTOR` 类型和向量索引

### 产出文件
| 文件 | 说明 |
|------|------|
| `sql/vector/01_vector_table.sql` | 向量 Demo 表（条件编译） |
| `sql/vector/02_vector_seed.sql` | 模拟向量数据 |
| `internal/api/vector.go` | 向量搜索端点 |

### 3.2.1 验证步骤

```sql
-- Step 1: 检查 VECTOR 类型是否可用
SELECT VERSION FROM V$INSTANCE;
-- 查阅文档确认向量支持

-- Step 2: 尝试创建向量表
CREATE TABLE product_embeddings (
    id          NUMBER PRIMARY KEY,
    product_id  NUMBER REFERENCES products(id),
    embedding   VECTOR(1536, FLOAT32),
    description VARCHAR2(500)
);

-- Step 3: 如果 Step 2 失败 → 标记不可用，跳过
```

### 3.2.2 如果可用

**向量索引**：
```sql
CREATE VECTOR INDEX idx_product_emb ON product_embeddings(embedding)
WITH DISTANCE METRIC COSINE;
```

**种子数据**（模拟 embedding）：
```sql
INSERT INTO product_embeddings VALUES (1, 1,
    TO_VECTOR('[0.1, 0.2, 0.3, ..., 0.5]', 1536, FLOAT32),
    '大容量充电宝');
```

**API 端点**：
```
POST /api/vector/search
{
    "table": "product_embeddings",
    "column": "embedding",
    "query_vector": [0.1, 0.2, ...],
    "limit": 5,
    "metric": "cosine"
}
```

### 3.2.3 如果不可用

- `vector.go` 保留为实验性功能
- README 中标注"向量搜索取决于 YashanDB 版本支持"
- 不影响其他功能

### 验证标准

**如果可用**：
```bash
curl -X POST http://localhost:8080/api/vector/search \
  -H "Content-Type: application/json" \
  -d '{"table":"product_embeddings","query_vector":[...],"limit":5}'
# → 200 + 相似产品列表
```

**如果不可用**：
```bash
curl -X POST http://localhost:8080/api/vector/search \
  -d '{"table":"product_embeddings","query_vector":[...]}'
# → 501 Not Implemented + {"message":"Vector search requires YashanDB with vector extension"}
```

---

## Phase 3 总体验收清单

- [ ] `sp_create_order` 可通过 RPC 调用并返回 OUT 参数
- [ ] `sp_monthly_report` 可通过 RPC 调用并返回结果集
- [ ] `sp_product_stats` 可通过 RPC 调用并返回多个 OUT 参数
- [ ] RPC 返回格式统一（result + output）
- [ ] 向量搜索端到端可用（或正确返回 501）
- [ ] README 中展示 RPC 和向量搜索使用示例
