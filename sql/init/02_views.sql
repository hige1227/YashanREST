-- YashanRest Demo Views
-- Phase 0.1: Reporting views

-- v_order_details: Full order details with customer and product names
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

-- v_monthly_sales: Monthly sales summary by region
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

-- v_product_ranking: Product sales ranking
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
