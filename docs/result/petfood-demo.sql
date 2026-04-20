-- ========================================
-- 宠物主粮订单系统 - 数据库 Schema
-- 开发者：小明
-- 工具：YashanRest（只写 SQL，不写后端代码）
-- ========================================

-- 1. 宠物分类
CREATE TABLE pet_categories (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(50) NOT NULL,
    sort_order  NUMBER DEFAULT 0
);

-- 2. 品牌
CREATE TABLE brands (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(100) NOT NULL,
    country     VARCHAR2(50),
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- 3. 产品
CREATE TABLE products (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(200) NOT NULL,
    brand_id    NUMBER NOT NULL,
    category_id NUMBER NOT NULL,
    flavor      VARCHAR2(100),
    weight_kg   NUMBER(5,2),
    price       NUMBER(10,2) NOT NULL,
    stock       NUMBER DEFAULT 0,
    status      VARCHAR2(20) DEFAULT 'on_sale',
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- 4. 客户（铲屎官）
CREATE TABLE customers (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(100) NOT NULL,
    phone       VARCHAR2(20),
    province    VARCHAR2(50),
    pet_name    VARCHAR2(100),
    pet_type    VARCHAR2(20),
    created_at  TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- 5. 订单
CREATE TABLE orders (
    id              NUMBER PRIMARY KEY,
    customer_id     NUMBER NOT NULL,
    total_amount    NUMBER(12,2),
    status          VARCHAR2(20) DEFAULT 'pending',
    shipping_addr   VARCHAR2(500),
    notes           VARCHAR2(500),
    created_at      TIMESTAMP DEFAULT SYSTIMESTAMP
);

-- 6. 订单明细
CREATE TABLE order_items (
    id          NUMBER PRIMARY KEY,
    order_id    NUMBER NOT NULL,
    product_id  NUMBER NOT NULL,
    quantity    NUMBER NOT NULL,
    unit_price  NUMBER(10,2) NOT NULL,
    line_total  NUMBER(12,2)
);

-- 7. 视图：订单详情
CREATE OR REPLACE VIEW v_order_details AS
SELECT
    o.id AS order_id,
    c.name AS customer_name,
    c.pet_name,
    c.province,
    p.name AS product_name,
    b.name AS brand_name,
    pc.name AS category,
    oi.quantity,
    oi.unit_price,
    oi.line_total,
    o.status,
    o.created_at AS order_time
FROM orders o
JOIN customers c ON o.customer_id = c.id
JOIN order_items oi ON o.id = oi.order_id
JOIN products p ON oi.product_id = p.id
JOIN brands b ON p.brand_id = b.id
JOIN pet_categories pc ON p.category_id = pc.id;

-- 8. 视图：产品销量排行
CREATE OR REPLACE VIEW v_product_sales AS
SELECT
    p.id AS product_id,
    p.name AS product_name,
    b.name AS brand,
    pc.name AS category,
    NVL(SUM(oi.quantity), 0) AS total_sold,
    NVL(SUM(oi.line_total), 0) AS total_revenue,
    COUNT(DISTINCT o.id) AS order_count
FROM products p
LEFT JOIN order_items oi ON p.id = oi.product_id
LEFT JOIN orders o ON oi.order_id = o.id AND o.status <> 'cancelled'
JOIN brands b ON p.brand_id = b.id
JOIN pet_categories pc ON p.category_id = pc.id
GROUP BY p.id, p.name, b.name, pc.name;

-- ========================================
-- 初始数据
-- ========================================

-- 宠物分类
INSERT INTO pet_categories VALUES (1, '猫粮', 1);
INSERT INTO pet_categories VALUES (2, '狗粮', 2);
INSERT INTO pet_categories VALUES (3, '小宠粮', 3);

-- 品牌
INSERT INTO brands VALUES (1, '皇家 Royal Canin', '法国', SYSTIMESTAMP);
INSERT INTO brands VALUES (2, '渴望 Orijen', '加拿大', SYSTIMESTAMP);
INSERT INTO brands VALUES (3, '比瑞吉 Bridge', '中国', SYSTIMESTAMP);
INSERT INTO brands VALUES (4, '伯纳天纯 Pure&Natural', '中国', SYSTIMESTAMP);
INSERT INTO brands VALUES (5, '巅峰 Ziwi Peak', '新西兰', SYSTIMESTAMP);

-- 产品
INSERT INTO products VALUES (1,  '皇家室内成猫粮',     1, 1, '鸡肉', 2.0,  168.00, 500, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (2,  '皇家幼猫粮',         1, 1, '全价', 1.5,  145.00, 300, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (3,  '渴望六种鱼猫粮',     2, 1, '鱼肉', 1.8,  289.00, 200, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (4,  '渴望红肉猫粮',       2, 1, '牛肉', 1.8,  269.00, 150, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (5,  '比瑞吉室内猫粮',     3, 1, '鸡肉', 2.0,  89.00,  600, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (6,  '伯纳天纯成猫粮',     4, 1, '鱼肉', 1.5,  99.00,  400, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (7,  '皇家金毛成犬粮',     1, 2, '鸡肉', 10.0, 428.00, 200, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (8,  '渴望六种鱼犬粮',     2, 2, '鱼肉', 11.4, 699.00, 100, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (9,  '比瑞吉小型犬粮',     3, 2, '牛肉', 3.0,  109.00, 500, 'on_sale', SYSTIMESTAMP);
INSERT INTO products VALUES (10, '巅峰风干牛肉犬粮',   5, 2, '牛肉', 1.0,  328.00, 80,  'on_sale', SYSTIMESTAMP);

-- 客户（铲屎官）
INSERT INTO customers VALUES (1, '张三', '13800001111', '广东', '橘座', '猫', SYSTIMESTAMP);
INSERT INTO customers VALUES (2, '李四', '13800002222', '北京', '旺财', '狗', SYSTIMESTAMP);
INSERT INTO customers VALUES (3, '王五', '13800003333', '上海', '布丁', '猫', SYSTIMESTAMP);
INSERT INTO customers VALUES (4, '赵六', '13800004444', '浙江', '大黄', '狗', SYSTIMESTAMP);
INSERT INTO customers VALUES (5, '孙七', '13800005555', '四川', '小黑', '狗', SYSTIMESTAMP);
INSERT INTO customers VALUES (6, '周八', '13800006666', '江苏', '咪咪', '猫', SYSTIMESTAMP);

-- 订单
INSERT INTO orders VALUES (1, 1, 457.00, 'paid',     '广东省深圳市南山区xx小区3栋501', '橘座爱吃鱼', SYSTIMESTAMP);
INSERT INTO orders VALUES (2, 2, 428.00, 'shipped',  '北京市朝阳区yy路88号',         '旺财大号装', SYSTIMESTAMP);
INSERT INTO orders VALUES (3, 3, 289.00, 'done',     '上海市浦东新区zz路12号',        NULL, SYSTIMESTAMP);
INSERT INTO orders VALUES (4, 1, 168.00, 'pending',  '广东省深圳市南山区xx小区3栋501', '再来一袋', SYSTIMESTAMP);
INSERT INTO orders VALUES (5, 4, 546.00, 'paid',     '浙江省杭州市西湖区aa街6号',     NULL, SYSTIMESTAMP);
INSERT INTO orders VALUES (6, 5, 699.00, 'shipped',  '四川省成都市武侯区bb巷2号',     '大黄的最爱', SYSTIMESTAMP);
INSERT INTO orders VALUES (7, 6, 99.00,  'done',     '江苏省南京市鼓楼区cc路19号',    NULL, SYSTIMESTAMP);
INSERT INTO orders VALUES (8, 3, 89.00,  'cancelled','上海市浦东新区zz路12号',        '取消重拍', SYSTIMESTAMP);

-- 订单明细
INSERT INTO order_items VALUES (1,  1, 3, 1, 289.00, 289.00);
INSERT INTO order_items VALUES (2,  1, 1, 1, 168.00, 168.00);
INSERT INTO order_items VALUES (3,  2, 7, 1, 428.00, 428.00);
INSERT INTO order_items VALUES (4,  3, 3, 1, 289.00, 289.00);
INSERT INTO order_items VALUES (5,  4, 1, 1, 168.00, 168.00);
INSERT INTO order_items VALUES (6,  5, 9, 2, 109.00, 218.00);
INSERT INTO order_items VALUES (7,  5, 10, 1, 328.00, 328.00);
INSERT INTO order_items VALUES (8,  6, 8, 1, 699.00, 699.00);
INSERT INTO order_items VALUES (9,  7, 6, 1, 99.00, 99.00);
INSERT INTO order_items VALUES (10, 8, 5, 1, 89.00, 89.00);

COMMIT;
