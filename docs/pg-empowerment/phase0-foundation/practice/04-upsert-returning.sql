-- ==============================================
-- UPSERT (ON CONFLICT) + RETURNING 练习
-- MySQL的 INSERT ... ON DUPLICATE KEY UPDATE 功能更弱
-- MySQL完全没有 RETURNING
-- ==============================================

-- 1. 基础UPSERT：ON CONFLICT DO UPDATE
-- 场景：产品价格同步，SKU已存在就更新价格
INSERT INTO products (sku, name, category, unit_price, status)
VALUES ('TL-WR886N', '886N无线路由器', '路由器', 129.00, 'active')
ON CONFLICT (sku) DO UPDATE SET
    unit_price = EXCLUDED.unit_price,
    status = EXCLUDED.status;

-- 2. ON CONFLICT DO NOTHING：忽略冲突
INSERT INTO products (sku, name, category, unit_price)
VALUES ('TL-WR886N', '886N无线路由器', '路由器', 129.00)
ON CONFLICT (sku) DO NOTHING;

-- 3. RETURNING：INSERT/UPDATE/DELETE后直接返回结果
-- MySQL没有这个能力，必须再SELECT一次

-- INSERT + RETURNING（拿到自增ID和默认值）
INSERT INTO customers (name, region, channel)
VALUES ('测试客户', '华南', '线上')
RETURNING id, name, created_at;

-- UPDATE + RETURNING（拿到更新后的完整记录）
UPDATE orders
SET status = 'shipped', updated_at = NOW()
WHERE id = 1
RETURNING id, order_no, status, updated_at;

-- DELETE + RETURNING（拿到被删除的记录，可用于审计）
-- DELETE FROM orders WHERE id = 999 RETURNING *;

-- 4. UPSERT + RETURNING 组合（最实用的模式）
-- 一条SQL完成"存在就更新、不存在就插入"并返回最终结果
INSERT INTO products (sku, name, category, unit_price, status)
VALUES ('TL-AP1900', 'AP1900企业AP', '无线AP', 899.00, 'active')
ON CONFLICT (sku) DO UPDATE SET
    unit_price = EXCLUDED.unit_price,
    status = EXCLUDED.status
RETURNING id, sku, name, unit_price,
    (xmax = 0) AS is_insert;  -- true=新插入, false=更新

-- 5. 批量UPSERT（实际业务中最常见）
INSERT INTO products (sku, name, category, unit_price, status)
VALUES
    ('TL-SG1024', 'SG1024千兆交换机', '交换机', 459.00, 'active'),
    ('TL-SG1048', 'SG1048千兆交换机', '交换机', 899.00, 'active'),
    ('TL-WDR7660', 'WDR7660双频路由器', '路由器', 199.00, 'active')
ON CONFLICT (sku) DO UPDATE SET
    unit_price = EXCLUDED.unit_price,
    status = EXCLUDED.status
RETURNING id, sku, unit_price;

-- 6. 条件UPSERT：只在特定条件下更新
INSERT INTO products (sku, name, category, unit_price, status)
VALUES ('TL-WR886N', '886N无线路由器', '路由器', 99.00, 'active')
ON CONFLICT (sku) DO UPDATE SET
    unit_price = EXCLUDED.unit_price
WHERE products.unit_price < EXCLUDED.unit_price;  -- 只涨价不降价

-- 7. 对比MySQL写法
-- MySQL:
--   INSERT INTO t (a,b) VALUES (1,2)
--   ON DUPLICATE KEY UPDATE b = VALUES(b);
--   -- 然后要 SELECT LAST_INSERT_ID() 拿ID
--
-- PG:
--   INSERT INTO t (a,b) VALUES (1,2)
--   ON CONFLICT (a) DO UPDATE SET b = EXCLUDED.b
--   RETURNING id, a, b;
--   -- 一条SQL搞定，不用二次查询
