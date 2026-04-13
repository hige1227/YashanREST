-- ==============================================
-- CTE递归查询练习
-- 对比：MySQL 8.0+才支持CTE，且性能和灵活性不如PG
-- ==============================================

-- 1. 基础CTE（公共表表达式）
-- 等同于子查询，但可读性更好，可复用
WITH monthly_orders AS (
    SELECT
        DATE_TRUNC('month', order_date) AS month,
        COUNT(*) AS cnt,
        SUM(total_amount) AS total
    FROM orders
    WHERE status != 'cancelled'
    GROUP BY 1
)
SELECT month, cnt, total,
       ROUND(total / cnt, 2) AS avg_order_value
FROM monthly_orders
ORDER BY month DESC;

-- 2. 多个CTE链式引用
WITH
  top_customers AS (
      SELECT customer_id, SUM(total_amount) AS total_spend
      FROM orders
      WHERE status != 'cancelled'
      GROUP BY customer_id
      ORDER BY total_spend DESC
      LIMIT 10
  ),
  customer_details AS (
      SELECT c.name, c.region, tc.total_spend
      FROM top_customers tc
      JOIN customers c ON c.id = tc.customer_id
  )
SELECT * FROM customer_details;

-- 3. 递归CTE：处理树形结构（PG的经典强项）
-- 场景：组织架构、分类树、BOM物料清单

CREATE TABLE IF NOT EXISTS departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    parent_id INT REFERENCES departments(id)
);

INSERT INTO departments (id, name, parent_id) VALUES
(1, 'TP-Link集团', NULL),
(2, '研发中心', 1),
(3, '销售中心', 1),
(4, '运维组', 2),
(5, '开发一组', 2),
(6, '开发二组', 2),
(7, '华南销售', 3),
(8, '华东销售', 3),
(9, 'DBA团队', 4),
(10, '网络运维', 4);

-- 递归查询：从任意节点向下展开整棵子树
WITH RECURSIVE dept_tree AS (
    -- 锚点：起始节点
    SELECT id, name, parent_id, 0 AS depth, name::TEXT AS path
    FROM departments
    WHERE id = 2  -- 从"研发中心"开始

    UNION ALL

    -- 递归部分：找子节点
    SELECT d.id, d.name, d.parent_id, dt.depth + 1,
           dt.path || ' > ' || d.name
    FROM departments d
    JOIN dept_tree dt ON d.parent_id = dt.id
)
SELECT * FROM dept_tree ORDER BY path;

-- 递归查询：从叶子节点向上找到根
WITH RECURSIVE ancestors AS (
    SELECT id, name, parent_id, 0 AS depth
    FROM departments
    WHERE id = 9  -- 从"DBA团队"开始

    UNION ALL

    SELECT d.id, d.name, d.parent_id, a.depth + 1
    FROM departments d
    JOIN ancestors a ON d.id = a.parent_id
)
SELECT * FROM ancestors;

-- 4. 递归CTE生成序列（MySQL做不到）
-- 生成最近30天的日期序列（用于报表补零）
WITH RECURSIVE date_series AS (
    SELECT CURRENT_DATE - INTERVAL '29 days' AS dt
    UNION ALL
    SELECT dt + INTERVAL '1 day'
    FROM date_series
    WHERE dt < CURRENT_DATE
)
SELECT dt::DATE AS date FROM date_series;

-- 5. CTE + INSERT/UPDATE/DELETE（可写CTE，MySQL不支持）
-- 归档并删除旧订单
-- WITH archived AS (
--     DELETE FROM orders
--     WHERE order_date < '2025-01-01' AND status = 'cancelled'
--     RETURNING *
-- )
-- INSERT INTO orders_archive SELECT * FROM archived;

-- 清理
-- DROP TABLE IF EXISTS departments CASCADE;
