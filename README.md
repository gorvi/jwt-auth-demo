# JWT Auth Demo

一个完整的 Go + Gin + JWT 权限控制系统，支持用户认证、角色权限控制（RBAC）、Token 刷新等功能。

## 功能特性

- ✅ 用户注册/登录
- ✅ JWT Token 认证（Access Token + Refresh Token）
- ✅ 角色权限控制（RBAC）：admin / user
- ✅ Token 自动刷新机制
- ✅ bcrypt 密码加密
- ✅ SQLite 数据库
- ✅ RESTful API

## 技术栈

- **Go 1.21+**
- **Gin** - Web 框架
- **JWT** - github.com/golang-jwt/jwt/v5
- **GORM** - ORM 框架
- **SQLite** - 数据库
- **bcrypt** - 密码加密

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置环境变量（可选）

```bash
cp .env.example .env
```

### 3. 运行服务器

```bash
go run cmd/server/main.go
```

服务器将在 `http://localhost:8080` 启动

## API 接口

### 公开接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/health` | 健康检查 |
| POST | `/api/auth/register` | 用户注册 |
| POST | `/api/auth/login` | 用户登录 |
| POST | `/api/auth/refresh` | 刷新 Token |

### 需要认证的接口

| 方法 | 路径 | 描述 | 角色 |
|------|------|------|------|
| GET | `/api/profile` | 获取当前用户信息 | user/admin |
| GET | `/api/resource` | 用户资源 | user/admin |

### 管理员接口

| 方法 | 路径 | 描述 | 角色 |
|------|------|------|------|
| GET | `/api/admin/dashboard` | 管理员仪表盘 | admin |
| GET | `/api/admin/users` | 获取所有用户 | admin |

## 使用示例

### 1. 注册用户

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

响应：
```json
{
  "message": "User registered successfully",
  "user": {
    "id": 1,
    "username": "testuser",
    "role": {
      "id": 2,
      "name": "user"
    }
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

### 2. 登录

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

### 3. 访问受保护资源

```bash
curl -X GET http://localhost:8080/api/profile \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### 4. 刷新 Token

```bash
curl -X POST http://localhost:8080/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "YOUR_REFRESH_TOKEN"
  }'
```

### 5. 注册管理员账号

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123",
    "role_name": "admin"
  }'
```

## 项目结构

```
jwt-auth-demo/
├── cmd/
│   └── server/
│       └── main.go           # 应用入口
├── internal/
│   ├── config/               # 配置管理
│   │   └── config.go
│   ├── handlers/             # 路由处理器
│   │   ├── auth_handler.go
│   │   └── protected_handler.go
│   ├── middleware/           # 中间件
│   │   └── auth.go
│   ├── models/               # 数据模型
│   │   ├── user.go
│   │   └── role.go
│   └── repository/           # 数据访问层
│       ├── user_repo.go
│       └── role_repo.go
├── pkg/
│   └── auth/                 # JWT 工具
│       ├── jwt.go
│       └── token.go
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

## 配置说明

可以通过环境变量或 `.env` 文件配置：

| 变量名 | 默认值 | 描述 |
|--------|--------|------|
| `SERVER_PORT` | 8080 | 服务器端口 |
| `DATABASE_DSN` | jwt_auth.db | SQLite 数据库路径 |
| `JWT_SECRET_KEY` | your-secret-key | JWT 签名密钥 |
| `JWT_ACCESS_TOKEN_EXPIRY` | 15 | Access Token 过期时间（分钟） |
| `JWT_REFRESH_TOKEN_EXPIRY` | 10080 | Refresh Token 过期时间（分钟，默认7天） |

## Token 过期策略

- **Access Token**: 15 分钟过期，用于访问受保护资源
- **Refresh Token**: 7 天过期，用于获取新的 Access Token

当 Access Token 过期时，使用 Refresh Token 换取新的 Token 对，无需重新登录。

## License

MIT
