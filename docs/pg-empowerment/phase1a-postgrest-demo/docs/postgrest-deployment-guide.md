# PostgREST 部署指南

> 内部文档 | 作者：叶藻辉 | 2026年4月

## 1. 什么是PostgREST

PostgREST是一个独立的Web服务器，直接把PostgreSQL数据库转换为RESTful API。

**核心能力**：
- 表 → 自动生成CRUD API
- 视图 → 自动生成只读API
- PG权限系统 → 自动控制API访问
- 零代码：不需要写Controller、Service、DAO

**对比传统方式**：

| | 传统 Java Spring Boot | PostgREST |
|---|---|---|
| 一个CRUD接口 | Controller + Service + Mapper + XML | PG建表即可 |
| 联表查询 | 写SQL + 手动映射DTO | PG建视图即可 |
| 权限控制 | Spring Security + 自定义逻辑 | PG ROLE + RLS |
| 上线一个新表 | 需要后端开发排期 | DBA建表，API自动生成 |

## 2. 快速启动

### 前置条件
- Docker & Docker Compose
- 网络可访问Docker Hub（或提前拉取镜像）

### 一键启动
```bash
cd phase1a-postgrest-demo
docker compose up -d
```

### 启动后可用的服务
| 服务 | 地址 | 用途 |
|------|------|------|
| PostgreSQL | localhost:5432 | 数据库 |
| PostgREST | localhost:3000 | REST API |
| Swagger UI | localhost:8080 | API文档 |

### 验证
```bash
# 查看所有API端点
curl http://localhost:3000/

# 查询客户列表
curl http://localhost:3000/customers

# 查询订单详情（含明细）
curl http://localhost:3000/order_details

# 查询月度看板
curl http://localhost:3000/monthly_dashboard
```

## 3. API使用指南

### 3.1 基础查询
```bash
# 全部记录
GET /orders

# 分页
GET /orders?limit=10&offset=0

# 排序
GET /orders?order=order_date.desc

# 选择字段
GET /orders?select=id,order_no,status,total_amount
```

### 3.2 过滤条件
```bash
# 等于
GET /orders?status=eq.shipped

# 大于/小于
GET /orders?total_amount=gte.10000

# 包含
GET /orders?status=in.(shipped,delivered)

# 模糊匹配
GET /customers?name=like.*科技*

# 日期范围
GET /orders?order_date=gte.2026-01-01&order_date=lte.2026-03-31

# 组合条件
GET /orders?status=eq.delivered&total_amount=gte.5000&order=total_amount.desc
```

### 3.3 联表查询（PostgREST嵌入资源）
```bash
# 订单+客户信息
GET /orders?select=*,customers(name,region,channel)

# 订单+明细+产品
GET /orders?select=*,order_items(*,products(name,sku,category))

# 客户+其所有订单
GET /customers?select=*,orders(order_no,status,total_amount)
```

### 3.4 JSONB查询
```bash
# 查询specs中的wifi字段
GET /products?specs->>wifi=eq.WiFi 6

# 查询specs包含特定键值
GET /products?specs=cs.{"poe":true}

# 查询extra中的物流单号
GET /orders?extra->>logistics=like.SF*
```

### 3.5 写操作
```bash
# 创建订单
POST /orders
Content-Type: application/json
{
  "order_no": "ORD-2026-04001",
  "customer_id": 1,
  "order_date": "2026-04-01",
  "status": "pending",
  "total_amount": 5990.00
}

# 更新订单状态
PATCH /orders?id=eq.1
Content-Type: application/json
{ "status": "shipped" }

# 批量创建（数组）
POST /order_items
Content-Type: application/json
[
  {"order_id": 51, "product_id": 1, "quantity": 5, "unit_price": 599.00},
  {"order_id": 51, "product_id": 2, "quantity": 10, "unit_price": 249.00}
]

# UPSERT
POST /products
Content-Type: application/json
Prefer: resolution=merge-duplicates
{ "sku": "TL-XDR6080", "unit_price": 549.00 }
```

### 3.6 业务视图（最有价值的部分）
```bash
# 订单详情（自动联表+JSON聚合）
GET /order_details?region=eq.华南

# 区域销售排名
GET /regional_sales_ranking?month=eq.2026-03-01&order=rank

# 产品热度Top 10
GET /product_ranking?order=total_sold.desc&limit=10

# 渠道分析
GET /channel_analysis?channel=eq.代理商

# 月度看板
GET /monthly_dashboard?order=month.desc&limit=6
```

## 4. 安全配置

### 当前配置（Phase 1A Demo环境）
- `web_anon` 角色：只读，用于匿名访问
- `web_user` 角色：读写，用于认证用户
- 无JWT认证（Demo环境简化）

### 生产环境升级路径
1. 配置JWT Secret
2. 启用RLS策略
3. 升级到Supabase（Phase 3，内置Auth）

## 5. 运维操作

### 查看PostgREST日志
```bash
docker logs -f sales-postgrest
```

### 重载PostgREST配置（不停服务）
```bash
docker kill -s SIGUSR1 sales-postgrest
```

### 刷新物化视图
```bash
docker exec sales-pg psql -U pgadmin -d sales_demo \
  -c "REFRESH MATERIALIZED VIEW CONCURRENTLY monthly_dashboard;"
```

### 数据备份
```bash
docker exec sales-pg pg_dump -U pgadmin sales_demo > backup_$(date +%Y%m%d).sql
```

## 6. 常见问题

**Q: 新建了表/视图，API里看不到？**
A: PostgREST会自动检测Schema变更。如果没生效，发送SIGUSR1信号重载。

**Q: 返回的JSON字段顺序不对？**
A: PostgREST按数据库列顺序返回。用`select`参数指定字段顺序。

**Q: 性能怎么样？**
A: PostgREST是Haskell编写的高性能服务器。单实例可处理数千QPS。瓶颈通常在PG查询本身。

**Q: 能和现有Java项目共存吗？**
A: 可以。简单CRUD走PostgREST，复杂业务逻辑走Java，连同一个PG。
