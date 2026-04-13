-- ==============================================
-- Phase 3B: JSONB实战模式
-- 场景：系统配置管理 + 灵活表单
-- ==============================================

-- 场景1: 系统配置管理（替代key-value表或properties文件）
CREATE TABLE app_configs (
    id SERIAL PRIMARY KEY,
    app_name VARCHAR(100) UNIQUE NOT NULL,
    config JSONB NOT NULL DEFAULT '{}',
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    updated_by VARCHAR(50)
);

-- 插入配置
INSERT INTO app_configs (app_name, config, updated_by) VALUES
('wms-system', '{
    "database": {"host": "10.0.1.100", "port": 3306, "pool_size": 20},
    "cache": {"enabled": true, "ttl": 300, "provider": "redis"},
    "features": {"dark_mode": false, "export_excel": true, "max_upload_mb": 50},
    "notification": {"email": true, "wechat": true, "sms": false}
}', 'admin'),
('erp-portal', '{
    "database": {"host": "10.0.1.200", "port": 1521, "sid": "ERPDB"},
    "sso": {"enabled": true, "provider": "LDAP", "domain": "tp-link.com"},
    "features": {"max_users": 500, "session_timeout": 1800}
}', 'admin');

-- 查询某个配置项
SELECT config->'database'->>'host' AS db_host FROM app_configs WHERE app_name = 'wms-system';

-- 局部更新（不影响其他配置项）
UPDATE app_configs
SET config = jsonb_set(config, '{cache,ttl}', '600')
WHERE app_name = 'wms-system';

-- 添加新配置项
UPDATE app_configs
SET config = config || '{"maintenance": {"enabled": false, "message": ""}}'::jsonb
WHERE app_name = 'wms-system';

-- 查所有开启了缓存的系统
SELECT app_name FROM app_configs WHERE config @> '{"cache": {"enabled": true}}';

-- 配置变更审计（用JSONB diff）
CREATE TABLE config_audit (
    id SERIAL PRIMARY KEY,
    app_name VARCHAR(100),
    old_config JSONB,
    new_config JSONB,
    changed_at TIMESTAMPTZ DEFAULT NOW(),
    changed_by VARCHAR(50)
);

-- 场景2: 灵活表单（不同表单不同字段，无需改表结构）
CREATE TABLE form_submissions (
    id SERIAL PRIMARY KEY,
    form_type VARCHAR(50) NOT NULL,
    data JSONB NOT NULL,
    submitted_by VARCHAR(50),
    submitted_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) DEFAULT 'pending'
);

CREATE INDEX idx_form_type ON form_submissions (form_type);
CREATE INDEX idx_form_data ON form_submissions USING GIN (data);

-- 不同表单存不同结构
INSERT INTO form_submissions (form_type, data, submitted_by) VALUES
('leave_request', '{"type": "年假", "days": 3, "start_date": "2026-04-10", "reason": "家庭事务"}', '张三'),
('purchase_request', '{"item": "Dell显示器", "quantity": 5, "unit_price": 2499, "department": "开发组"}', '李四'),
('it_support', '{"category": "网络", "priority": "high", "description": "办公室WiFi断连", "location": "3楼东"}', '王五');

-- 按表单类型+字段值查询
SELECT * FROM form_submissions
WHERE form_type = 'purchase_request' AND (data->>'unit_price')::numeric > 1000;

-- 聚合分析
SELECT form_type, count(*), jsonb_object_agg(status, cnt) AS status_dist
FROM (
    SELECT form_type, status, count(*) AS cnt
    FROM form_submissions GROUP BY form_type, status
) t GROUP BY form_type;

-- 场景3: 日志结构化存储
CREATE TABLE app_logs (
    id BIGSERIAL PRIMARY KEY,
    ts TIMESTAMPTZ DEFAULT NOW(),
    level VARCHAR(10),
    service VARCHAR(50),
    message TEXT,
    context JSONB
);

-- BRIN索引（时序数据用BRIN极省空间）
CREATE INDEX idx_logs_ts ON app_logs USING BRIN (ts);
CREATE INDEX idx_logs_context ON app_logs USING GIN (context);

INSERT INTO app_logs (level, service, message, context) VALUES
('ERROR', 'order-service', 'Payment timeout', '{"order_id": 12345, "payment_gateway": "alipay", "timeout_ms": 30000, "retry": 2}'),
('WARN', 'auth-service', 'Too many login attempts', '{"user": "zhangsan", "ip": "10.0.1.55", "attempts": 5}');

-- 按context字段查询
SELECT * FROM app_logs WHERE context @> '{"payment_gateway": "alipay"}';
SELECT * FROM app_logs WHERE context->>'ip' = '10.0.1.55';
