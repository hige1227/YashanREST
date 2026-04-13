# 新项目数据库选型指南

> TP-Link 内部技术规范（草案）
> 版本：1.0
> 作者：叶藻辉（DBA/BASIS）
> 日期：2026年10月

---

## 1. 总则

- 新项目数据库选型应综合考虑业务需求、技术复杂度、运维成本
- 优先选择公司已有运维能力的数据库
- 不允许未经评估直接引入新的数据库类型

## 2. 选型决策树

```
新项目需求
  │
  ├── SAP/工厂遗留系统对接 → Oracle（维持现状）
  │
  ├── 简单管理后台（纯CRUD） → PG + NocoDB（不需要开发排期）
  │
  ├── 内部工具/查询平台 → PG + PostgREST/Supabase（零/少后端代码）
  │     ├── 不需要用户认证 → PostgREST
  │     └── 需要认证/实时推送 → Supabase
  │
  ├── 标准业务系统
  │     ├── 简单CRUD为主 → PG + PostgREST（API层） + Java（复杂逻辑）
  │     ├── 需要JSONB/全文搜索/向量搜索 → PG（MySQL做不到）
  │     └── 其他标准业务 → PG 或 MySQL（均可，PG优先）
  │
  └── 已有MySQL的存量系统 → 维持MySQL（不强制迁移）
```

## 3. 各场景推荐方案

### 场景A：简单管理后台
**推荐**：PG + NocoDB
- 适用：数据录入、查询、状态管理
- 优势：5分钟部署，业务自助操作
- 不需要开发排期

### 场景B：内部工具/数据平台
**推荐**：PG + PostgREST + Vue前端
- 适用：数据查询、报表、Dashboard
- 优势：后端零代码，只需要前端开发
- 如需Auth/Realtime → 升级到 Supabase

### 场景C：标准业务系统（新建）
**推荐**：PG + Java Spring Boot
- 适用：有复杂业务逻辑的正式系统
- 架构：Vue + Java + PG
- Java接入PG只需改2行配置

### 场景D：标准业务系统（存量MySQL）
**推荐**：维持MySQL
- 不强制迁移，运行良好的系统不动
- 新模块可考虑接PG

### 场景E：SAP/工厂系统
**推荐**：维持Oracle
- SAP生态依赖Oracle，不改
- 跨系统查询可通过PG FDW实现

## 4. PostgreSQL vs MySQL 选型对比

| 维度 | 选PG | 选MySQL |
|------|------|---------|
| JSONB灵活字段 | 需要 → PG | 不需要 → 都行 |
| 全文搜索 | 中文搜索 → PG | 简单搜索 → 都行 |
| 向量搜索/AI | 需要 → PG (pgvector) | MySQL不支持 |
| PostgREST/Supabase | 需要 → PG | 不需要 → 都行 |
| 窗口函数/CTE | 复杂分析 → PG更强 | 简单查询 → 都行 |
| 团队经验 | DBA支持PG | 开发熟悉MySQL |
| 运维工具生态 | PG生态丰富 | MySQL生态也丰富 |

**简单原则**：新项目默认PG，除非有明确理由用MySQL。

## 5. 技术栈组合

| 组合 | 适用场景 | 复杂度 |
|------|---------|--------|
| PG + NocoDB | 简单管理后台 | 低 |
| PG + PostgREST + Vue | 查询/展示平台 | 低-中 |
| PG + Supabase + Vue | 需要Auth/Realtime的平台 | 中 |
| PG + Java Spring Boot + Vue | 标准业务系统 | 中-高 |
| PG + Java + PostgREST(部分API) | 混合模式 | 中 |

## 6. 运维保障

- DBA团队负责PG实例的部署、备份、监控、调优
- 开发团队无PG运维负担
- 已建立：
  - [ ] PG生产部署检查清单
  - [ ] 备份与恢复SOP
  - [ ] 监控告警方案
  - [ ] PostgREST/NocoDB/Supabase 部署文档

## 7. 审批流程

1. 新项目立项时填写《数据库选型申请》
2. DBA评估并给出建议
3. 技术委员会审批（核心系统）/ DBA直接审批（内部工具）
4. DBA负责部署和初始化

---

*本指南随项目积累持续更新。*
