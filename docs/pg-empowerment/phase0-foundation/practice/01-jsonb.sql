-- ==============================================
-- JSONB 练习：PG最强大的非关系型能力
-- 对比：MySQL的JSON类型功能弱很多
-- ==============================================

-- 1. 基础存取
CREATE TABLE IF NOT EXISTS jsonb_demo (
    id SERIAL PRIMARY KEY,
    name TEXT,
    config JSONB DEFAULT '{}'
);

-- 插入JSONB数据
INSERT INTO jsonb_demo (name, config) VALUES
('路由器A', '{"wifi": "WiFi 6", "speed": "AX3000", "ports": 4, "tags": ["家用","高速"]}'),
('摄像头B', '{"resolution": "2K", "night_vision": true, "storage": "SD", "tags": ["安防","户外"]}'),
('交换机C', '{"ports": 24, "poe": true, "managed": true, "tags": ["企业","机房"]}');

-- 2. 查询操作符
-- -> 取JSON对象（返回JSONB）
SELECT name, config->'wifi' AS wifi FROM jsonb_demo;

-- ->> 取文本值（返回TEXT）
SELECT name, config->>'wifi' AS wifi_text FROM jsonb_demo;

-- @> 包含查询（超级有用！MySQL做不到的高效查询）
SELECT * FROM jsonb_demo WHERE config @> '{"poe": true}';

-- ? 键是否存在
SELECT * FROM jsonb_demo WHERE config ? 'wifi';

-- ?| 任一键存在
SELECT * FROM jsonb_demo WHERE config ?| array['wifi', 'poe'];

-- ?& 所有键都存在
SELECT * FROM jsonb_demo WHERE config ?& array['ports', 'managed'];

-- 3. JSONB数组操作
-- 查询tags数组包含某值
SELECT * FROM jsonb_demo WHERE config->'tags' @> '"家用"';

-- 展开数组
SELECT name, jsonb_array_elements_text(config->'tags') AS tag FROM jsonb_demo;

-- 4. JSONB路径查询（PG 12+，类似JSONPath）
SELECT * FROM jsonb_demo WHERE jsonb_path_exists(config, '$.ports ? (@ > 10)');

-- 5. JSONB局部更新（不用整个替换！MySQL做不到）
UPDATE jsonb_demo
SET config = jsonb_set(config, '{speed}', '"AX5400"')
WHERE name = '路由器A';

-- 添加新字段
UPDATE jsonb_demo
SET config = config || '{"firmware": "v2.1"}'::jsonb
WHERE name = '路由器A';

-- 删除字段
UPDATE jsonb_demo
SET config = config - 'firmware'
WHERE name = '路由器A';

-- 6. GIN索引（JSONB查询加速的关键）
CREATE INDEX idx_demo_config ON jsonb_demo USING GIN (config);
-- 支持 @>, ?, ?|, ?& 操作符

CREATE INDEX idx_demo_config_path ON jsonb_demo USING GIN (config jsonb_path_ops);
-- 只支持 @>，但更小更快

-- 7. 实用模式：JSONB做灵活扩展字段
-- 不同品类的产品有不同属性，JSONB完美解决
-- 传统做法：EAV表（entity-attribute-value）→ 查询慢、写法复杂
-- PG做法：一个JSONB字段 + GIN索引 → 查询快、写法简洁

-- 清理
-- DROP TABLE IF EXISTS jsonb_demo;
