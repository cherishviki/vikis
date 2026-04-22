# Vikings

`Vikings` 是 `vikis` 同级的新仓库，用于从零重启项目，只保留最小可运行技术骨架。

## 技术边界

- 前端：TypeScript + Next.js
- 后端：Go + Gin
- 脚本：Python 3
- 基础设施：MySQL + Redis + Docker Compose

当前不引入 C++、ORM、对象存储、消息队列、UI 组件库、CSS 框架或其他非必要依赖。

## 目录结构

```text
Vikings/
├── apps/web
├── services/api
├── tools/scripts
├── deploy/docker
└── docs
```

## 快速开始

1. 启动 MySQL 和 Redis

```bash
cd deploy/docker
docker compose up -d
```

2. 启动 Go API

```bash
cd services/api
go run ./cmd/server
```

3. 启动 Next.js 前端

```bash
cd apps/web
npm install
npm run dev
```

4. 可选检查环境

```bash
python3 tools/scripts/check_env.py
```

## 默认端口

- 前端：`3000`
- 后端：`8080`
- MySQL：`3307`
- Redis：`6380`

## 环境变量

根目录提供 [.env.example](./.env.example) 作为默认值参考。当前代码在本地开发下内置了同样的默认值，因此不复制环境文件也可以直接跑通。

## 接口

- `GET /api/health`
- `POST /api/auth/register`
- `POST /api/auth/login`
- `GET /api/auth/me`

接口会返回服务本身、MySQL、Redis 的连通状态；当依赖不可用时返回 `503`，并带上具体失败信息。

当前已包含一个最小用户闭环：

- 注册时创建 `users` 表记录
- 登录后生成 Redis 会话令牌
- 前端首页可直接完成注册、登录和当前用户状态读取

用户表结构来自 [schema.sql](./services/api/internal/store/schema.sql)，服务启动时会自动执行 `CREATE TABLE IF NOT EXISTS`。

更多说明见 [docs/setup.md](./docs/setup.md)。
