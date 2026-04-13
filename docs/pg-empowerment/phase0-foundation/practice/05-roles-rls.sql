-- ==============================================
-- 权限模型 + 行级安全(RLS) 练习
-- MySQL没有RLS，Oracle有VPD但配置复杂
-- PG的RLS是PostgREST/Supabase安全的基石
-- ==============================================

-- 1. Role体系（PG的权限基础）

-- 创建角色（不能登录，用于权限分组）
CREATE ROLE readonly;
CREATE ROLE readwrite;
CREATE ROLE api_user;

-- 创建用户（可以登录的角色）
CREATE ROLE sales_user LOGIN PASSWORD 'sales123';
CREATE ROLE warehouse_user LOGIN PASSWORD 'warehouse123';

-- 角色继承
GRANT readonly TO sales_user;
GRANT readwrite TO warehouse_user;

-- 2. Schema级别隔离（比MySQL的数据库隔离更灵活）
CREATE SCHEMA IF NOT EXISTS sales;
CREATE SCHEMA IF NOT EXISTS warehouse;

-- 不同schema可以有同名表，互不干扰
-- 这就是为什么PostgREST可以用schema来分API版本

-- 3. 表级权限
GRANT SELECT ON ALL TABLES IN SCHEMA public TO readonly;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO readwrite;
-- DELETE权限不给，防误删

-- 对未来新建的表也自动授权
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT ON TABLES TO readonly;

-- 4. 列级权限（MySQL也有但用得少，PG更常用）
-- 场景：销售只能看客户名和区域，不能看联系方式
REVOKE ALL ON customers FROM sales_user;
GRANT SELECT (id, name, region, channel, created_at) ON customers TO sales_user;
-- contact字段(JSONB含电话邮箱)不授权

-- 5. 行级安全(RLS) — PG的杀手级功能

-- 开启RLS
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;

-- 策略：销售只能看自己区域的订单
CREATE POLICY region_isolation ON orders
    FOR SELECT
    USING (
        customer_id IN (
            SELECT id FROM customers
            WHERE region = current_setting('app.current_region', true)
        )
    );

-- 使用：设置会话变量后查询自动过滤
-- SET app.current_region = '华南';
-- SELECT * FROM orders;  -- 只能看到华南区域的订单

-- 策略：普通用户不能删除已发货订单
CREATE POLICY no_delete_shipped ON orders
    FOR DELETE
    USING (status NOT IN ('shipped', 'delivered'));

-- 6. RLS + PostgREST 实战模式
-- PostgREST通过JWT传递用户信息，RLS自动过滤

-- 创建PostgREST使用的角色
CREATE ROLE web_anon NOLOGIN;  -- 匿名访问
CREATE ROLE web_user NOLOGIN;  -- 认证用户

GRANT USAGE ON SCHEMA public TO web_anon, web_user;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO web_anon;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO web_user;

-- 基于JWT claims的RLS策略
-- PostgREST会把JWT里的role映射到PG角色
-- 自定义claim可以用 current_setting('request.jwt.claims', true) 读取

-- 7. RLS调试技巧
-- 表的owner默认不受RLS限制，要强制：
-- ALTER TABLE orders FORCE ROW LEVEL SECURITY;

-- 查看当前角色
SELECT current_user, current_role, session_user;

-- 查看表上的所有策略
SELECT * FROM pg_policies WHERE tablename = 'orders';

-- 临时切换角色测试权限
-- SET ROLE sales_user;
-- SELECT * FROM orders;  -- 受RLS限制
-- RESET ROLE;

-- 清理（如需）
-- DROP POLICY IF EXISTS region_isolation ON orders;
-- DROP POLICY IF EXISTS no_delete_shipped ON orders;
-- ALTER TABLE orders DISABLE ROW LEVEL SECURITY;
-- DROP ROLE IF EXISTS readonly, readwrite, api_user, sales_user, warehouse_user, web_anon, web_user;
-- DROP SCHEMA IF EXISTS sales CASCADE;
-- DROP SCHEMA IF EXISTS warehouse CASCADE;
