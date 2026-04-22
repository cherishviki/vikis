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
- `MYSQL_DSN`
- `REDIS_ADDR`
- `REDIS_PASSWORD`
- `REDIS_DB`
- `SESSION_TTL_HOURS`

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

## 默认本地连接

- MySQL：`127.0.0.1:3307`
- Redis：`127.0.0.1:6380`
