# MeGate 防火墙管理系统

基于 MAC 与用户名的访问控制及端口转发系统。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.21 + Gin + GORM |
| 数据库 | SQLite |
| 前端 | Vue 3 + Vite + Ant Design Vue（开发），生产嵌入 Go 二进制 |
| 部署 | CentOS 7.9 + iptables + systemd，单文件二进制 |

## 快速开始

### 后端（开发）

```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

服务启动在 `http://localhost:8080`，默认管理员：`admin / admin123`

### 前端（开发）

```bash
cd frontend
npm install
npm run dev
```

开发服务器启动在 `http://localhost:3000`，自动代理 `/api` 到后端。

### 生产构建

```bash
./build.sh    # 构建前端 → 嵌入 Go 二进制 → 输出 backend/megate
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/auth/login | 登录获取 token |
| GET | /api/auth/profile | 当前用户信息 |
| GET | /api/dashboard/stats | 仪表盘统计（设备/规则/转发规则/日志/计数） |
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
| GET | /api/logs | 审计日志（分页，支持时间/源MAC/动作筛选） |

## 项目结构

```
MeGate/
├── backend/
│   ├── cmd/server/main.go      # 入口（embed webui 静态文件）
│   ├── internal/
│   │   ├── config/              # 配置
│   │   ├── database/            # 数据库初始化 + seed
│   │   ├── domain/              # GORM 模型
│   │   ├── handlers/            # HTTP 处理器
│   │   ├── middleware/          # 中间件（JWT、CORS）
│   │   └── iptables/            # iptables 操作（FORWARD + INPUT 双链）
│   ├── megate.db                # SQLite 数据库
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── api/                 # Axios 封装
│   │   ├── router/              # Vue Router
│   │   └── views/               # 页面组件（Dashboard/Bindings/Groups/Rules/Logs）
│   ├── package.json
│   └── vite.config.js
├── sql/                         # SQL 建表脚本
├── docs/                        # 部署文档
├── build.sh                     # 生产构建脚本
└── 设计文档.md
```

## 关键设计

- **MAC 地址格式校验**：前端（`validateMAC`）+ 后端（正则 `regexp.MustCompile`）双重检查，自动转大写存储。
- **设备标识**：使用 `Username` 代替 IP 地址进行设备身份绑定。
- **iptables 规则**：设备上线时在 FORWARD + INPUT 双链写入规则；ACCEPT 规则按设备分组网段（Group.Networks CIDR）生成。
- **规则删除**：通过 `-S` 列出规则 → 精确匹配 → `-D` 删除，兼容 `-d` 和非 `-d` 规则。
- **嵌入前端**：生产环境使用 `//go:embed webui/*` 将前端静态文件编译进单一二进制，无需独立前端服务。

## 生产部署

详见 `docs/deploy-centos7.md`。
