# MeGate 防火墙管理系统

基于 MAC 与用户名的访问控制及端口转发系统。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.21 + Gin + GORM |
| 数据库 | SQLite |
| 前端 | Vue 3 + Vite + Ant Design Vue |
| 部署 | CentOS 7.9 + iptables + systemd |

## 快速开始

### 后端

```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

服务启动在 `http://localhost:8080`，默认管理员：`admin / admin123`

### 前端

```bash
cd frontend
npm install
npm run dev
```

开发服务器启动在 `http://localhost:3000`，自动代理 `/api` 到后端。

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/auth/login | 登录获取 token |
| GET | /api/auth/profile | 当前用户信息 |
| GET | /api/dashboard/stats | 仪表盘统计 |
| GET/POST | /api/bindings | 设备绑定列表/创建 |
| PUT/DELETE | /api/bindings/:id | 更新/删除绑定 |
| POST | /api/bindings/:id/online | 切换设备上下线 |
| PUT | /api/bindings/:id/action | 设置设备动作（ACCEPT/DROP） |
| GET/POST | /api/rules | ACL 规则列表/创建 |
| PUT/DELETE | /api/rules/:id | 更新/删除规则 |
| GET/POST | /api/forward-rules | 转发规则列表/创建 |
| PUT/DELETE | /api/forward-rules/:id | 更新/删除转发规则 |
| GET/POST | /api/groups | 分组管理 |
| PUT/DELETE | /api/groups/:id | 更新/删除分组 |
| POST | /api/firewall/start | 启动防火墙 |
| POST | /api/firewall/stop | 停止防火墙 |
| POST | /api/firewall/restart | 重启防火墙 |
| GET | /api/firewall/status | 防火墙状态 |
| GET | /api/logs | 审计日志（分页） |

## 项目结构

```
MeGate/
├── backend/
│   ├── cmd/server/main.go      # 入口
│   ├── internal/
│   │   ├── config/              # 配置
│   │   ├── database/            # 数据库初始化
│   │   ├── models/              # GORM 模型
│   │   ├── handlers/            # HTTP 处理器
│   │   ├── middleware/          # 中间件（JWT、CORS）
│   │   └── iptables/            # iptables 操作
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── api/                 # Axios 封装
│   │   ├── router/              # Vue Router
│   │   └── views/               # 页面组件
│   ├── package.json
│   └── vite.config.js
├── sql/                         # SQL 建表脚本
├── docs/                        # 部署文档
└── 设计文档.md
```

## 生产部署

详见 `docs/deploy-centos7.md`。
