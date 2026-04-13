-- ==============================================
-- PostgreSQL 16 扩展初始化
-- 用途：测试环境基础扩展安装
-- ==============================================

-- 性能统计：追踪所有SQL的执行次数、耗时、行数
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;

-- 模糊搜索加速：支持 LIKE '%keyword%' 使用索引
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 向量搜索：Phase 3 pgvector + AI 使用
CREATE EXTENSION IF NOT EXISTS vector;

-- UUID生成：替代自增ID的更好选择
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 加密函数：密码哈希等
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- 验证安装
DO $$
BEGIN
  RAISE NOTICE '=== 扩展安装完成 ===';
  RAISE NOTICE 'pg_stat_statements: SQL性能统计';
  RAISE NOTICE 'pg_trgm: 模糊搜索加速';
  RAISE NOTICE 'vector: 向量搜索(pgvector)';
  RAISE NOTICE 'uuid-ossp: UUID生成';
  RAISE NOTICE 'pgcrypto: 加密函数';
END $$;
