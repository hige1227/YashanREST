# PostgreSQL 生产环境部署检查清单

> 适用于：试点项目上线前检查
> 版本：PostgreSQL 16

## 1. 安装与基础配置

- [ ] PG版本确认：16.x 最新稳定版
- [ ] 操作系统：CentOS 7/8 或 Rocky Linux 9
- [ ] 数据目录：独立磁盘/分区，非系统盘
- [ ] 文件系统：ext4 或 xfs
- [ ] 时区设置：`timezone = 'Asia/Shanghai'`
- [ ] 字符集：`UTF8`，排序规则 `zh_CN.UTF-8` 或 `C`

## 2. 内存与性能参数

```ini
# postgresql.conf 关键参数

# 内存（假设服务器16GB RAM）
shared_buffers = 4GB              # 总内存的25%
effective_cache_size = 12GB       # 总内存的75%
work_mem = 32MB                   # 排序/哈希操作
maintenance_work_mem = 512MB      # VACUUM/CREATE INDEX
wal_buffers = 64MB

# 连接
max_connections = 200             # 配合PgBouncer使用
superuser_reserved_connections = 3

# WAL
wal_level = replica               # 支持流复制和逻辑复制
max_wal_size = 2GB
min_wal_size = 512MB
checkpoint_completion_target = 0.9
archive_mode = on                 # 开启WAL归档
archive_command = 'cp %p /data/pg_archive/%f'

# 查询优化
random_page_cost = 1.1            # SSD存储
effective_io_concurrency = 200    # SSD存储
default_statistics_target = 100

# 日志
log_destination = 'csvlog'
logging_collector = on
log_directory = 'pg_log'
log_filename = 'postgresql-%Y-%m-%d.log'
log_rotation_age = 1d
log_rotation_size = 100MB
log_min_duration_statement = 1000  # 慢查询阈值1秒
log_checkpoints = on
log_connections = on
log_disconnections = on
log_lock_waits = on
log_statement = 'ddl'

# 自动VACUUM
autovacuum = on
autovacuum_max_workers = 3
autovacuum_naptime = 30s
autovacuum_vacuum_threshold = 50
autovacuum_analyze_threshold = 50
```

## 3. 安全配置

- [ ] `pg_hba.conf` 限制访问来源IP
- [ ] 禁用默认 `postgres` 用户远程登录
- [ ] 应用使用独立用户，最小权限原则
- [ ] 启用 SSL（`ssl = on`）
- [ ] 密码使用 `scram-sha-256` 加密

```ini
# pg_hba.conf 示例
# TYPE  DATABASE  USER        ADDRESS          METHOD
local   all       postgres                     peer
host    all       app_user    10.0.0.0/8       scram-sha-256
host    all       all         127.0.0.1/32     scram-sha-256
host    all       all         0.0.0.0/0        reject
```

## 4. 备份策略

- [ ] pg_dump 每日逻辑备份（保留7天）
- [ ] pg_basebackup 每周全量物理备份
- [ ] WAL归档持续运行
- [ ] 备份文件异地存储
- [ ] 每月一次恢复演练

```bash
# 每日逻辑备份脚本
#!/bin/bash
BACKUP_DIR="/data/backups"
DB_NAME="pilot_db"
DATE=$(date +%Y%m%d_%H%M)
pg_dump -U pgadmin -Fc $DB_NAME > $BACKUP_DIR/${DB_NAME}_${DATE}.dump
find $BACKUP_DIR -name "*.dump" -mtime +7 -delete

# 每周全量备份
pg_basebackup -U repl_user -D /data/basebackup/$(date +%Y%m%d) -Ft -z -P
```

## 5. 监控

- [ ] `pg_stat_statements` 扩展已安装（SQL性能统计）
- [ ] 连接数监控（`pg_stat_activity`）
- [ ] 慢查询监控（`log_min_duration_statement`）
- [ ] 锁等待监控（`pg_stat_activity` + `pg_locks`）
- [ ] 表膨胀监控（`pgstattuple` 或自定义查询）
- [ ] 复制延迟监控（如有从库）
- [ ] 磁盘空间监控
- [ ] 接入公司监控平台（Zabbix/Prometheus）

```sql
-- 常用监控查询

-- 当前连接数
SELECT count(*), state FROM pg_stat_activity GROUP BY state;

-- Top 10 慢查询
SELECT query, calls, mean_exec_time, total_exec_time
FROM pg_stat_statements ORDER BY mean_exec_time DESC LIMIT 10;

-- 锁等待
SELECT pid, usename, query, wait_event_type, wait_event, state
FROM pg_stat_activity WHERE wait_event IS NOT NULL AND state = 'active';

-- 表膨胀估算
SELECT schemaname, relname, n_dead_tup, n_live_tup,
       ROUND(n_dead_tup::numeric / NULLIF(n_live_tup, 0) * 100, 1) AS dead_pct
FROM pg_stat_user_tables WHERE n_dead_tup > 1000 ORDER BY n_dead_tup DESC;
```

## 6. 连接池

- [ ] 部署 PgBouncer
- [ ] 模式：`transaction`（推荐）
- [ ] 最大连接数合理设置

```ini
# pgbouncer.ini
[databases]
pilot_db = host=127.0.0.1 port=5432 dbname=pilot_db

[pgbouncer]
listen_addr = 0.0.0.0
listen_port = 6432
pool_mode = transaction
max_client_conn = 500
default_pool_size = 20
```

## 7. 上线前最终检查

- [ ] 所有表都有主键
- [ ] 外键字段都有索引
- [ ] 查询计划检查（`EXPLAIN ANALYZE`）
- [ ] 应用连接字符串正确
- [ ] 权限最小化确认
- [ ] 备份脚本已部署并测试
- [ ] 监控告警已配置
- [ ] 回滚方案准备就绪
