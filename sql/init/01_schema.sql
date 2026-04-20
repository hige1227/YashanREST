-- YashanRest Demo Schema: Power Bank Overseas Sales
-- Phase 0.1: Table definitions

-- regions: Sales regions
CREATE TABLE regions (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(100) NOT NULL,
    code        VARCHAR2(10) NOT NULL,
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- customers: Customer accounts
CREATE TABLE customers (
    id            NUMBER PRIMARY KEY,
    name          VARCHAR2(200) NOT NULL,
    country       VARCHAR2(100),
    region_id     NUMBER REFERENCES regions(id),
    contact_email VARCHAR2(200),
    created_at    TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- products: Power bank products
CREATE TABLE products (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(200) NOT NULL,
    sku         VARCHAR2(50) NOT NULL,
    capacity    VARCHAR2(20),
    price       NUMBER(10,2) NOT NULL,
    weight_kg   NUMBER(5,2),
    status      VARCHAR2(20) DEFAULT 'active',
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- orders: Sales orders
CREATE TABLE orders (
    id               NUMBER PRIMARY KEY,
    customer_id      NUMBER NOT NULL REFERENCES customers(id),
    region_id        NUMBER REFERENCES regions(id),
    order_date       TIMESTAMP DEFAULT SYSTIMESTAMP,
    status           VARCHAR2(20) DEFAULT 'pending',
    total_amount     NUMBER(12,2),
    shipping_address VARCHAR2(500),
    notes            VARCHAR2(1000)
);

-- order_items: Order line items
CREATE TABLE order_items (
    id          NUMBER PRIMARY KEY,
    order_id    NUMBER NOT NULL REFERENCES orders(id),
    product_id  NUMBER NOT NULL REFERENCES products(id),
    quantity    NUMBER NOT NULL,
    unit_price  NUMBER(10,2) NOT NULL,
    line_total  NUMBER(12,2)
);

-- sp_stats_result: Temporary results from stored procedures
CREATE TABLE sp_stats_result (
    id            NUMBER PRIMARY KEY,
    total_sold    NUMBER,
    total_revenue NUMBER(12,2),
    avg_quantity  NUMBER(10,2)
);
