# Phase 4：展示级升级 — 视觉 + 技术深度

> 目标：面向 YashanDB 官方演示，让打开页面就觉得"这是一个有技术深度的项目"。

## 当前状态（2026-04-14） — 已完成

### 已完成
- 全局暗色主题（#0a0e1a 背景、#111827 卡片、#1e293b 边框）
- 主色调 #00d4ff（青色）+ #7c3aed（紫色）
- JetBrains Mono 等宽字体
- Header 实时连接状态指示灯（/health 轮询）
- Dashboard 四个统计卡片 + 月度销售折线图 + 地区收入饼图 + 产品 TOP8 柱状图
- System 页：6 层架构可视化（可点击展开 Go 代码）、7 张技术亮点卡片、审计日志表
- Schema Explorer：表/视图列表 + 列详情（类型颜色标记、PK 标记）+ REST 端点预览
- API Playground：交互式 API 探索器（Table/RPC 模式、参数构建器、cURL 生成、响应查看器）
- 导航：Dashboard / Orders / Products / API Playground / Schema Explorer / System

### 关键技术决策
| 决策 | 说明 |
|------|------|
| @ant-design/charts v2 | 已在 package.json，直接用 Line/Pie/Bar 组件 |
| 暗色主题 | ConfigProvider darkAlgorithm + CSS 全局覆盖 |
| 字段名小写 | admin/tables 和 admin/audit 返回小写 key，前端接口用小写 |
| 架构图用 HTML/CSS | 不用图片，用 arch-layer 类分层，可交互 |

### 新增文件
| 文件 | 说明 |
|------|------|
| `frontend/src/pages/System/index.tsx` | 架构可视化 + 连接状态 + 审计日志 |
| `frontend/src/pages/Schema/index.tsx` | Schema 浏览器 |
| `frontend/src/pages/Playground/index.tsx` | API 探索器 |

### 修改文件
| 文件 | 说明 |
|------|------|
| `frontend/src/index.css` | 暗色全局样式 + Ant Design 覆盖 |
| `frontend/src/App.tsx` | 暗色主题 token + 新路由 |
| `frontend/src/layouts/MainLayout.tsx` | 暗色布局 + 连接状态 + 新导航 |
| `frontend/src/pages/Dashboard/index.tsx` | 图表化重写 |
| `frontend/index.html` | 标题更新 |
