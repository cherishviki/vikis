# 启动说明

## 要求

- Node.js 24+
- npm 11+
- Go 1.22+
- Python 3.12+
- Docker / Docker Compose

## 启动顺序

### 1. 启动基础依赖

```bash
cd deploy/docker
docker compose up -d
```

### 2. 启动后端

```bash
cd services/api
go run ./cmd/server
```

默认监听 `http://localhost:8080`。

### 3. 启动前端

```bash
cd apps/web
npm install
npm run dev
```

默认监听 `http://localhost:3000`。

## 可选环境变量

### 前端

- `NEXT_PUBLIC_API_BASE_URL`

### 后端

- `APP_PORT`
- `APP_BASE_URL`
- `MYSQL_DSN`
- `REDIS_ADDR`
- `REDIS_PASSWORD`
- `REDIS_DB`
- `ACCESS_TTL_HOURS`
- `REFRESH_TTL_DAYS`
- `UPLOAD_DIR`

## 健康检查

后端提供 `GET /api/health`，示例返回：

```json
{
  "status": "ok",
  "service": "vikings-api",
  "checks": {
    "mysql": {
      "ok": true,
      "message": "connected"
    },
    "redis": {
      "ok": true,
      "message": "connected"
    }
  }
}
```

依赖异常时返回 `503`，并在 `checks` 中给出具体错误。

## 用户接口

### 注册

`POST /api/auth/register`

```json
{
  "name": "Astrid",
  "email": "astrid@example.com",
  "password": "password123"
}
```

### 登录

`POST /api/auth/login`

```json
{
  "email": "astrid@example.com",
  "password": "password123"
}
```

### 获取当前用户

`GET /api/auth/me`

请求头：

```text
Authorization: Bearer <token>
```

## 完整接口面

- `GET /api/health`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/feed/public`
- `GET /api/v1/feed/private`
- `PATCH /api/v1/users/me/preference-mode`
- `POST /api/v1/quotes`
- `POST /api/v1/quotes/:quoteId/like`
- `POST /api/v1/quotes/:quoteId/favorite`
- `POST /api/v1/quotes/:quoteId/comments`
- `POST /api/v1/comments/voice/upload-url`
- `PUT /api/v1/uploads/:objectKey`
- `POST /api/v1/reports`
- `POST /api/v1/admin/system-quotes/import`
- `POST /api/v1/admin/moderation/keywords`

## 说明

- 新数据库中的首个注册用户会被标记为管理员
- 如果 `vikings` 库里已经有旧骨架版本的 `users` 表，服务启动时会自动补列并兼容旧结构
- 本地语音文件默认写入 `services/api/uploads` 相对路径下

## 默认本地连接

- MySQL：`127.0.0.1:3307`
- Redis：`127.0.0.1:6380`
