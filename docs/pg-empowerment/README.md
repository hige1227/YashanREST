# PostgreSQL 赋能开发 — 落地项目

> 用 PG 生态帮开发团队少写代码，同时创造持续可见产出

## Roadmap 总览

```
Phase 0  基础参考        ✅ 完成    PG16 环境 + 扩展 + 差异速查
Phase 1A PostgREST Demo  ✅ 完成    充电宝海外销售平台（核心 Demo）
Phase 1B NocoDB          ⬜ 待启动   零代码管理后台
Phase 2  生产试点        ✅ 文档完成  上线检查清单 + 备份 + 监控
Phase 3  高级能力        ✅ 文档完成  JSONB / pgvector / FDW / Supabase
Phase 4  选型标准        ✅ 文档完成  全公司数据库选型决策树
```

## Phase 进度明细

### Phase 0 — PG 基础参考 ✅

- PG16 + pgvector / pg_trgm / pg_stat_statements Docker 环境
- PG vs MySQL vs Oracle 差异速查表
- SQL 核心能力练习

### Phase 1A — PostgREST Demo ✅

**充电宝海外销售平台**，证明"零 Java 代码"构建全栈应用。

| 能力 | 传统 Spring Boot | PG + PostgREST |
|------|-------------------|----------------|
| 看板 API | Controller → Service → DAO | 1 个 SQL 视图 |
| 订单 CRUD | 4 个 Controller 方法 + DTO | PostgREST 自动生成 |
| 筛选/排序/分页 | 手写 QueryWrapper / MyBatis | URL 参数，开箱即用 |
| 产品规格差异 | EAV 表或加字段 | JSONB，无需改表 |
| 后端代码量 | ~2000+ 行 | **0 行** |
| 部署 | JDK + Maven + Tomcat + ... | `docker compose up -d` |

**技术栈**：PG16 + PostgREST v12 + Vue 3 + Element Plus + ECharts + vue-i18n

**已实现**：
- 4 个页面：销售看板、订单管理、产品查询、技术说明（About）
- 6 个 SQL 分析视图自动暴露为 REST API
- 国际化：英文 / 中文 / 葡萄牙语一键切换
- Docker Compose 4 服务一键部署（PG + PostgREST + Nginx + Swagger）
- About 页面含架构对比、PostgREST 原理、生产建议
- 完整技术文档 (`docs/technical-summary.md`)

### Phase 1B — NocoDB 零代码管理后台 ⬜

- Docker Compose 已配置（接入 Phase 1A 同一数据库）
- 技术评估文档已完成（PostgREST vs NocoDB 适用场景对比）
- **待启动**：实际部署 + 截图 + 演示文档

### Phase 2 — 生产试点 ✅ 文档完成

- 上线前检查清单（性能参数、安全、连接池）
- 三层备份策略（pg_dump + pg_basebackup + WAL 归档 PITR）
- 监控方案（pg_stat_statements + 慢查询 + 锁等待 + Grafana）
- Spring Boot 迁移配置模板（仅改 2 行即可切换到 PG）

### Phase 3 — PG 高级能力 ✅ 文档完成

- JSONB 三场景实战（配置管理 / 灵活表单 / 结构化日志）
- pgvector 语义搜索（运维知识库，1536 维向量检索）
- FDW 跨库查询（Oracle FDW + MySQL FDW + 统一视图）
- Supabase 自托管（PostgREST + GoTrue Auth + Studio UI）

### Phase 4 — 数据库选型标准 ✅ 文档完成

- 选型决策树（新项目评估路径）
- 5 类场景推荐方案
- PG vs MySQL 能力矩阵
- 技术栈组合建议
- 审批流程框架

## 快速启动（Phase 1A）

```bash
cd phase1a-postgrest-demo

# 一键启动全部服务
docker compose up -d --build

# 访问地址
# 前端：      http://localhost
# Swagger：   http://localhost:8080
# PostgREST： http://localhost:3001
# PG 直连：   localhost:5433
```

## Demo 数据

充电宝海外销售场景（虚构数据，避免涉及公司真实业务）：

- 20 个海外客户，覆盖 10 个国家
- 15 款充电宝产品，9 个品类
- 50 个销售订单，100+ 条明细
- 时间跨度：2025.10 — 2026.03

## 项目结构

```
pg-empowerment/
├── phase0-foundation/                    ← PG 基础参考
│   ├── docker-compose.yml
│   ├── init-extensions.sql
│   ├── pg-vs-mysql-oracle-cheatsheet.md
│   └── practice/
│
├── phase1a-postgrest-demo/               ← 核心 Demo ⭐
│   ├── docker-compose.yml                # 4 服务：PG + PostgREST + Nginx + Swagger
│   ├── sql/
│   │   ├── 01-schema.sql
│   │   ├── 02-views.sql                  # 6 个分析视图
│   │   ├── 03-seed-data.sql
│   │   └── 04-permissions.sql
│   ├── frontend/
│   │   ├── Dockerfile                    # 两阶段构建：Node build → Nginx
│   │   ├── nginx.conf                    # SPA + /api/ 反向代理
│   │   ├── src/
│   │   │   ├── locales/                  # i18n：en / zh-CN / pt-BR
│   │   │   ├── views/                    # 4 个页面
│   │   │   ├── api/postgrest.js
│   │   │   └── router/index.js
│   │   └── package.json
│   └── docs/
│       ├── postgrest-deployment-guide.md
│       └── technical-summary.md          # 技术总结（原理 + 生产建议）
│
├── phase1b-nocodb/                       ← 零代码管理后台
│   ├── docker-compose.yml
│   └── docs/tech-evaluation-brief.md
│
├── phase2-pilot/                         ← 生产就绪文档
│   ├── docs/
│   │   ├── production-checklist.md
│   │   ├── backup-strategy.md
│   │   └── monitoring-setup.md
│   └── templates/spring-pg-config.yml
│
├── phase3-advanced/                      ← PG 高级能力
│   ├── jsonb-demo/jsonb-patterns.sql
│   ├── pgvector-demo/knowledge-base.sql
│   ├── fdw-demo/cross-db-query.sql
│   └── supabase/
│
└── phase4-standards/                     ← 选型标准
    └── docs/db-selection-guide.md
```
