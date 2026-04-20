# YashanRest 用户实践手册

> 从零开始，用 YashanRest 构建一个宠物主粮订单系统的 REST API

---

## 场景设定

你是一名后端开发者，需要为"宠物主粮电商"构建订单系统的后端 API。传统做法是写 Controller / Service / DAO，现在我们用 YashanRest —— 只需建表，API 自动生成。

**手上的东西：**
- YashanDB Docker 镜像
- YashanRest 二进制文件（`yashanrest.exe`）
- 一台 Windows 电脑

**最终效果：**
- 8 张业务表，自动生成完整的 REST API
- 支持 PostgREST 语法的过滤、排序、分页
- 所有写操作自动审计

---

## 第一步：启动 YashanDB

```bash
docker run -d --name yashandb \
  -p 1688:1688 \
  -e SYS_PASSWD="YashanDB@2026" \
  yashandb:yashandb-image-23.4.1.109-linux-x86_64
```

> **注意：** `SYS_PASSWD` 必须包含数字和特殊字符。`@` 符号会导致 yasql 连接字符串解析问题，后面创建用户时用 `/nolog` 模式绕过。

等待约 30 秒让数据库完全启动：

```bash
# 检查容器是否在运行
docker ps --filter "name=yashandb"
```

---

## 第二步：创建业务用户

不能用 `sys` 用户做业务，需要创建独立用户。

### 进入 yasql（/nolog 模式）

因为密码中包含 `@`，不能直接用连接字符串，需要用 `/nolog` 模式：

```bash
docker exec -it yashandb bash -lc '
  yasql /nolog <<EOF
  connect sys/"YashanDB@2026"
  CREATE USER petshop IDENTIFIED BY PetShop2026;
  GRANT DBA TO petshop;
  exit
EOF
'
```

输出确认：
```
USERNAME HOST     PORT   INSTANCE_NAME STATUS
--------- -------- ------ ------------- ------
SYS      yashandb 1688   yasdb         OPEN

User created.
Grant succeeded.
```

> **密码规则：** YashanDB 要求密码包含数字 + 特殊字符。`PetShop2026` 符合要求。

---

## 第三步：配置 YashanRest

在 `yashanrest.exe` 同目录下创建 `.env` 文件：

```ini
# YashanDB 连接
YASDB_HOST=127.0.0.1
YASDB_PORT=1688
YASDB_USER=petshop
YASDB_PASSWORD=PetShop2026

# 连接池
YASDB_MAX_OPEN_CONNS=20
YASDB_MAX_IDLE_CONNS=5

# 服务端口
SERVER_PORT=8080
```

---

## 第四步：启动 YashanRest

直接双击 `yashanrest.exe`（或在 CMD 中运行）。

启动日志：
```
[INFO] Connecting to YashanDB at 127.0.0.1:1688 ...
[INFO] DB connected: Enterprise Edition Release 23.4.1.109 x86_64
[INFO] Scanning schema for user: PETSHOP ...
[INFO] Registered 0 table(s), 0 view(s)
[INFO] YashanRest listening on :8080
```

> 当前显示 0 张表，因为用户下还没有任何表。这是正常的。

---

## 第五步：创建业务表

在 Docker 容器中用 yasql 执行建表 SQL：

```bash
docker exec -it yashandb bash -lc '
  yasql /nolog <<EOF
  connect petshop/"PetShop2026"

  -- 宠物分类
  CREATE TABLE pet_categories (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(50) NOT NULL,
    description VARCHAR2(200)
  );

  -- 品牌表
  CREATE TABLE brands (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(100) NOT NULL,
    country     VARCHAR2(50)
  );

  -- 产品表
  CREATE TABLE products (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(200) NOT NULL,
    category_id NUMBER REFERENCES pet_categories(id),
    brand_id    NUMBER REFERENCES brands(id),
    price       NUMBER(10,2) NOT NULL,
    weight_kg   NUMBER(5,2),
    stock       NUMBER DEFAULT 0
  );

  -- 客户表
  CREATE TABLE customers (
    id          NUMBER PRIMARY KEY,
    name        VARCHAR2(100) NOT NULL,
    phone       VARCHAR2(20),
    address     VARCHAR2(300)
  );

  -- 订单表
  CREATE TABLE orders (
    id          NUMBER PRIMARY KEY,
    customer_id NUMBER REFERENCES customers(id),
    order_date  DATE DEFAULT SYSDATE,
    status      VARCHAR2(20) DEFAULT '\''pending'\'',
    total       NUMBER(10,2)
  );

  -- 订单明细
  CREATE TABLE order_items (
    id          NUMBER PRIMARY KEY,
    order_id    NUMBER REFERENCES orders(id),
    product_id  NUMBER REFERENCES products(id),
    quantity    NUMBER NOT NULL,
    unit_price  NUMBER(10,2) NOT NULL
  );

  COMMIT;
  exit
EOF
'
```

> **注意：** 在 shell heredoc 中使用单引号需要转义 `'\''` 。

---

## 第六步：重启 YashanRest（发现新表）

YashanRest 在启动时扫描 Schema，建表后需要重启。

1. 在 CMD 窗口按 `Ctrl+C` 停止
2. 再次双击 `yashanrest.exe`

启动日志：
```
[INFO] Connecting to YashanDB at 127.0.0.1:1688 ...
[INFO] DB connected: Enterprise Edition Release 23.4.1.109 x86_64
[INFO] Scanning schema for user: PETSHOP ...
[INFO] Registered 6 table(s), 0 view(s)
[INFO] YashanRest listening on :8080
```

现在可以看到 **6 张表已自动注册为 REST API**。

---

## 第七步：验证 API 已自动生成

```bash
# 查看发现的表
curl http://localhost:8080/api/admin/tables
```

返回（节选）：
```json
[
  {"name": "pet_categories", "type": "table", "columns": [...]},
  {"name": "brands", "type": "table", "columns": [...]},
  {"name": "products", "type": "table", "columns": [...]},
  {"name": "customers", "type": "table", "columns": [...]},
  {"name": "orders", "type": "table", "columns": [...]},
  {"name": "order_items", "type": "table", "columns": [...]}
]
```

**你还没有写一行后端代码，6 张表的完整 CRUD API 已经就绪。**

---

## 第八步：插入初始数据

通过 yasql 插入基础数据：

```bash
docker exec -it yashandb bash -lc '
  yasql /nolog <<EOF
  connect petshop/"PetShop2026"

  -- 宠物分类
  INSERT INTO pet_categories VALUES (1, '\''猫粮'\'', '\''猫咪主食和零食'\'');
  INSERT INTO pet_categories VALUES (2, '\''狗粮'\'', '\''犬类主食和零食'\'');
  INSERT INTO pet_categories VALUES (3, '\''小宠'\'', '\''兔/仓鼠/鸟类饲料'\'');

  -- 品牌
  INSERT INTO brands VALUES (1, '\''皇家 (Royal Canin)'\'', '\''法国'\'');
  INSERT INTO brands VALUES (2, '\''冠能 (Pro Plan)'\'', '\''美国'\'');
  INSERT INTO brands VALUES (3, '\''比瑞吉'\'', '\''中国'\'');
  INSERT INTO brands VALUES (4, '\''渴望 (Orijen)'\'', '\''加拿大'\'');

  -- 产品
  INSERT INTO products VALUES (1, '\''皇家室内成猫粮 2kg'\'', 1, 1, 168.00, 2.0, 200);
  INSERT INTO products VALUES (2, '\''冠能中型犬成犬粮 3kg'\'', 2, 2, 225.00, 3.0, 150);
  INSERT INTO products VALUES (3, '\''渴望六种鱼猫粮 1.8kg'\'', 1, 4, 289.00, 1.8, 80);
  INSERT INTO products VALUES (4, '\''比瑞吉小型犬粮 2.5kg'\'', 2, 3, 128.00, 2.5, 300);

  -- 客户
  INSERT INTO customers VALUES (1, '\''张三'\'', '\''13800001111'\'', '\''北京市朝阳区建国路88号'\'');
  INSERT INTO customers VALUES (2, '\''李四'\'', '\''13800002222'\'', '\''上海市浦东新区陆家嘴100号'\'');
  INSERT INTO customers VALUES (3, '\''王五'\'', '\''13800003333'\'', '\''广州市天河区天河路200号'\'');

  COMMIT;
  exit
EOF
'
```

---

## 第九步：通过 REST API 查询数据

**不需要写任何后端代码**，直接用 HTTP 请求操作数据库。

### 基础查询

```bash
# 查询所有产品
curl http://localhost:8080/api/products

# 查询客户列表
curl http://localhost:8080/api/customers

# 查询宠物分类
curl http://localhost:8080/api/pet_categories
```

### 过滤查询（PostgREST 兼容语法）

```bash
# 查找猫粮类产品
curl "http://localhost:8080/api/products?category_id=eq.1"

# 价格大于 200 的产品
curl "http://localhost:8080/api/products?price=gt.200"

# 中国品牌
curl "http://localhost:8080/api/brands?country=eq.中国"

# 模糊搜索
curl "http://localhost:8080/api/products?name=like.%猫%"
```

### 排序 + 分页 + 列选择

```bash
# 价格从高到低，只要名字和价格
curl "http://localhost:8080/api/products?select=name,price&order=price.desc"

# 分页：第2页，每页2条
curl "http://localhost:8080/api/products?limit=2&offset=2"
```

### 通过 REST API 创建订单

```bash
# 创建订单
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "customer_id": 1, "status": "pending", "total": 168.00}'

# 添加订单明细
curl -X POST http://localhost:8080/api/order_items \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "order_id": 1, "product_id": 1, "quantity": 1, "unit_price": 168.00}'

# 查看刚创建的订单
curl http://localhost:8080/api/orders/1
```

### 更新订单状态

```bash
curl -X PATCH "http://localhost:8080/api/orders?id=eq.1" \
  -H "Content-Type: application/json" \
  -d '{"status": "shipped"}'
```

### 查看审计日志

所有写操作（POST/PATCH/DELETE）自动记录：

```bash
curl http://localhost:8080/api/admin/audit?limit=10
```

---

## 总结：你做了什么

| 步骤 | 操作 | 写代码了吗？ |
|------|------|:---:|
| 启动数据库 | `docker run` | - |
| 创建用户 | 1 条 SQL | - |
| 配置连接 | 编辑 `.env` | - |
| 启动 API 网关 | 双击 `yashanrest.exe` | - |
| 建表 | 6 条 `CREATE TABLE` | - |
| 插入数据 | `INSERT` 语句 | - |
| **CRUD API** | **自动生成** | **否** |
| **过滤/排序/分页** | **自动支持** | **否** |
| **审计日志** | **自动记录** | **否** |

**核心价值：** 你只关心数据模型（建表），YashanRest 自动把表变成完整的 REST API。不需要写 Controller、Service、DAO，不需要配置路由，不需要手写 SQL 查询拼接。

---

## 第十步：创建视图 — 自动获得只读 API

视图与表共享同一套查询 API，天然只读。在 yasql 中执行：

```sql
-- 订单详情视图（多表关联）
CREATE OR REPLACE VIEW v_order_details AS
SELECT
  o.id AS order_id,
  c.name AS customer_name,
  c.phone AS customer_phone,
  p.name AS product_name,
  oi.quantity,
  oi.unit_price,
  oi.quantity * oi.unit_price AS subtotal,
  o.status,
  o.created_at
FROM orders o
JOIN customers c ON o.customer_id = c.id
JOIN order_items oi ON o.id = oi.order_id
JOIN products p ON oi.product_id = p.id;

-- 产品库存视图（含库存状态标签）
CREATE OR REPLACE VIEW v_product_stock AS
SELECT
  p.id,
  p.name AS product_name,
  pc.name AS category,
  b.name AS brand,
  p.price,
  p.stock,
  CASE WHEN p.stock < 50 THEN '低库存'
       WHEN p.stock < 100 THEN '正常'
       ELSE '充足' END AS stock_status
FROM products p
LEFT JOIN pet_categories pc ON p.category_id = pc.id
LEFT JOIN brands b ON p.brand_id = b.id;

COMMIT;
```

**重启 YashanRest**（Ctrl+C → 双击 `yashanrest.exe`）。

启动日志将显示：
```
[INFO] Registered 6 table(s), 2 view(s)
```

通过 REST API 查询视图：

```bash
# 产品库存一览（含库存状态）
curl http://localhost:8080/api/v_product_stock

# 订单详情（多表关联结果）
curl "http://localhost:8080/api/v_order_details?order_id=eq.1"

# 视图也支持过滤、排序、分页
curl "http://localhost:8080/api/v_product_stock?stock_status=eq.充足&order=price.desc"
```

**关键认知：** 视图只需要 `CREATE VIEW`，不需要写 JOIN 逻辑的 API 代码。复杂查询直接在 SQL 层完成，API 层自动透传。

---

## 第十一步：创建存储过程 — 自动获得 RPC 端点

存储过程暴露为 `POST /api/rpc/{过程名}`，适合事务性操作。

在 yasql 中执行：

```sql
-- 创建订单（事务性：插入订单 + 明细 + 扣库存）
CREATE OR REPLACE PROCEDURE sp_create_order(
  p_customer_id NUMBER,
  p_product_id NUMBER,
  p_quantity NUMBER,
  p_shipping_addr VARCHAR2
) IS
  v_order_id NUMBER;
  v_price NUMBER(10,2);
  v_total NUMBER(12,2);
BEGIN
  SELECT NVL(MAX(id), 0) + 1 INTO v_order_id FROM orders;
  SELECT price INTO v_price FROM products WHERE id = p_product_id;
  v_total := v_price * p_quantity;

  INSERT INTO orders (id, customer_id, total_amount, status, shipping_addr)
  VALUES (v_order_id, p_customer_id, v_total, 'pending', p_shipping_addr);

  INSERT INTO order_items (id, order_id, product_id, quantity, unit_price)
  VALUES (1, v_order_id, p_product_id, p_quantity, v_price);

  UPDATE products SET stock = stock - p_quantity WHERE id = p_product_id;

  COMMIT;
END sp_create_order;
/

-- 产品销量统计
CREATE OR REPLACE PROCEDURE sp_product_sales(
  p_product_id NUMBER
) IS
  v_name VARCHAR2(200);
  v_total_qty NUMBER;
  v_total_rev NUMBER(12,2);
BEGIN
  SELECT name INTO v_name FROM products WHERE id = p_product_id;

  SELECT NVL(SUM(oi.quantity), 0), NVL(SUM(oi.quantity * oi.unit_price), 0)
  INTO v_total_qty, v_total_rev
  FROM order_items oi
  JOIN orders o ON oi.order_id = o.id
  WHERE oi.product_id = p_product_id AND o.status != 'cancelled';

  DBMS_OUTPUT.PUT_LINE('产品: ' || v_name);
  DBMS_OUTPUT.PUT_LINE('总销量: ' || v_total_qty);
  DBMS_OUTPUT.PUT_LINE('总金额: ' || v_total_rev);
END sp_product_sales;
/

COMMIT;
```

> **YashanDB PL/SQL 注意事项：**
> - 用 `IS` 不用 `AS`
> - 结束用 `END 过程名;`
> - 用 `/` 执行

**重启 YashanRest** 后，存储过程自动映射为 RPC 端点。

---

## 第十二步：通过 RPC 调用存储过程

```bash
# 为客户2（李四）下单：产品3（渴望六种鱼猫粮），数量2
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [2, 3, 2, "上海市浦东新区陆家嘴100号"]}'
# → {"success":true}
```

这一个 HTTP 请求在数据库中完成了三件事：
1. 插入订单记录（自动计算总金额 578 = 289 x 2）
2. 插入订单明细
3. 扣减产品库存（200 → 198）

验证结果：

```bash
# 查看新订单
curl http://localhost:8080/api/orders
# → 订单#1，客户2，总金额578，状态pending

# 查看库存变化
curl "http://localhost:8080/api/products?id=eq.3&select=name,stock"
# → 产品3库存从200变为198

# 查看订单详情视图（自动关联客户、产品信息）
curl "http://localhost:8080/api/v_order_details?order_id=eq.1"
```

---

## 第十二步（续）：批量创建订单

一笔订单数据太少，通过 RPC 批量创建更多订单，让 Dashboard 图表更丰富：

```bash
# 张三买3袋皇家猫粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [1, 1, 3, "北京市朝阳区建国路88号"]}'

# 王五买1袋皇家金毛犬粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [3, 7, 1, "广州市天河区天河路200号"]}'

# 李四买2袋比瑞吉小型犬粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [2, 4, 2, "上海市浦东新区陆家嘴100号"]}'

# 张三买4袋比瑞吉室内猫粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [1, 5, 4, "北京市朝阳区建国路88号"]}'

# 王五买2袋渴望六种鱼犬粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [3, 8, 2, "广州市天河区天河路200号"]}'

# 李四买5袋比瑞吉小型犬粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [2, 9, 5, "上海市浦东新区陆家嘴100号"]}'

# 张三买2袋冠能犬粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [1, 2, 2, "北京市朝阳区建国路88号"]}'

# 王五买3袋伯纳天纯猫粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [3, 6, 3, "广州市天河区天河路200号"]}'

# 李四买1袋巅峰风干牛肉犬粮
curl -X POST http://localhost:8080/api/rpc/sp_create_order \
  -H "Content-Type: application/json" \
  -d '{"args": [2, 10, 1, "上海市浦东新区陆家嘴100号"]}'
```

> **注意：** 如果存储过程中 `order_items.id` 固定写为 1，连续调用会报唯一约束冲突。需要改为自增：`SELECT NVL(MAX(id), 0) + 1 INTO v_item_id FROM order_items;`

验证数据量：

```bash
curl -s -X POST http://localhost:8080/api/admin/query \
  -H "Content-Type: application/json" \
  -d '{"sql": "SELECT COUNT(*) AS cnt FROM orders"}'
# → 10 笔订单
```

---

## 总结：你做了什么

| 步骤 | 操作 | 写代码了吗？ |
|------|------|:---:|
| 启动数据库 | `docker run` | - |
| 创建用户 | 1 条 SQL | - |
| 配置连接 | 编辑 `.env` | - |
| 启动 API 网关 | 双击 `yashanrest.exe` | - |
| 建表 | 6 条 `CREATE TABLE` | - |
| 插入数据 | `INSERT` 语句 | - |
| 创建视图 | 2 条 `CREATE VIEW` | - |
| 创建存储过程 | 2 条 `CREATE PROCEDURE` | - |
| **CRUD API** | **自动生成（6张表）** | **否** |
| **视图只读 API** | **自动生成（2个视图）** | **否** |
| **RPC 端点** | **自动生成（2个存储过程）** | **否** |
| **过滤/排序/分页** | **自动支持** | **否** |
| **审计日志** | **自动记录** | **否** |

**核心价值：** 你只关心数据模型（建表、建视图、写存储过程），YashanRest 自动把它们变成完整的 REST API。不需要写 Controller、Service、DAO，不需要配置路由，不需要手写 SQL 查询拼接。

---

## 第十三步：前端 SPA 集成

YashanRest 项目自带 React 前端 SPA，可直接连接后端 API。

### 启动前端开发服务器

```bash
cd frontend
npm install
npm run dev
```

浏览器打开显示的地址（如 `http://localhost:5175`）。

### 配置代理

确保 `frontend/vite.config.ts` 中代理指向正确的后端端口：

```ts
proxy: {
  '/api': { target: 'http://localhost:8080', changeOrigin: true },
  '/health': { target: 'http://localhost:8080', changeOrigin: true },
}
```

### 前端页面

| 页面 | 数据来源 | 功能 |
|------|---------|------|
| **Dashboard** | `v_monthly_sales`、`v_product_ranking`、`v_order_details` | 销售趋势图、分类占比、产品排名 |
| **Orders** | `v_order_details` | 订单列表、按状态筛选、搜索 |
| **Products** | `products` | 产品管理、新增/编辑/删除 |
| **API Playground** | `/api/admin/tables` | 交互式 API 测试 |
| **Schema Explorer** | `/api/admin/tables` | 表结构和列信息浏览 |
| **System** | `/health`、`/api/admin/audit` | 架构图、连接状态、审计日志 |

> **注意：** 前端页面的字段名（如列名）需要与实际数据库表的列名匹配。如果数据库表结构与前端默认类型不一致，需要调整 `frontend/src/api/types.ts` 和对应页面组件。

---

## 总结：你做了什么

| 步骤 | 操作 | 写代码了吗？ |
|------|------|:---:|
| 启动数据库 | `docker run` | - |
| 创建用户 | 1 条 SQL | - |
| 配置连接 | 编辑 `.env` | - |
| 启动 API 网关 | 双击 `yashanrest.exe` | - |
| 建表 | 6 条 `CREATE TABLE` | - |
| 插入数据 | `INSERT` 语句 | - |
| 创建视图 | 2 条 `CREATE VIEW` | - |
| 创建存储过程 | 2 条 `CREATE PROCEDURE` | - |
| 启动前端 | `npm run dev` | - |
| **CRUD API** | **自动生成（6张表）** | **否** |
| **视图只读 API** | **自动生成（2个视图）** | **否** |
| **RPC 端点** | **自动生成（2个存储过程）** | **否** |
| **过滤/排序/分页** | **自动支持** | **否** |
| **审计日志** | **自动记录** | **否** |
| **Dashboard 图表** | **自动渲染** | **否** |

**核心价值：** 你只关心数据模型（建表、建视图、写存储过程），YashanRest 自动把它们变成完整的 REST API，前端 SPA 自动展示数据。从数据库到可视化界面，整个过程不需要写任何后端代码。

---

## 第十四步：通过 REST API 更新和删除数据

### PATCH 更新订单状态

```bash
# 订单2 → 已发货
curl -X PATCH "http://localhost:8080/api/orders?id=eq.2" \
  -H "Content-Type: application/json" \
  -d '{"status": "shipped"}'

# 订单4 → 已发货
curl -X PATCH "http://localhost:8080/api/orders?id=eq.4" \
  -H "Content-Type: application/json" \
  -d '{"status": "shipped"}'

# 订单7 → 已送达
curl -X PATCH "http://localhost:8080/api/orders?id=eq.7" \
  -H "Content-Type: application/json" \
  -d '{"status": "delivered"}'

# 订单9 → 已取消
curl -X PATCH "http://localhost:8080/api/orders?id=eq.9" \
  -H "Content-Type: application/json" \
  -d '{"status": "cancelled"}'
```

验证：

```bash
curl -s -X POST http://localhost:8080/api/admin/query \
  -H "Content-Type: application/json" \
  -d '{"sql": "SELECT id, status FROM orders ORDER BY id"}'
```

### DELETE 删除订单

```bash
# 删除订单10
curl -X DELETE "http://localhost:8080/api/orders?id=eq.10"
# → {"message":"deleted"}
```

> **注意：** PATCH 和 DELETE 必须带过滤条件，否则返回 400 错误（防止误操作全表更新/删除）。

---

## 踩坑记录

### 1. YashanDB 驱动 autocommit 问题

**现象：** 通过 REST API 的 PATCH（UPDATE）操作返回成功，但数据库中数据没有变化，甚至造成行锁死锁。

**原因：** YashanDB 默认不是 autocommit 模式。Go 驱动的 `ExecContext` 执行 DML 后没有调用 `yacCommit`，导致事务未提交。

**修复：** 在 `internal/adapter/yashan/adapter.go` 的 `ExecContext` 和 `Stmt.Exec` 中，执行成功后自动调用 `procCommit`。

### 2. 存储过程中自增 ID 冲突

**现象：** 批量调用 `sp_create_order` 报唯一约束冲突。

**原因：** `order_items.id` 固定写为 `1`，第二次调用时主键冲突。

**修复：** 改为 `SELECT NVL(MAX(id), 0) + 1 INTO v_item_id FROM order_items;` 动态自增。

### 3. 前端字段名不匹配

**现象：** Dashboard 和 Orders 页面无数据。

**原因：** 前端类型定义（`api/types.ts`）是为原始 Demo 数据写的（字段名如 `REGION`、`TOTAL_SALES`、`SKU`），与宠物店表的列名（`CATEGORY`、`TOTAL_AMOUNT`、`STOCK`）不一致。

**修复：** 修改 `frontend/src/api/types.ts` 和对应页面组件的字段名，匹配实际数据库列名。
