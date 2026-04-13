# PostgreSQL 备份与恢复策略

> 适用于：试点项目生产环境

## 备份层次

```
层次1: pg_dump 每日逻辑备份    → 快速恢复单个数据库/表
层次2: pg_basebackup 每周全量   → 灾难恢复
层次3: WAL归档 持续             → 点恢复(PITR)，配合层次2使用
```

## 1. 每日逻辑备份 (pg_dump)

```bash
#!/bin/bash
# /opt/scripts/pg_backup_daily.sh
# crontab: 0 2 * * * /opt/scripts/pg_backup_daily.sh

set -euo pipefail

BACKUP_DIR="/data/backups/daily"
DB_LIST="pilot_db sales_demo"
PGUSER="pgadmin"
DATE=$(date +%Y%m%d_%H%M)
RETAIN_DAYS=7

mkdir -p $BACKUP_DIR

for DB in $DB_LIST; do
    OUTFILE="$BACKUP_DIR/${DB}_${DATE}.dump"
    echo "[$(date)] Backing up $DB..."
    pg_dump -U $PGUSER -Fc -Z5 $DB > $OUTFILE
    echo "[$(date)] Done: $(du -h $OUTFILE | cut -f1)"
done

# 清理过期备份
find $BACKUP_DIR -name "*.dump" -mtime +$RETAIN_DAYS -delete
echo "[$(date)] Cleanup done. Retained last $RETAIN_DAYS days."
```

### 恢复方法
```bash
# 恢复整个数据库
pg_restore -U pgadmin -d pilot_db -c pilot_db_20260401_0200.dump

# 只恢复某张表
pg_restore -U pgadmin -d pilot_db -t orders pilot_db_20260401_0200.dump

# 导出为纯SQL（用于检查或迁移）
pg_restore -f output.sql pilot_db_20260401_0200.dump
```

## 2. 每周全量物理备份 (pg_basebackup)

```bash
#!/bin/bash
# /opt/scripts/pg_basebackup_weekly.sh
# crontab: 0 3 * * 0 /opt/scripts/pg_basebackup_weekly.sh

set -euo pipefail

BACKUP_DIR="/data/backups/basebackup"
DATE=$(date +%Y%m%d)
RETAIN_WEEKS=4

mkdir -p $BACKUP_DIR/$DATE

echo "[$(date)] Starting base backup..."
pg_basebackup \
    -U repl_user \
    -D $BACKUP_DIR/$DATE \
    -Ft -z \
    -P \
    --checkpoint=fast \
    --wal-method=stream

echo "[$(date)] Base backup done: $(du -sh $BACKUP_DIR/$DATE | cut -f1)"

# 清理4周前的备份
find $BACKUP_DIR -maxdepth 1 -type d -mtime +$((RETAIN_WEEKS * 7)) -exec rm -rf {} +
```

## 3. WAL归档（持续）

### postgresql.conf 配置
```ini
wal_level = replica
archive_mode = on
archive_command = 'test ! -f /data/pg_archive/%f && cp %p /data/pg_archive/%f'
archive_timeout = 300   # 最多5分钟归档一次（即使WAL没写满）
```

### WAL归档清理
```bash
# 清理已不需要的WAL（保留最近一次basebackup之后的）
# 使用pg_archivecleanup
pg_archivecleanup /data/pg_archive $(cat /data/backups/basebackup/latest/backup_label | grep 'START WAL' | awk '{print $6}')
```

## 4. 时间点恢复 (PITR)

当需要恢复到某个具体时间点（例如误删数据后）：

```bash
# 1. 停止PG
pg_ctl stop -D /var/lib/postgresql/16/main

# 2. 移走当前数据目录
mv /var/lib/postgresql/16/main /var/lib/postgresql/16/main.bak

# 3. 恢复最近的base backup
tar xzf /data/backups/basebackup/20260401/base.tar.gz -C /var/lib/postgresql/16/main

# 4. 配置恢复参数
cat > /var/lib/postgresql/16/main/postgresql.auto.conf << EOF
restore_command = 'cp /data/pg_archive/%f %p'
recovery_target_time = '2026-04-01 14:30:00+08'
recovery_target_action = 'promote'
EOF

# 5. 创建恢复信号文件
touch /var/lib/postgresql/16/main/recovery.signal

# 6. 启动PG（自动进入恢复模式）
pg_ctl start -D /var/lib/postgresql/16/main

# 7. 验证数据正确后，删除恢复配置
```

## 5. 备份验证

每月一次恢复演练：
```bash
# 在测试环境恢复并验证
createdb -U pgadmin pilot_db_test
pg_restore -U pgadmin -d pilot_db_test latest_backup.dump

# 验证数据完整性
psql -U pgadmin -d pilot_db_test -c "SELECT count(*) FROM orders;"
psql -U pgadmin -d pilot_db_test -c "SELECT count(*) FROM customers;"

# 清理
dropdb -U pgadmin pilot_db_test
```

## 6. 监控告警

- 备份脚本执行失败 → 邮件/企业微信告警
- WAL归档延迟 > 10分钟 → 告警
- 备份文件大小异常（比上次小50%以上） → 告警
- 磁盘空间不足（备份目录 < 20%） → 告警
