# 智学英语助手 (Smart English Tutor)

一个基于AI的英语口语学习平台，提供个性化学习体验、实时对话练习和智能评分系统。

## 功能特性

- 🔐 **用户认证** - JWT认证，支持注册、登录、Token刷新
- 👤 **用户管理** - 个人资料管理、学习偏好设置
- 📚 **教材系统** - 分级教材、对话练习、词汇学习
- 📊 **学习进度** - 实时跟踪学习进度、学习统计
- 💬 **AI对话** - 与AI进行英语对话练习，支持WebSocket实时通信
- 🎯 **智能评分** - 发音评分、语法检查、流利度评估
- 📈 **数据统计** - 学习数据分析、进步趋势图表

## 技术栈

- **后端**: Go 1.21 + Gin框架
- **数据库**: PostgreSQL 15
- **缓存**: Redis 7
- **ORM**: GORM
- **认证**: JWT
- **API文档**: Swagger

## 快速开始

### 环境要求

- Go 1.21+
- Docker & Docker Compose
- Make (可选)

### 使用Docker Compose部署

1. 克隆仓库
```bash
git clone https://github.com/fsj00/smart-english-tutor.git
cd smart-english-tutor
```

2. 配置环境变量（可选）
```bash
# 创建 .env 文件
cp .env.example .env
# 编辑 .env 文件设置你的配置
```

3. 启动服务
```bash
docker-compose up -d
```

4. 访问服务
- API服务: http://localhost:8080
- 健康检查: http://localhost:8080/health

### 本地开发

1. 安装依赖
```bash
go mod download
```

2. 配置数据库
```bash
# 启动PostgreSQL和Redis
docker-compose up -d postgres redis
```

3. 运行应用
```bash
go run cmd/server/main.go
```

## API文档

启动服务后访问 Swagger 文档：
```
http://localhost:8080/swagger/index.html
```

### 主要API端点

#### 认证
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/login` - 用户登录
- `POST /api/v1/auth/refresh` - 刷新Token
- `POST /api/v1/auth/logout` - 用户登出

#### 用户
- `GET /api/v1/user/profile` - 获取用户资料
- `PUT /api/v1/user/profile` - 更新用户资料
- `PUT /api/v1/user/password` - 修改密码

#### 教材
- `GET /api/v1/materials` - 获取教材列表
- `GET /api/v1/materials/:id` - 获取教材详情
- `GET /api/v1/materials/categories` - 获取分类列表

#### 学习进度
- `GET /api/v1/progress/overview` - 获取进度概览
- `GET /api/v1/progress` - 获取进度列表
- `POST /api/v1/progress/start` - 开始学习
- `PUT /api/v1/progress` - 更新进度
- `POST /api/v1/progress/complete` - 完成学习

#### 对话
- `POST /api/v1/chat/sessions` - 创建会话
- `POST /api/v1/chat/messages` - 发送消息
- `GET /api/v1/chat/history` - 获取对话历史
- `GET /api/v1/chat/ws` - WebSocket连接

#### 评分
- `POST /api/v1/scores/pronunciation` - 发音评分
- `POST /api/v1/scores/grammar` - 语法检查
- `POST /api/v1/scores/fluency` - 流利度评分
- `GET /api/v1/scores/history` - 评分历史

## 项目结构

```
smart-english-tutor/
├── cmd/
│   └── server/          # 应用入口
│       └── main.go
├── internal/
│   ├── api/             # API处理器
│   ├── config/          # 配置管理
│   ├── middleware/      # 中间件
│   ├── model/           # 数据模型
│   ├── repository/      # 数据访问层
│   └── service/         # 业务逻辑层
├── migrations/          # 数据库迁移
├── docs/                # 设计文档
├── Dockerfile           # Docker镜像构建
├── docker-compose.yml   # Docker编排配置
├── go.mod               # Go模块定义
├── go.sum               # Go依赖锁定
└── README.md            # 项目说明
```

## 配置说明

应用支持通过环境变量进行配置：

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| APP_ENV | 运行环境 | development |
| LOG_LEVEL | 日志级别 | info |
| DB_HOST | 数据库主机 | localhost |
| DB_PORT | 数据库端口 | 5432 |
| DB_USER | 数据库用户 | english_tutor |
| DB_PASSWORD | 数据库密码 | password |
| DB_NAME | 数据库名称 | english_tutor |
| REDIS_HOST | Redis主机 | localhost |
| REDIS_PORT | Redis端口 | 6379 |
| JWT_SECRET | JWT密钥 | your-secret-key |
| AI_API_KEY | AI服务API密钥 | - |
| SERVER_PORT | 服务端口 | 8080 |

## 开发指南

### 添加新API

1. 在 `internal/model/` 定义请求/响应模型
2. 在 `internal/service/` 实现业务逻辑
3. 在 `internal/api/` 创建处理器
4. 在 `internal/api/router.go` 注册路由

### 数据库迁移

```bash
# 使用gorm自动迁移（开发环境）
go run cmd/server/main.go

# 或使用手动SQL迁移
psql -U english_tutor -d english_tutor -f migrations/001_init.sql
```

### 运行测试

```bash
go test ./...
```

## 生产部署

### 使用Docker Compose

```bash
# 生产环境部署
docker-compose -f docker-compose.yml up -d

# 查看日志
docker-compose logs -f app

# 停止服务
docker-compose down
```

### 安全建议

1. 修改默认的JWT密钥
2. 使用强密码保护数据库
3. 配置HTTPS（使用Nginx）
4. 定期备份数据库
5. 启用Redis密码认证

## 贡献指南

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 联系方式

- 项目地址: https://github.com/fsj00/smart-english-tutor
- 问题反馈: https://github.com/fsj00/smart-english-tutor/issues

---

Made with ❤️ by Smart English Tutor Team
