# Vikings

Vikings 是一个“信海”式鼓励短句阅读应用。用户可以在公开海域浏览陌生人的信，也可以在私密海域保存自己的内容；阅读时支持点赞、收藏、评论、语音评论、举报、主题切换和声效设置。项目包含 Next.js 前端、Go API、MySQL、Redis 和本地语音文件上传能力。

## 当前功能

- 账号系统：注册、登录、刷新 token、获取当前用户。
- 阅读模式：公开海域和私密海域切换。
- 信封 feed：滚轮或滑动切换下一封，支持系统信笺和用户信笺混排。
- 发布信封：支持公开发布或仅自己可见。
- 互动能力：点赞、收藏、文字评论、语音评论、举报。
- 个人入口：顶部身份区域可查看最近喜欢/收藏，并进入应用内详情视图。
- 详情视图：左侧展示点赞内容，右侧展示收藏内容，可返回主阅读页。
- 主题与声场：支持前端主题切换、动效状态和音效开关。
- 管理能力：管理员可导入系统语录、维护敏感词。
- 语音上传：API 本地文件存储，不依赖对象存储服务。

## 技术栈

- 前端：TypeScript、Next.js、React
- 后端：Go、Gin
- 数据：MySQL、Redis
- 脚本：Python
- 本地基础设施：Docker Compose

项目当前不引入 UI 组件库、CSS 框架、ORM、消息队列或对象存储，优先保持依赖简单。

## 目录结构

```text
Vikings/
├── apps/
│   └── web/                    # Next.js 前端
│       ├── app/
│       │   ├── app-shell.tsx    # 主交互状态和页面装配
│       │   ├── globals.css      # 全局基础样式
│       │   ├── styles/          # 视觉重做样式
│       │   └── ui/              # 页面区块、展示工具和主题配置
│       └── lib/                 # API 客户端和类型
├── services/
│   └── api/                     # Go API 服务
│       ├── cmd/server/          # 服务入口
│       ├── internal/config/     # 配置读取
│       ├── internal/http/       # HTTP handler 和路由
│       ├── internal/service/    # 业务逻辑
│       ├── internal/store/      # 数据库访问和 schema
│       └── uploads/             # 本地上传文件目录
├── deploy/docker/compose.yml    # MySQL 和 Redis 本地依赖
├── tools/scripts/               # 本地检查脚本
├── docs/                        # 补充文档
└── .env.example                 # 环境变量示例
```

## 环境要求

- Node.js 24+
- npm 11+
- Go 1.22+
- Python 3.12+
- Docker / Docker Compose

## 快速启动

1. 启动 MySQL 和 Redis：

```bash
cd deploy/docker
docker compose -f compose.yml up -d
```

2. 启动 Go API：

```bash
cd services/api
go run ./cmd/server
```

3. 启动 Next.js 前端：

```bash
cd apps/web
npm install
npm run dev
```

4. 打开页面：

```text
http://localhost:3000
```

## 默认端口

- 前端：`3000`
- 后端 API：`8080`
- MySQL：`3307`
- Redis：`6380`

## 环境变量

根目录提供 [.env.example](./.env.example) 作为参考。当前本地开发默认值与示例基本一致，不复制环境文件也可以启动。

常用变量：

```text
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
APP_PORT=8080
APP_BASE_URL=http://localhost:8080
MYSQL_DSN=vikings:vikings@tcp(127.0.0.1:3307)/vikings?charset=utf8mb4&parseTime=true&loc=Local
REDIS_ADDR=127.0.0.1:6380
UPLOAD_DIR=./uploads
```

## 常用命令

前端构建检查：

```bash
cd apps/web
npm run build
```

后端启动：

```bash
cd services/api
go run ./cmd/server
```

环境检查：

```bash
python3 tools/scripts/check_env.py
```

健康检查：

```bash
curl http://localhost:8080/api/health
```

## 主要接口

- `GET /api/health`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/users/me`
- `PATCH /api/v1/users/me/preference-mode`
- `GET /api/v1/feed/public?cursor&limit=10&mode=multi`
- `GET /api/v1/feed/private?cursor&limit=10&mode=single`
- `POST /api/v1/quotes`
- `POST /api/v1/quotes/{quoteId}/like`
- `POST /api/v1/quotes/{quoteId}/favorite`
- `POST /api/v1/quotes/{quoteId}/comments`
- `GET /api/v1/quotes/{quoteId}/comments`
- `POST /api/v1/comments/{commentId}/like`
- `POST /api/v1/comments/voice/upload-url`
- `PUT /api/v1/uploads/{objectKey}`
- `POST /api/v1/reports`
- `POST /api/v1/admin/system-quotes/import`
- `POST /api/v1/admin/moderation/keywords`

数据库结构定义在 [services/api/internal/store/schema.sql](./services/api/internal/store/schema.sql)。服务启动时会自动补齐所需表，并兼容早期骨架阶段留下的旧 `users` 表结构。

## 业务规则

- 新库中的第一个注册用户会自动成为管理员。
- 注册后默认进入多人模式。
- 单人模式展示自己创建和自己收藏的内容。
- 多人模式按用户语录与系统语录混排。
- 评论支持文本或语音二选一。
- 语音评论限制为 `30 秒 / 5MB`。
- 前端不会修复数据库中已经损坏的文本内容；异常内容会显示前端占位提示。

## 开发约定

- 前端请求协议集中在 `apps/web/lib/api.ts`，不要随意改变接口契约。
- 共享类型集中在 `apps/web/lib/types.ts`。
- 页面主状态在 `apps/web/app/app-shell.tsx`，展示区块在 `apps/web/app/ui/app-sections.tsx`。
- 视觉重做样式主要在 `apps/web/app/styles/visual-refactor.css`。
- 后端路由和 handler 在 `services/api/internal/http/handlers.go`。
- 数据库变更需要同步更新 `services/api/internal/store/schema.sql`。
- 每次完成有意义的修改后使用中文 git commit 说明。

## 已知限制

- “我的喜欢 / 收藏”当前基于已加载 feed 数据展示，不是独立分页接口。
- 语音文件使用本地磁盘目录，生产环境需要额外规划持久化和访问策略。
- 管理面板是 MVP 能力，权限只区分普通用户和管理员。

更多启动说明见 [docs/setup.md](./docs/setup.md)。
