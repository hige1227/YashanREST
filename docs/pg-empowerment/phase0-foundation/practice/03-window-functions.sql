-- ==============================================
-- 窗口函数练习：PG比MySQL强得多的分析能力
-- MySQL 8.0+才支持窗口函数，且功能子集较小
-- ==============================================

-- 1. 基础窗口函数：ROW_NUMBER / RANK / DENSE_RANK
-- 场景：每个区域的销售排名
SELECT
    c.region,
    c.name AS customer_name,
    SUM(o.total_amount) AS total_spend,
    ROW_NUMBER() OVER (PARTITION BY c.region ORDER BY SUM(o.total_amount) DESC) AS row_num,
    RANK()       OVER (PARTITION BY c.region ORDER BY SUM(o.total_amount) DESC) AS rank,
    DENSE_RANK() OVER (PARTITION BY c.region ORDER BY SUM(o.total_amount) DESC) AS dense_rank
FROM orders o
JOIN customers c ON o.customer_id = c.id
WHERE o.status != 'cancelled'
GROUP BY c.region, c.name;

-- 2. LAG / LEAD：前后行对比
-- 场景：月度销售额环比
SELECT
    DATE_TRUNC('month', order_date) AS month,
    SUM(total_amount) AS revenue,
    LAG(SUM(total_amount)) OVER (ORDER BY DATE_TRUNC('month', order_date)) AS prev_month,
    ROUND(
        (SUM(total_amount) - LAG(SUM(total_amount)) OVER (ORDER BY DATE_TRUNC('month', order_date)))
        / NULLIF(LAG(SUM(total_amount)) OVER (ORDER BY DATE_TRUNC('month', order_date)), 0) * 100,
        1
    ) AS mom_pct  -- 环比百分比
FROM orders
WHERE status != 'cancelled'
GROUP BY 1
ORDER BY 1;

-- 3. SUM/AVG OVER：累计/移动平均
-- 场景：累计销售额 + 3个月移动平均
SELECT
    DATE_TRUNC('month', order_date) AS month,
    SUM(total_amount) AS monthly_revenue,
    SUM(SUM(total_amount)) OVER (ORDER BY DATE_TRUNC('month', order_date)) AS cumulative_revenue,
    ROUND(
        AVG(SUM(total_amount)) OVER (
            ORDER BY DATE_TRUNC('month', order_date)
            ROWS BETWEEN 2 PRECEDING AND CURRENT ROW
        ), 2
    ) AS moving_avg_3m
FROM orders
WHERE status != 'cancelled'
GROUP BY 1
ORDER BY 1;

-- 4. FIRST_VALUE / LAST_VALUE / NTH_VALUE
-- 场景：每个品类的最贵和最便宜产品
SELECT
    category,
    name,
    unit_price,
    FIRST_VALUE(name) OVER (PARTITION BY category ORDER BY unit_price DESC) AS most_expensive,
    FIRST_VALUE(name) OVER (PARTITION BY category ORDER BY unit_price ASC)  AS cheapest
FROM products;

-- 5. NTILE：分桶/分位
-- 场景：把客户分成4个消费等级
SELECT
    c.name,
    SUM(o.total_amount) AS total_spend,
    NTILE(4) OVER (ORDER BY SUM(o.total_amount) DESC) AS spend_quartile
    -- 1=高消费, 4=低消费
FROM orders o
JOIN customers c ON o.customer_id = c.id
WHERE o.status != 'cancelled'
GROUP BY c.name;

-- 6. PERCENT_RANK / CUME_DIST（MySQL也有但PG更早支持）
SELECT
    name,
    unit_price,
    ROUND(PERCENT_RANK() OVER (ORDER BY unit_price)::NUMERIC, 2) AS pct_rank,
    ROUND(CUME_DIST()    OVER (ORDER BY unit_price)::NUMERIC, 2) AS cume_dist
FROM products;

-- 7. 窗口函数 + FILTER（PG独有，MySQL没有）
-- 场景：同时计算总销售额和已发货订单的销售额
SELECT
    DATE_TRUNC('month', order_date) AS month,
    SUM(total_amount) AS total_revenue,
    SUM(total_amount) FILTER (WHERE status = 'delivered') AS delivered_revenue,
    COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled_count
FROM orders
GROUP BY 1
ORDER BY 1;

-- 8. WINDOW子句：复用窗口定义（代码更整洁）
SELECT
    c.region,
    DATE_TRUNC('month', o.order_date) AS month,
    SUM(o.total_amount) AS revenue,
    RANK() OVER w AS rank,
    LAG(SUM(o.total_amount)) OVER w AS prev_revenue
FROM orders o
JOIN customers c ON o.customer_id = c.id
WHERE o.status != 'cancelled'
GROUP BY c.region, DATE_TRUNC('month', o.order_date)
WINDOW w AS (PARTITION BY c.region ORDER BY DATE_TRUNC('month', o.order_date))
ORDER BY c.region, month;
