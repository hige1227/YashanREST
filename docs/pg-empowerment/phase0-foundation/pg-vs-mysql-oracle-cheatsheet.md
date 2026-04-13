# PG vs MySQL/Oracle 关键差异速查

> 个人备忘，叶藻辉，2026年4月
> 聚焦实际工作中高频遇到的差异点

## 1. 数据类型

| 特性 | PostgreSQL | MySQL | Oracle |
|------|-----------|-------|--------|
| JSONB（二进制JSON） | 原生支持，GIN索引，路径查询 | JSON类型，无二进制优化，索引弱 | 21c+有JSON，老版本没有 |
| 数组类型 | `INT[]`, `TEXT[]` 原生支持 | 不支持 | VARRAY/嵌套表（笨重） |
| 范围类型 | `INT4RANGE`, `TSTZRANGE` | 不支持 | 不支持 |
| UUID | `uuid` 原生类型 | `CHAR(36)` 模拟 | `RAW(16)` 模拟 |
| 枚举 | `CREATE TYPE ... AS ENUM` | `ENUM('a','b')` 列定义 | CHECK约束模拟 |
| 布尔 | `BOOLEAN` (true/false) | `TINYINT(1)` 模拟 | 无原生布尔 |
| 自增 | `SERIAL` / `GENERATED ALWAYS AS IDENTITY` | `AUTO_INCREMENT` | `SEQUENCE` + 触发器 |

## 2. SQL语法差异

### UPSERT
```sql
-- PG: ON CONFLICT + RETURNING
INSERT INTO t (a, b) VALUES (1, 2)
ON CONFLICT (a) DO UPDATE SET b = EXCLUDED.b
RETURNING *;

-- MySQL: ON DUPLICATE KEY（无RETURNING）
INSERT INTO t (a, b) VALUES (1, 2)
ON DUPLICATE KEY UPDATE b = VALUES(b);

-- Oracle: MERGE INTO（语法冗长）
MERGE INTO t USING dual ON (a = 1)
WHEN MATCHED THEN UPDATE SET b = 2
WHEN NOT MATCHED THEN INSERT (a, b) VALUES (1, 2);
```

### RETURNING（PG独有）
```sql
-- INSERT/UPDATE/DELETE 都可以直接返回结果
UPDATE orders SET status = 'shipped' WHERE id = 1 RETURNING *;
DELETE FROM logs WHERE created_at < '2025-01-01' RETURNING id, COUNT(*) OVER();
```

### LIMIT/分页
```sql
-- PG & MySQL
SELECT * FROM t LIMIT 10 OFFSET 20;

-- Oracle（12c之前）
SELECT * FROM (SELECT t.*, ROWNUM rn FROM t WHERE ROWNUM <= 30) WHERE rn > 20;
-- Oracle 12c+
SELECT * FROM t OFFSET 20 ROWS FETCH NEXT 10 ROWS ONLY;
```

### 字符串拼接
```sql
-- PG: || 操作符
SELECT 'Hello' || ' ' || 'World';

-- MySQL: CONCAT()
SELECT CONCAT('Hello', ' ', 'World');

-- Oracle: || 操作符（同PG）
```

### 日期处理
```sql
-- PG: 灵活的INTERVAL
SELECT NOW() - INTERVAL '30 days';
SELECT DATE_TRUNC('month', NOW());  -- 截断到月初

-- MySQL
SELECT NOW() - INTERVAL 30 DAY;
SELECT DATE_FORMAT(NOW(), '%Y-%m-01');

-- Oracle
SELECT SYSDATE - 30 FROM dual;
SELECT TRUNC(SYSDATE, 'MM') FROM dual;
```

## 3. 高级功能对比

| 特性 | PG | MySQL | Oracle |
|------|-----|-------|--------|
| CTE (WITH) | 支持（含递归、可写CTE） | 8.0+支持（无可写CTE） | 支持递归 |
| 窗口函数 | 全功能 + FILTER | 8.0+支持（功能子集） | 全功能 |
| 物化视图 | REFRESH CONCURRENTLY | 不支持 | 支持（更强） |
| 生成列 | STORED only | STORED + VIRTUAL | 虚拟列 |
| 行级安全(RLS) | 原生 POLICY | 不支持 | VPD（复杂） |
| 外部数据包装(FDW) | 原生支持多种数据源 | FEDERATED（鸡肋） | DB Link |
| 全文搜索 | tsvector + GIN 原生 | FULLTEXT（基础） | Oracle Text（强） |
| 向量搜索 | pgvector 扩展 | 不支持 | 23ai有 |
| 发布/订阅 | LISTEN/NOTIFY 原生 | binlog 间接 | AQ（复杂） |
| LATERAL JOIN | 支持 | 8.0.14+ | 12c+ |

## 4. 索引差异

```sql
-- PG独有的索引类型
CREATE INDEX idx_gin ON t USING GIN (jsonb_col);     -- JSONB/全文/数组
CREATE INDEX idx_gist ON t USING GiST (geom_col);    -- 地理/范围
CREATE INDEX idx_brin ON t USING BRIN (created_at);   -- 大表时间列（极小）

-- PG支持的索引增强
CREATE INDEX idx_partial ON orders (customer_id) WHERE status = 'active';  -- 部分索引
CREATE INDEX idx_expr ON t (LOWER(email));  -- 表达式索引
CREATE INDEX idx_include ON orders (customer_id) INCLUDE (status, total_amount);  -- 覆盖索引
CREATE INDEX CONCURRENTLY idx_safe ON t (col);  -- 不锁表创建索引
```

## 5. 事务与并发

| 特性 | PG | MySQL (InnoDB) |
|------|-----|----------------|
| 默认隔离级别 | Read Committed | Repeatable Read |
| MVCC实现 | 堆表 + 元组版本 | Undo Log |
| 死锁检测 | 自动，可配超时 | 自动，默认50s |
| Advisory Lock | 原生支持 | GET_LOCK() |
| DDL事务 | 支持（可回滚DDL） | 不支持（隐式提交） |
| 在线DDL | 大部分不锁表 | 依赖操作类型 |

## 6. 运维差异

| 场景 | PG | MySQL | Oracle |
|------|-----|-------|--------|
| 备份 | pg_dump / pg_basebackup + WAL归档 | mysqldump / xtrabackup | RMAN / expdp |
| 复制 | 流复制 / 逻辑复制 | 主从 / 组复制 | Data Guard / GoldenGate |
| 连接池 | PgBouncer（必备） | 内置线程池 / ProxySQL | 连接池内置 |
| 监控 | pg_stat_statements + pg_stat_activity | performance_schema + slow_log | AWR / ASH |
| 膨胀处理 | VACUUM / pg_repack | OPTIMIZE TABLE | 段级空间管理 |

## 7. MyBatis迁移注意事项

```xml
<!-- 大部分SQL不用改，以下几点注意 -->

<!-- 1. 字符串拼接 -->
<!-- MySQL: CONCAT(a, b) → PG也支持CONCAT，不用改 -->

<!-- 2. 分页 -->
<!-- MySQL: LIMIT #{offset}, #{limit} -->
<!-- PG:    LIMIT #{limit} OFFSET #{offset}（参数顺序不同！） -->

<!-- 3. 自增ID获取 -->
<!-- MySQL: useGeneratedKeys + keyProperty 正常工作 -->
<!-- PG:    同样支持，或用 RETURNING id -->

<!-- 4. 日期函数 -->
<!-- MySQL: DATE_FORMAT(dt, '%Y-%m') → PG: TO_CHAR(dt, 'YYYY-MM') -->
<!-- MySQL: IFNULL(a, b) → PG: COALESCE(a, b)（两个都支持COALESCE） -->

<!-- 5. 布尔值 -->
<!-- MySQL: WHERE flag = 1 → PG: WHERE flag = true 或 WHERE flag -->

<!-- 6. GROUP BY -->
<!-- MySQL默认允许SELECT非聚合列 → PG严格要求GROUP BY包含所有非聚合列 -->

<!-- 7. 反引号 → 双引号 -->
<!-- MySQL: `column` → PG: "column"（建议都不用引号，用小写列名） -->
```

## 8. JPA/Hibernate 自动适配

```properties
# application.properties 改这几行就够了
spring.datasource.url=jdbc:postgresql://host:5432/dbname
spring.datasource.driver-class-name=org.postgresql.Driver
spring.jpa.database-platform=org.hibernate.dialect.PostgreSQLDialect

# 依赖改一行
# mysql-connector-java → postgresql
```

## 9. PG独有的"杀手级"用法

```sql
-- 1. JSONB聚合（一条SQL返回嵌套JSON，省掉后端组装代码）
SELECT json_build_object(
    'customer', c.name,
    'orders', json_agg(json_build_object('no', o.order_no, 'amount', o.total_amount))
) FROM customers c JOIN orders o ON o.customer_id = c.id GROUP BY c.id;

-- 2. FILTER聚合（一次扫表多维度统计）
SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE status = 'delivered') AS delivered,
    COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled,
    SUM(total_amount) FILTER (WHERE status != 'cancelled') AS valid_revenue
FROM orders;

-- 3. GENERATE_SERIES（报表补零神器）
SELECT d::DATE, COALESCE(cnt, 0)
FROM generate_series('2026-01-01', '2026-03-31', '1 day'::interval) d
LEFT JOIN (SELECT order_date, COUNT(*) cnt FROM orders GROUP BY 1) o ON o.order_date = d::DATE;

-- 4. LISTEN/NOTIFY（数据库级消息队列，不用MQ）
-- LISTEN order_created;
-- NOTIFY order_created, '{"id": 123}';

-- 5. DO匿名代码块（不用创建函数就能写过程式逻辑）
DO $$ BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_tables WHERE tablename = 'my_table') THEN
        CREATE TABLE my_table (id SERIAL PRIMARY KEY);
    END IF;
END $$;
```
