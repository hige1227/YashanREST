# PostgreSQL 监控方案

> 基于 pg_stat_statements + 自定义查询，可接入 Zabbix/Prometheus

## 1. 核心监控指标

### 1.1 连接数
```sql
-- 当前连接按状态分布
SELECT state, count(*)
FROM pg_stat_activity
WHERE backend_type = 'client backend'
GROUP BY state;

-- 按用户统计
SELECT usename, count(*)
FROM pg_stat_activity
WHERE backend_type = 'client backend'
GROUP BY usename;

-- 告警条件：总连接 > max_connections * 80%
SELECT count(*) AS current_conn,
       current_setting('max_connections')::int AS max_conn,
       ROUND(count(*)::numeric / current_setting('max_connections')::int * 100) AS usage_pct
FROM pg_stat_activity;
```

### 1.2 慢查询 (pg_stat_statements)
```sql
-- Top 10 平均耗时最长的SQL
SELECT
    LEFT(query, 100) AS query_preview,
    calls,
    ROUND(mean_exec_time::numeric, 2) AS avg_ms,
    ROUND(total_exec_time::numeric / 1000, 2) AS total_sec,
    rows
FROM pg_stat_statements
ORDER BY mean_exec_time DESC
LIMIT 10;

-- Top 10 总耗时最多的SQL（影响面最大）
SELECT
    LEFT(query, 100) AS query_preview,
    calls,
    ROUND(total_exec_time::numeric / 1000, 2) AS total_sec,
    ROUND(mean_exec_time::numeric, 2) AS avg_ms
FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT 10;

-- 重置统计（定期执行）
-- SELECT pg_stat_statements_reset();
```

### 1.3 锁等待
```sql
-- 当前锁等待
SELECT
    blocked.pid AS blocked_pid,
    blocked.usename AS blocked_user,
    LEFT(blocked.query, 80) AS blocked_query,
    blocking.pid AS blocking_pid,
    blocking.usename AS blocking_user,
    LEFT(blocking.query, 80) AS blocking_query,
    NOW() - blocked.query_start AS wait_duration
FROM pg_stat_activity blocked
JOIN pg_locks bl ON bl.pid = blocked.pid
JOIN pg_locks kl ON kl.locktype = bl.locktype
    AND kl.database IS NOT DISTINCT FROM bl.database
    AND kl.relation IS NOT DISTINCT FROM bl.relation
    AND kl.page IS NOT DISTINCT FROM bl.page
    AND kl.tuple IS NOT DISTINCT FROM bl.tuple
    AND kl.transactionid IS NOT DISTINCT FROM bl.transactionid
    AND kl.pid != bl.pid
    AND kl.granted
JOIN pg_stat_activity blocking ON blocking.pid = kl.pid
WHERE NOT bl.granted;
```

### 1.4 表膨胀
```sql
-- 死元组比例（需要VACUUM的信号）
SELECT
    schemaname || '.' || relname AS table_name,
    n_live_tup,
    n_dead_tup,
    ROUND(n_dead_tup::numeric / NULLIF(n_live_tup + n_dead_tup, 0) * 100, 1) AS dead_pct,
    last_vacuum,
    last_autovacuum,
    last_analyze
FROM pg_stat_user_tables
WHERE n_dead_tup > 1000
ORDER BY n_dead_tup DESC
LIMIT 20;
```

### 1.5 数据库大小
```sql
-- 各数据库大小
SELECT datname, pg_size_pretty(pg_database_size(datname)) AS size
FROM pg_database WHERE datistemplate = false ORDER BY pg_database_size(datname) DESC;

-- 各表大小（含索引）
SELECT
    schemaname || '.' || relname AS table_name,
    pg_size_pretty(pg_total_relation_size(relid)) AS total_size,
    pg_size_pretty(pg_relation_size(relid)) AS table_size,
    pg_size_pretty(pg_indexes_size(relid)) AS index_size
FROM pg_stat_user_tables
ORDER BY pg_total_relation_size(relid) DESC
LIMIT 20;
```

### 1.6 复制状态（如有从库）
```sql
-- 主库查看复制状态
SELECT
    client_addr,
    state,
    sent_lsn,
    write_lsn,
    flush_lsn,
    replay_lsn,
    pg_wal_lsn_diff(sent_lsn, replay_lsn) AS replay_lag_bytes
FROM pg_stat_replication;
```

## 2. 监控脚本

```bash
#!/bin/bash
# /opt/scripts/pg_health_check.sh
# crontab: */5 * * * * /opt/scripts/pg_health_check.sh

DB="pilot_db"
USER="pgadmin"
ALERT_CONN_PCT=80
ALERT_DEAD_PCT=20

# 连接数检查
CONN_PCT=$(psql -U $USER -d $DB -t -c "
SELECT ROUND(count(*)::numeric / current_setting('max_connections')::int * 100)
FROM pg_stat_activity;" | tr -d ' ')

if [ "$CONN_PCT" -gt "$ALERT_CONN_PCT" ]; then
    echo "[ALERT] Connection usage: ${CONN_PCT}%" | mail -s "PG连接数告警" dba@tp-link.com
fi

# 长事务检查（> 30分钟）
LONG_TX=$(psql -U $USER -d $DB -t -c "
SELECT count(*) FROM pg_stat_activity
WHERE state = 'idle in transaction'
AND NOW() - xact_start > interval '30 minutes';" | tr -d ' ')

if [ "$LONG_TX" -gt "0" ]; then
    echo "[ALERT] $LONG_TX long transactions detected" | mail -s "PG长事务告警" dba@tp-link.com
fi

echo "[$(date)] Health check: conn=${CONN_PCT}%, long_tx=$LONG_TX"
```

## 3. Grafana Dashboard（可选）

如果公司有 Prometheus + Grafana：
- 使用 `postgres_exporter` 采集PG指标
- 导入社区Dashboard ID: `9628`（PostgreSQL Database）
- 自定义面板添加 pg_stat_statements 的慢查询 Top N
