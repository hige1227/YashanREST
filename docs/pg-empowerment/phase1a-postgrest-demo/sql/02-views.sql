-- ==============================================
-- Phase 1A: Powerbank Overseas Sales — Views
-- These views are auto-exposed as API by PostgREST
-- ==============================================

-- View 1: Order details (auto-join)
-- API: GET /order_details
CREATE OR REPLACE VIEW order_details AS
SELECT
    o.id,
    o.order_no,
    o.order_date,
    o.status,
    o.total_amount,
    o.shipping_address,
    o.extra,
    o.created_at,
    o.updated_at,
    c.id AS customer_id,
    c.name AS customer_name,
    c.country,
    c.channel,
    json_agg(json_build_object(
        'id', oi.id,
        'product', p.name,
        'sku', p.sku,
        'category', p.category,
        'quantity', oi.quantity,
        'unit_price', oi.unit_price,
        'subtotal', oi.subtotal
    ) ORDER BY oi.id) AS items,
    COUNT(oi.id) AS item_count
FROM orders o
JOIN customers c ON o.customer_id = c.id
JOIN order_items oi ON oi.order_id = o.id
JOIN products p ON oi.product_id = p.id
GROUP BY o.id, c.id;

-- View 2: Country sales ranking (window functions)
-- API: GET /country_sales_ranking
CREATE OR REPLACE VIEW country_sales_ranking AS
SELECT
    country,
    DATE_TRUNC('month', order_date)::DATE AS month,
    COUNT(*) AS order_count,
    SUM(total_amount) AS monthly_sales,
    RANK() OVER (
        PARTITION BY DATE_TRUNC('month', order_date)
        ORDER BY SUM(total_amount) DESC
    ) AS rank,
    ROUND(
        SUM(total_amount) - LAG(SUM(total_amount)) OVER (
            PARTITION BY country
            ORDER BY DATE_TRUNC('month', order_date)
        ), 2
    ) AS mom_change,
    ROUND(
        CASE
            WHEN LAG(SUM(total_amount)) OVER (PARTITION BY country ORDER BY DATE_TRUNC('month', order_date)) > 0
            THEN (SUM(total_amount) - LAG(SUM(total_amount)) OVER (PARTITION BY country ORDER BY DATE_TRUNC('month', order_date)))
                 / LAG(SUM(total_amount)) OVER (PARTITION BY country ORDER BY DATE_TRUNC('month', order_date)) * 100
            ELSE NULL
        END, 1
    ) AS mom_pct
FROM orders o
JOIN customers c ON o.customer_id = c.id
WHERE o.status != 'cancelled'
GROUP BY country, DATE_TRUNC('month', order_date);

-- View 3: Product ranking
-- API: GET /product_ranking
CREATE OR REPLACE VIEW product_ranking AS
SELECT
    p.id AS product_id,
    p.name AS product_name,
    p.sku,
    p.category,
    p.specs,
    p.unit_price AS current_price,
    COALESCE(SUM(oi.quantity), 0) AS total_sold,
    COALESCE(SUM(oi.subtotal), 0) AS total_revenue,
    COUNT(DISTINCT o.customer_id) AS unique_buyers,
    COUNT(DISTINCT o.id) AS order_count,
    RANK() OVER (ORDER BY COALESCE(SUM(oi.subtotal), 0) DESC) AS revenue_rank,
    RANK() OVER (ORDER BY COALESCE(SUM(oi.quantity), 0) DESC) AS quantity_rank
FROM products p
LEFT JOIN order_items oi ON oi.product_id = p.id
LEFT JOIN orders o ON oi.order_id = o.id AND o.status != 'cancelled'
GROUP BY p.id;

-- View 4: Channel analysis
-- API: GET /channel_analysis
CREATE OR REPLACE VIEW channel_analysis AS
SELECT
    c.channel,
    DATE_TRUNC('month', o.order_date)::DATE AS month,
    COUNT(DISTINCT c.id) AS active_customers,
    COUNT(o.id) AS order_count,
    SUM(o.total_amount) AS total_revenue,
    ROUND(AVG(o.total_amount), 2) AS avg_order_value,
    ROUND(SUM(o.total_amount) / NULLIF(COUNT(DISTINCT c.id), 0), 2) AS revenue_per_customer
FROM orders o
JOIN customers c ON o.customer_id = c.id
WHERE o.status != 'cancelled'
GROUP BY c.channel, DATE_TRUNC('month', o.order_date);

-- View 5: Order status summary
-- API: GET /order_status_summary
CREATE OR REPLACE VIEW order_status_summary AS
SELECT
    status,
    COUNT(*) AS count,
    SUM(total_amount) AS total_amount,
    ROUND(AVG(total_amount), 2) AS avg_amount,
    MIN(order_date) AS earliest_date,
    MAX(order_date) AS latest_date
FROM orders
GROUP BY status;

-- Materialized view: Monthly dashboard (pre-computed, instant response)
-- API: GET /monthly_dashboard
CREATE MATERIALIZED VIEW monthly_dashboard AS
SELECT
    DATE_TRUNC('month', order_date)::DATE AS month,
    COUNT(*) AS order_count,
    SUM(total_amount) AS total_revenue,
    ROUND(AVG(total_amount), 2) AS avg_order_value,
    COUNT(DISTINCT customer_id) AS active_customers,
    SUM(total_amount) FILTER (WHERE status = 'delivered') AS delivered_revenue,
    COUNT(*) FILTER (WHERE status = 'cancelled') AS cancelled_count
FROM orders
WHERE status != 'cancelled'
GROUP BY DATE_TRUNC('month', order_date)
ORDER BY month DESC;

-- Unique index required for CONCURRENTLY refresh
CREATE UNIQUE INDEX idx_monthly_dashboard_month ON monthly_dashboard (month);

-- Refresh function (can be scheduled with pg_cron)
CREATE OR REPLACE FUNCTION refresh_dashboard()
RETURNS void AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY monthly_dashboard;
END;
$$ LANGUAGE plpgsql;
