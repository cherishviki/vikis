# Vikings

`Vikings` 是 `vikis` 同级的新仓库，用于从零重启项目。当前已经补到与旧版 `vikis` 接近的完整 MVP：认证、公开/私有 feed、发语录、点赞、收藏、评论、举报、管理员导入系统语录和敏感词。

## 技术边界

- 前端：TypeScript + Next.js
- 后端：Go + Gin
- 脚本：Python 3
- 基础设施：MySQL + Redis + Docker Compose

当前不引入 C++、ORM、对象存储、消息队列、UI 组件库、CSS 框架或其他非必要依赖。语音评论使用 API 本地文件上传，不依赖 MinIO。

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

## 主要接口

- `GET /api/health`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/feed/public?cursor&limit=10&mode=multi`
- `GET /api/v1/feed/private?cursor&limit=10&mode=single`
- `PATCH /api/v1/users/me/preference-mode`
- `POST /api/v1/quotes`
- `POST /api/v1/quotes/{quoteId}/like`
- `POST /api/v1/quotes/{quoteId}/favorite`
- `POST /api/v1/quotes/{quoteId}/comments`
- `POST /api/v1/comments/voice/upload-url`
- `PUT /api/v1/uploads/{objectKey}`
- `POST /api/v1/reports`
- `POST /api/v1/admin/system-quotes/import`
- `POST /api/v1/admin/moderation/keywords`

数据库结构定义在 [schema.sql](./services/api/internal/store/schema.sql)。服务启动时会自动补齐所需表，并兼容早期骨架阶段留下的旧 `users` 表结构。

## 当前规则

- 注册默认进入 `多人模式`
- 单人模式只展示“自己创建 + 自己收藏”
- 多人模式按 `用户语录 70% + 系统语录 30%` 混排
- 评论支持文本或语音二选一
- 语音限制 `30 秒 / 5MB`
- 新库中的首个注册用户自动成为管理员

更多说明见 [docs/setup.md](./docs/setup.md)。
