# Mode v2.0

餐饮门店全栈管理系统，基于 Go 微服务 + Vue 3 前端构建。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.25 / go-zero / GORM / MySQL / Redis / etcd |
| 前端 | Vue 3 / TypeScript / Vite / Element Plus |
| 部署 | Docker Compose / Kubernetes / Nginx |

## 项目结构

```
mode-v2/
├── service/              # 后端微服务
│   ├── gateway/          # API 网关（:8080）
│   ├── menu/             # 菜品管理（:8081）
│   ├── order/            # 订单管理（:8082）
│   ├── inventory/        # 库存管理（:8083）
│   ├── signage/          # 数字标牌（:8084）
│   ├── user/             # 员工管理（:8085）
│   ├── member/           # 会员系统（:8086）
│   ├── pay/              # 支付服务（:8087）
│   ├── notify/           # 消息通知（:8088）
│   └── data/             # 数据分析（:8089）
├── web/                  # 前端应用
│   ├── admin/            # 管理后台 SPA
│   ├── kds/              # 厨房显示系统
│   ├── signage/          # 数字标牌展示端
│   └── customer/         # 顾客端（H5 / 微信小程序）
├── common/               # 公共库（JWT / 响应封装 / 验证码）
├── deploy/               # 部署配置（Docker / K8s / Nginx）
├── sql/                  # 数据库建表脚本
└── Makefile
```

## 服务说明

### 后端服务

| 服务 | 端口 | 职责 |
|------|------|------|
| gateway | 8080 | API 反向代理，JWT 认证，RBAC 权限控制，跨域处理 |
| menu | 8081 | 菜品/分类 CRUD，规格/加料/套餐/限时菜单，图片上传 |
| order | 8082 | 订单生命周期（待确认→已确认→制作中→已完成），堂食/外卖/打包，桌台/排队，营收统计，外卖平台回调适配 |
| inventory | 8083 | 食材/库存管理，BOM 配方，下单自动扣减，出入库记录，采购单流程，低库存预警 |
| signage | 8084 | 数字标牌内容管理，轮播图/图文/菜单模板 |
| user | 8085 | 员工登录注册（验证码），角色权限，门店设置，考勤打卡 |
| member | 8086 | 会员管理，余额充值，积分，手机号登录，微信小程序登录 |
| pay | 8087 | 支付记录，支付渠道配置，订单支付状态更新 |
| notify | 8088 | 站内消息发送/已读标记/未读统计 |
| data | 8089 | 营收概览，日趋势，菜品排行，分类占比，订单类型分布 |

### 前端应用

| 应用 | 说明 |
|------|------|
| admin | 管理后台：仪表盘、菜品管理、订单列表/桌台/并单/结账/追踪、库存管理、厨房显示、会员管理、标牌管理、员工管理、财务管理、门店设置 |
| kds | 厨房显示：5 秒自动刷新，待制作/制作中/已完成订单卡片，超 15 分钟高亮提醒 |
| signage | 标牌展示：轮播图/图文/实时菜单三种模板，30 秒自动刷新 |
| customer | 顾客端：菜单浏览、购物车、下单、订单记录、个人中心，支持手机号和微信登录 |

## 角色权限

系统支持 6 种角色：`admin`（管理员）、`manager`（店长）、`cashier`（收银员）、`kitchen`（厨房）、`waiter`（服务员）、`customer`（顾客）。

## 快速开始

### 环境要求

- Go 1.25+
- Node.js 18+
- Docker & Docker Compose
- MySQL 8.0 / Redis 7

### 本地开发

```bash
# 1. 启动基础设施（MySQL / Redis / etcd）
make dev

# 2. 初始化 Go 依赖
make init

# 3. 运行数据库迁移
make migrate

# 4. 启动后端服务（任选）
make run-gateway
make run-menu
make run-order
# ...

# 5. 启动前端开发服务器
make admin-dev    # 管理后台 http://localhost:5173
make kds-dev      # 厨房显示 http://localhost:5174
make signage-dev  # 标牌展示 http://localhost:5175
```

### 构建

```bash
# 构建所有后端服务
make build

# 构建 Docker 镜像
make docker-build

# 部署到 Kubernetes
make k8s-deploy
```

### 安装前端依赖

```bash
make admin-install
make kds-install
make signage-install
```

## API 路由

所有 API 请求通过网关（`:8080`）转发：

| 路径前缀 | 目标服务 |
|----------|----------|
| `/api/user/` | user :8085 |
| `/api/menu/` | menu :8081 |
| `/api/order/` | order :8082 |
| `/api/inventory/` | inventory :8083 |
| `/api/signage/` | signage :8084 |
| `/api/member/` | member :8086 |
| `/api/pay/` | pay :8087 |
| `/api/notify/` | notify :8088 |
| `/api/data/` | data :8089 |

## 部署

### Docker Compose

```bash
# 启动全部服务
docker-compose -f deploy/docker-compose.yaml up -d

# 停止
docker-compose -f deploy/docker-compose.yaml down
```

### Kubernetes

```bash
kubectl apply -f deploy/k8s/
```

## Makefile 命令一览

| 命令 | 说明 |
|------|------|
| `make init` | 初始化 Go 依赖 |
| `make build` | 构建所有后端服务 |
| `make dev` | 启动本地开发环境 |
| `make dev-down` | 停止本地环境 |
| `make migrate` | 运行数据库迁移 |
| `make run-<service>` | 启动单个服务 |
| `make admin-dev` | 启动管理后台前端 |
| `make kds-dev` | 启动厨房端前端 |
| `make signage-dev` | 启动标牌端前端 |
| `make docker-build` | 构建 Docker 镜像 |
| `make k8s-deploy` | 部署到 K8s |
| `make help` | 查看所有命令 |

## 许可证

MIT
