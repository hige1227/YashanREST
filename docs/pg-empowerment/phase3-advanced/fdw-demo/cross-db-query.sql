-- ==============================================
-- Phase 3D: FDW跨库联查
-- 在PG里一条SQL同时查Oracle、MySQL、PG的数据
-- ==============================================

-- ========== 1. Oracle FDW ==========

-- 安装 oracle_fdw（需要Oracle Instant Client）
CREATE EXTENSION IF NOT EXISTS oracle_fdw;

-- 创建到Oracle的连接
CREATE SERVER oracle_erp
    FOREIGN DATA WRAPPER oracle_fdw
    OPTIONS (dbserver '//10.0.1.200:1521/ERPDB');

-- 映射用户
CREATE USER MAPPING FOR pgadmin
    SERVER oracle_erp
    OPTIONS (user 'readonly_user', password 'oracle_password');

-- 创建外部表（映射Oracle表）
CREATE FOREIGN TABLE erp_sales_orders (
    order_id    NUMERIC,
    order_no    VARCHAR(50),
    customer_id NUMERIC,
    order_date  DATE,
    total_amount NUMERIC(12,2),
    status      VARCHAR(20)
) SERVER oracle_erp
  OPTIONS (schema 'ERP', table 'SALES_ORDERS');

CREATE FOREIGN TABLE erp_customers (
    customer_id NUMERIC,
    name        VARCHAR(200),
    region      VARCHAR(50)
) SERVER oracle_erp
  OPTIONS (schema 'ERP', table 'CUSTOMERS');

-- ========== 2. MySQL FDW ==========

-- 安装 mysql_fdw
CREATE EXTENSION IF NOT EXISTS mysql_fdw;

-- 创建到MySQL的连接
CREATE SERVER mysql_wms
    FOREIGN DATA WRAPPER mysql_fdw
    OPTIONS (host '10.0.1.100', port '3306');

-- 映射用户
CREATE USER MAPPING FOR pgadmin
    SERVER mysql_wms
    OPTIONS (username 'readonly_user', password 'mysql_password');

-- 创建外部表（映射MySQL表）
CREATE FOREIGN TABLE wms_inventory (
    product_id   INT,
    sku          VARCHAR(50),
    warehouse    VARCHAR(100),
    quantity     INT,
    last_updated TIMESTAMP
) SERVER mysql_wms
  OPTIONS (dbname 'wms_db', table_name 'inventory');

CREATE FOREIGN TABLE wms_shipments (
    shipment_id  INT,
    order_no     VARCHAR(50),
    status       VARCHAR(20),
    shipped_at   TIMESTAMP,
    tracking_no  VARCHAR(100)
) SERVER mysql_wms
  OPTIONS (dbname 'wms_db', table_name 'shipments');

-- ========== 3. 跨三种数据库的联合查询 ==========

-- 查询：订单(Oracle) + 库存(MySQL) + 产品排名(PG)
-- 一条SQL，三种数据库
CREATE VIEW unified_order_view AS
SELECT
    eo.order_no,
    eo.order_date,
    eo.total_amount,
    eo.status AS order_status,
    ec.name AS customer_name,
    ec.region,
    ws.status AS shipping_status,
    ws.tracking_no,
    wi.warehouse,
    wi.quantity AS stock_quantity
FROM erp_sales_orders eo
LEFT JOIN erp_customers ec ON eo.customer_id = ec.customer_id
LEFT JOIN wms_shipments ws ON eo.order_no = ws.order_no
LEFT JOIN wms_inventory wi ON wi.sku = (
    SELECT sku FROM products WHERE id = 1 LIMIT 1  -- PG本地表
);

-- 实际使用场景：统一数据视图Dashboard
-- 销售数据(Oracle) + 物流数据(MySQL) + 分析数据(PG) = 一个报表

-- ========== 4. postgres_fdw（PG到PG） ==========
-- 如果有多个PG实例也可以联查

CREATE EXTENSION IF NOT EXISTS postgres_fdw;

-- CREATE SERVER pg_analytics
--     FOREIGN DATA WRAPPER postgres_fdw
--     OPTIONS (host '10.0.1.300', port '5432', dbname 'analytics_db');

-- ========== 注意事项 ==========
-- 1. oracle_fdw 需要安装 Oracle Instant Client
-- 2. mysql_fdw 需要安装 MySQL客户端库
-- 3. FDW查询性能取决于远程数据库，大表建议加WHERE条件下推
-- 4. 不建议对FDW表做大量写操作
-- 5. 生产环境注意网络延迟对查询性能的影响
-- 6. 建议对常用的FDW查询创建物化视图缓存结果
