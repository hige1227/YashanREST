-- ==============================================
-- Phase 3C: pgvector + AI — 运维知识库语义搜索
-- 故障案例 → Embedding → 向量存储 → 语义检索
-- ==============================================

-- 确保pgvector扩展已安装
CREATE EXTENSION IF NOT EXISTS vector;

-- 运维知识库表
CREATE TABLE knowledge_articles (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    category VARCHAR(50),           -- 数据库/网络/服务器/应用/安全
    severity VARCHAR(20),           -- critical/high/medium/low
    problem TEXT NOT NULL,           -- 故障现象描述
    root_cause TEXT,                 -- 根因分析
    solution TEXT NOT NULL,          -- 解决方案
    tags TEXT[],                     -- 标签数组
    embedding vector(1536),          -- OpenAI text-embedding-ada-002 维度
    created_at TIMESTAMPTZ DEFAULT NOW(),
    created_by VARCHAR(50)
);

-- 向量索引（IVFFlat，适合中等数据量）
CREATE INDEX idx_articles_embedding ON knowledge_articles
USING ivfflat (embedding vector_cosine_ops) WITH (lists = 10);

-- 也可以用HNSW索引（查询更快，但构建更慢）
-- CREATE INDEX idx_articles_embedding_hnsw ON knowledge_articles
-- USING hnsw (embedding vector_cosine_ops) WITH (m = 16, ef_construction = 64);

-- 传统索引
CREATE INDEX idx_articles_category ON knowledge_articles (category);
CREATE INDEX idx_articles_tags ON knowledge_articles USING GIN (tags);

-- 插入示例数据（embedding字段需要通过AI API生成，这里用NULL占位）
INSERT INTO knowledge_articles (title, category, severity, problem, root_cause, solution, tags, created_by) VALUES
(
    'Oracle数据库连接数耗尽',
    '数据库',
    'critical',
    '应用报错ORA-12519，无法建立新连接。V$SESSION显示活跃连接超过processes参数限制。',
    '应用连接池配置不合理，最大连接数设置过大，叠加高峰期请求导致连接耗尽。',
    '1. 临时方案：ALTER SYSTEM SET processes=500 SCOPE=SPFILE; 重启实例。
2. 根治方案：调整应用连接池最大连接=20，空闲超时=300s。
3. 监控：添加连接数监控告警（>80%即告警）。',
    ARRAY['Oracle', '连接数', 'ORA-12519', '连接池'],
    '叶藻辉'
),
(
    'MySQL主从复制延迟超过60秒',
    '数据库',
    'high',
    '监控告警从库复制延迟Seconds_Behind_Master持续>60s。应用读写分离的查询读到旧数据。',
    '主库执行大事务（批量UPDATE 100万行），从库单线程回放导致延迟。',
    '1. 确认延迟来源：SHOW SLAVE STATUS\G 看Relay_Log_Pos是否在推进。
2. 临时方案：应用临时切回主库读。
3. 根治：开启并行复制 slave_parallel_workers=4; slave_parallel_type=LOGICAL_CLOCK。
4. 避免大事务：批量操作分批执行（每次1万行）。',
    ARRAY['MySQL', '复制延迟', '主从', '并行复制'],
    '叶藻辉'
),
(
    '服务器磁盘空间满导致数据库宕机',
    '服务器',
    'critical',
    'PG数据库突然无法写入，报错"No space left on device"。df -h显示数据盘100%。',
    'WAL日志未及时清理 + pg_log日志文件增长过快，占满磁盘空间。',
    '1. 紧急释放空间：删除旧的pg_log日志文件。
2. 清理WAL：确认备份完成后，pg_archivecleanup清理旧WAL。
3. 配置log_rotation_size=100MB防止单个日志文件过大。
4. 添加磁盘监控：<80%预警，<90%告警。',
    ARRAY['PostgreSQL', '磁盘满', 'WAL', '日志'],
    '叶藻辉'
),
(
    '网络交换机端口频繁UP/DOWN',
    '网络',
    'medium',
    '核心交换机某端口频繁flapping，连接到该端口的服务器网络时断时连。',
    '网线水晶头接触不良，或网线超过100米传输距离限制。',
    '1. 检查网线和水晶头，重新压接或更换。
2. 检查网线长度（Cat5e/Cat6超100米需使用光纤）。
3. 如果是光模块问题，检查光功率是否在正常范围。
4. 查看交换机日志确认是物理层还是协议层问题。',
    ARRAY['网络', '交换机', '端口flapping', '物理层'],
    '叶藻辉'
);

-- ========== 语义搜索函数 ==========

-- 搜索相似案例（传入Embedding向量）
CREATE OR REPLACE FUNCTION search_knowledge(
    query_embedding vector(1536),
    match_count INT DEFAULT 5,
    match_threshold FLOAT DEFAULT 0.7
)
RETURNS TABLE (
    id INT,
    title VARCHAR,
    category VARCHAR,
    severity VARCHAR,
    problem TEXT,
    solution TEXT,
    similarity FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        ka.id, ka.title, ka.category, ka.severity, ka.problem, ka.solution,
        1 - (ka.embedding <=> query_embedding) AS similarity
    FROM knowledge_articles ka
    WHERE ka.embedding IS NOT NULL
        AND 1 - (ka.embedding <=> query_embedding) > match_threshold
    ORDER BY ka.embedding <=> query_embedding
    LIMIT match_count;
END;
$$ LANGUAGE plpgsql;

-- ========== 使用流程 ==========
-- 1. 新故障发生 → 用户描述故障现象
-- 2. 前端调用AI API将描述转为Embedding向量
-- 3. 调用 search_knowledge(embedding_vector) 搜索相似案例
-- 4. 返回相似度最高的历史案例及解决方案
-- 5. 如果是新类型故障，解决后写入知识库（含Embedding）

-- 关键数据：
-- 使用 OpenAI text-embedding-ada-002 或 text-embedding-3-small
-- 向量维度 1536（ada-002）或 1536（3-small）
-- 如果用本地模型（如 BGE-M3），维度为 1024
-- 相应修改 vector(1536) → vector(1024)
