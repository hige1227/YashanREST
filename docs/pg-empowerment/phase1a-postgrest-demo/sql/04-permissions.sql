-- ==============================================
-- Phase 1A: PostgREST 权限配置
-- PostgREST使用PG原生角色系统控制API访问
-- ==============================================

-- 1. 创建PostgREST需要的角色

-- authenticator: PostgREST进程使用的连接角色
CREATE ROLE authenticator NOINHERIT LOGIN PASSWORD 'postgrest@2026';

-- web_anon: 匿名访问角色（未认证请求）
CREATE ROLE web_anon NOLOGIN;

-- web_user: 认证用户角色（携带JWT的请求）
CREATE ROLE web_user NOLOGIN;

-- authenticator可以切换到这两个角色
GRANT web_anon TO authenticator;
GRANT web_user TO authenticator;

-- 2. 匿名角色权限（只读）
GRANT USAGE ON SCHEMA public TO web_anon;

-- 表：只能读
GRANT SELECT ON customers TO web_anon;
GRANT SELECT ON products TO web_anon;
GRANT SELECT ON orders TO web_anon;
GRANT SELECT ON order_items TO web_anon;

-- 视图：全部可读
GRANT SELECT ON order_details TO web_anon;
GRANT SELECT ON country_sales_ranking TO web_anon;
GRANT SELECT ON product_ranking TO web_anon;
GRANT SELECT ON channel_analysis TO web_anon;
GRANT SELECT ON order_status_summary TO web_anon;
GRANT SELECT ON monthly_dashboard TO web_anon;

-- 3. 认证用户权限（读写）
GRANT USAGE ON SCHEMA public TO web_user;

-- 表：可读写
GRANT SELECT, INSERT, UPDATE ON customers TO web_user;
GRANT SELECT, INSERT, UPDATE ON products TO web_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON orders TO web_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON order_items TO web_user;

-- 序列权限（INSERT需要）
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO web_user;

-- 视图
GRANT SELECT ON order_details TO web_user;
GRANT SELECT ON country_sales_ranking TO web_user;
GRANT SELECT ON product_ranking TO web_user;
GRANT SELECT ON channel_analysis TO web_user;
GRANT SELECT ON order_status_summary TO web_user;
GRANT SELECT ON monthly_dashboard TO web_user;

-- 4. 对未来新建对象的默认权限
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT ON TABLES TO web_anon;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE ON TABLES TO web_user;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT USAGE, SELECT ON SEQUENCES TO web_user;
