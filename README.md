# Gin Boilerplate

基于 Go + Gin 的生产级脚手架，集成 MySQL、Doris、Redis、Kafka 和结构化日志。

## 目录结构

```
.
├── cmd/
│   └── server/
│       └── main.go              # 入口：依赖注入 + 优雅关机
├── config/
│   ├── config.go                # 配置结构体 + Viper 加载器
│   ├── config.yaml              # 默认配置文件
│   └── config.docker.yaml       # Docker 环境配置文件
├── internal/                    # 业务代码（不对外暴露）
│   ├── handler/                 # HTTP 处理层（薄层，仅参数绑定 + 调用 service）
│   │   ├── health.go            # /healthz  /readyz 探针
│   │   └── user.go              # User CRUD 示例
│   ├── middleware/              # Gin 中间件
│   │   ├── auth.go              # JWT Bearer 鉴权（含替换提示）
│   │   ├── cors.go              # CORS 跨域头
│   │   ├── logger.go            # 结构化访问日志（zap）
│   │   ├── rate_limit.go        # Redis 滑动窗口限流
│   │   ├── recovery.go          # Panic 恢复 → HTTP 500
│   │   └── request_id.go        # X-Request-ID 注入/透传
│   ├── model/
│   │   └── user.go              # GORM 模型定义
│   ├── repository/
│   │   └── user.go              # 数据访问层（接口 + GORM 实现）
│   └── service/
│       └── user.go              # 业务逻辑层
├── pkg/                         # 可复用基础包（可被外部项目引用）
│   ├── database/
│   │   ├── mysql.go             # GORM MySQL 连接池
│   │   └── doris.go             # Doris 客户端（MySQL 协议 + HTTP Stream Load）
│   ├── kafka/
│   │   ├── producer.go          # 生产者（批量 + Snappy 压缩）
│   │   └── consumer.go          # 消费者（Consumer Group + 手动提交 offset）
│   ├── logger/
│   │   └── logger.go            # Zap 日志 + Lumberjack 轮转
│   ├── redis/
│   │   └── client.go            # go-redis/v9 封装
│   └── response/
│       └── response.go          # 统一 JSON 响应信封
├── router/
│   └── router.go                # 路由注册 + 全局中间件
├── Dockerfile                   # 应用镜像构建文件
├── docker-compose.yml           # 完整服务编排配置
├── Makefile
└── go.mod
```

## 快速启动

### 依赖要求

| 依赖 | 版本 |
|------|------|
| Go | 1.21+ |
| MySQL | 8.x |
| Redis | 7.x |
| Apache Kafka | 3.x |
| Apache Doris | 2.0.x |
| Docker | 20.10+ |
| Docker Compose | 2.0+ |

### 方式一：Docker Compose 部署（推荐）

使用 Docker Compose 一键启动所有服务（应用 + MySQL + Redis + Kafka + Doris）：

```bash
# 1. 克隆项目后，直接启动所有服务
docker-compose up -d

# 2. 查看服务状态
docker-compose ps

# 3. 查看应用日志
docker-compose logs -f app

# 4. 停止所有服务
docker-compose down

# 5. 停止并删除数据卷（清空数据）
docker-compose down -v
```

服务启动后访问：
- 应用 API: http://localhost:8080
- Kafka UI: http://localhost:8081
- Doris FE: http://localhost:8030

**注意**：首次启动时，Doris 需要较长时间初始化（约 60-90 秒），应用会自动等待依赖服务就绪后才启动。

### 方式二：本地运行

```bash
# 1. 拉取依赖
go mod tidy

# 2. 编辑配置（数据库 DSN、Redis 地址、Kafka Broker 等）
cp config/config.yaml config/config.local.yaml

# 3. 启动
go run ./cmd/server -config config/config.yaml

# 或使用 Makefile
make run
```

热重载（需安装 [air](https://github.com/air-verse/air)）：

```bash
make dev
```

## 默认管理员账户

服务**首次启动**时会自动在数据库中创建初始管理员账户：

| 字段 | 值 |
|------|-----|
| 用户名 | `admin` |
| 邮箱 | `admin@admin.com` |
| 密码 | `admin123456` |
| 角色 | `admin` |

> **安全提示**：生产环境请登录后立即修改密码，并在 `config.yaml` 中替换 `jwt.secret` 为随机长字符串。

## API 接口

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | /healthz | 否 | 存活探针 |
| GET | /readyz | 否 | 就绪探针 |
| **POST** | **/api/v1/auth/login** | **否** | **管理员/用户登录** |
| GET | /api/v1/users | JWT | 分页查询用户列表 |
| POST | /api/v1/users | JWT | 创建用户 |
| GET | /api/v1/users/:id | JWT | 查询单个用户 |
| PUT | /api/v1/users/:id | JWT | 更新用户 |
| DELETE | /api/v1/users/:id | JWT | 删除用户（软删除） |

## 接口测试（curl）

> 默认服务地址：`http://localhost:8080`
> 带 `🔒` 的接口需在 Header 中携带 `Authorization: Bearer <token>`

### 探针

```bash
# 存活探针
curl -s http://localhost:8080/healthz | jq

# 就绪探针
curl -s http://localhost:8080/readyz | jq
```

<details>
<summary>响应示例</summary>

```json
{"status":"ok"}
```
</details>

---

### 🔑 管理员登录（获取 Token）

```bash
# 使用用户名登录
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "account": "admin",
    "password": "admin123456"
  }' | jq
```

```bash
# 也可以使用邮箱登录
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "account": "admin@admin.com",
    "password": "admin123456"
  }' | jq
```

<details>
<summary>响应示例</summary>

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJ1c2VybmFtZSI6ImFkbWluIiwicm9sZSI6ImFkbWluIiwiaXNzIjoiZ2luLWJvaWxlcnBsYXRlIiwiaWF0IjoxNzA0MDY3MjAwLCJleHAiOjE3MDQxNTM2MDB9.xxxxx",
    "expires_at": "2024-01-02T10:00:00+08:00",
    "user": {
      "id": 1,
      "username": "admin",
      "name": "超级管理员",
      "email": "admin@admin.com",
      "role": "admin"
    }
  }
}
```
</details>

登录成功后，将 `data.token` 保存到变量，后续请求直接引用：

```bash
# 保存 Token 到 shell 变量（推荐）
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"account":"admin","password":"admin123456"}' \
  | jq -r '.data.token')

echo "Token: $TOKEN"
```

---

### 创建用户

```bash
curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "username": "zhangsan",
    "name": "张三",
    "email": "zhangsan@example.com",
    "password": "secret123"
  }' | jq
```

<details>
<summary>响应示例</summary>

```json
{
  "code": 0,
  "message": "创建成功",
  "data": {
    "id": 1,
    "name": "张三",
    "email": "zhangsan@example.com",
    "status": 1,
    "created_at": "2024-01-01T10:00:00+08:00",
    "updated_at": "2024-01-01T10:00:00+08:00"
  }
}
```
</details>

---

### 查询单个用户

```bash
curl -s http://localhost:8080/api/v1/users/1 \
  -H "Authorization: Bearer $TOKEN" | jq
```

<details>
<summary>响应示例</summary>

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "name": "张三",
    "email": "zhangsan@example.com",
    "status": 1,
    "created_at": "2024-01-01T10:00:00+08:00",
    "updated_at": "2024-01-01T10:00:00+08:00"
  }
}
```
</details>

---

### 分页查询用户列表

```bash
# 第 1 页，每页 10 条
curl -s "http://localhost:8080/api/v1/users?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN" | jq
```

<details>
<summary>响应示例</summary>

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "张三",
        "email": "zhangsan@example.com",
        "status": 1,
        "created_at": "2024-01-01T10:00:00+08:00",
        "updated_at": "2024-01-01T10:00:00+08:00"
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 10
  }
}
```
</details>

---

### 更新用户

```bash
curl -s -X PUT http://localhost:8080/api/v1/users/2 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "username": "lisi",
    "name": "李四",
    "email": "lisi@example.com",
    "password": "newpassword"
  }' | jq
```

<details>
<summary>响应示例</summary>

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "name": "李四",
    "email": "lisi@example.com",
    "status": 1,
    "created_at": "2024-01-01T10:00:00+08:00",
    "updated_at": "2024-01-01T10:05:00+08:00"
  }
}
```
</details>

---

### 删除用户

```bash
curl -s -X DELETE http://localhost:8080/api/v1/users/2 \
  -H "Authorization: Bearer $TOKEN" | jq
```

<details>
<summary>响应示例</summary>

```json
{
  "code": 0,
  "message": "删除成功"
}
```
</details>

---

### 错误响应示例

```bash
# 密码错误 → 401
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"account":"admin","password":"wrongpass"}' | jq
# {"code":401,"message":"用户名或密码错误"}

# Token 过期 → 401
curl -s http://localhost:8080/api/v1/users/1 \
  -H "Authorization: Bearer expired.token.here" | jq
# {"code":401,"message":"token 已过期，请重新登录"}

# 未携带 Token → 401
curl -s http://localhost:8080/api/v1/users | jq
# {"code":401,"message":"缺少 Authorization 请求头"}

# 用户不存在 → 404
curl -s http://localhost:8080/api/v1/users/9999 \
  -H "Authorization: Bearer $TOKEN" | jq
# {"code":404,"message":"用户不存在"}

# 请求体格式错误 → 400
curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":""}' | jq
# {"code":400,"message":"Key: 'User.Email' Error:Field validation for 'Email' failed on the 'required' tag"}

# 触发限流 → 429
# 短时间内高频请求后返回：
# {"code":429,"message":"请求过于频繁，请稍后再试"}
```

---

### 完整测试流程（一键复制）

```bash
BASE=http://localhost:8080

# 1. 登录，保存 Token
TOKEN=$(curl -s -X POST $BASE/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"account":"admin","password":"admin123456"}' \
  | jq -r '.data.token')
echo "Token: $TOKEN"

# 2. 创建普通用户
curl -s -X POST $BASE/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"username":"zhangsan","name":"张三","email":"zhangsan@example.com","password":"pass123"}' | jq

# 3. 查询用户列表
curl -s "$BASE/api/v1/users?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN" | jq

# 4. 查询 ID=2 的用户
curl -s $BASE/api/v1/users/2 \
  -H "Authorization: Bearer $TOKEN" | jq

# 5. 更新用户
curl -s -X PUT $BASE/api/v1/users/2 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"username":"lisi","name":"李四","email":"lisi@example.com","password":"pass456"}' | jq

# 6. 删除用户
curl -s -X DELETE $BASE/api/v1/users/2 \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 查看请求追踪 ID

每个响应 Header 中都携带 `X-Request-ID`，可用于全链路日志追踪：

```bash
curl -si http://localhost:8080/healthz | grep -i x-request-id
# X-Request-ID: 550e8400-e29b-41d4-a716-446655440000

# 也可以自行传入 ID（适合上游系统串联）
curl -si http://localhost:8080/healthz \
  -H "X-Request-ID: my-trace-id-001" | grep -i x-request-id
# X-Request-ID: my-trace-id-001
```

---

## 核心模块说明

### 日志（`pkg/logger`）

使用 **uber-go/zap**，结合 **lumberjack** 实现日志文件轮转。

```go
// 记录结构化日志
logger.Info("用户登录", zap.String("user_id", "123"), zap.String("ip", "1.2.3.4"))
logger.Error("数据库查询失败", zap.Error(err))

// 带固定字段的子 Logger
log := logger.With(zap.String("module", "order"))
log.Info("创建订单")
```

配置项：

| 参数 | 可选值 | 说明 |
|------|--------|------|
| `log.level` | debug / info / warn / error | 日志级别 |
| `log.format` | json / console | 输出格式（生产用 json） |
| `log.output` | stdout / file / both | 输出目标 |
| `log.file.max_size` | 数字（MB） | 单个文件最大体积 |
| `log.file.max_backups` | 数字 | 最多保留备份数 |
| `log.file.max_age` | 数字（天） | 最多保留天数 |

### MySQL（`pkg/database`）

```go
db := database.GetMySQL()  // 返回 *gorm.DB
db.WithContext(ctx).Where("status = ?", 1).Find(&users)
```

### Doris（`pkg/database`）

支持两种写入方式：

```go
client := database.GetDoris()

// ① MySQL 协议查询
rows, err := client.Query("SELECT * FROM dws_table WHERE dt = ?", "2024-01-01")

// ② HTTP Stream Load 批量导入（高吞吐）
resp, err := client.StreamLoad(&database.StreamLoadRequest{
    Table:   "dws_table",
    Format:  "json",
    JSONPaths: `["$.id","$.name","$.dt"]`,
    StripOuterArray: true,
    Data:    []byte(`[{"id":1,"name":"张三","dt":"2024-01-01"}]`),
})
```

### Redis（`pkg/redis`）

```go
// 获取底层客户端（直接使用 go-redis 原生 API）
rdb := pkgredis.GetRDB()

// 使用封装的便捷方法
client, _ := pkgredis.Init(&cfg.Redis)
_ = client.Set(ctx, "key", "value", time.Hour)
val, _ := client.Get(ctx, "key")

// 分布式锁示例
ok, _ := client.SetNX(ctx, "lock:order:1", 1, 30*time.Second)
```

### Kafka（`pkg/kafka`）

```go
// 生产者
producer := kafka.NewProducer(&cfg.Kafka)
_ = producer.Publish(ctx, []byte("key"), []byte(`{"event":"user_created","id":1}`))
_ = producer.PublishToTopic(ctx, "other-topic", nil, []byte("data"))

// 消费者（在 bgCtx 取消时自动退出）
consumer := kafka.NewConsumer(&cfg.Kafka)
_ = consumer.Subscribe(bgCtx, "user-events",
    func(ctx context.Context, msg kafka.Message) error {
        // 返回 nil → 提交 offset；返回 error → 消息重新投递
        fmt.Println(string(msg.Value))
        return nil
    })
```

### 中间件

| 中间件 | 功能 |
|--------|------|
| `Recovery` | 捕获 panic，返回 HTTP 500，记录堆栈日志 |
| `RequestID` | 注入/透传 `X-Request-ID`，贯穿全链路 |
| `Logger` | 结构化访问日志（状态码、耗时、IP 等） |
| `CORS` | 跨域响应头（生产环境建议限制域名） |
| `JWTAuth` | Bearer Token 鉴权（需替换为真实 JWT 实现） |
| `RateLimit` | Redis 滑动窗口限流，Redis 故障时自动放行 |

## 统一响应格式

所有接口返回统一的 JSON 信封：

```json
{
  "code": 0,
  "message": "success",
  "data": { ... }
}
```

分页接口：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [...],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

## Docker 常用命令

```bash
# 构建并启动所有服务
docker-compose up -d

# 只构建应用镜像
docker-compose build app

# 查看服务日志
docker-compose logs -f app
docker-compose logs -f mysql
docker-compose logs -f kafka

# 进入容器内部
docker-compose exec app sh
docker-compose exec mysql mysql -uroot -prootpassword

# 重启单个服务
docker-compose restart app

# 停止所有服务
docker-compose down

# 停止并删除所有数据卷（彻底清空数据）
docker-compose down -v

# 查看资源占用
docker-compose stats
```

### Docker 服务说明

| 服务 | 容器名 | 端口 | 说明 |
|------|--------|------|------|
| app | gin-boilerplate-app | 8080 | Go 应用服务 |
| mysql | gin-boilerplate-mysql | 3306 | MySQL 8.0 |
| redis | gin-boilerplate-redis | 6379 | Redis 7.x |
| zookeeper | gin-boilerplate-zookeeper | 2181 | Zookeeper |
| kafka | gin-boilerplate-kafka | 9092, 29092 | Kafka 3.x |
| kafka-ui | gin-boilerplate-kafka-ui | 8081 | Kafka 管理界面 |
| doris-fe | gin-boilerplate-doris-fe | 8030, 9030 | Doris FE |
| doris-be | gin-boilerplate-doris-be | 8040 | Doris BE |

### Docker 环境配置

Docker 环境使用 `config/config.docker.yaml` 配置文件，已预配置好各服务的连接信息：
- MySQL: `root:rootpassword@tcp(mysql:3306)/mydb`
- Redis: `redis:6379`
- Kafka: `kafka:29092`
- Doris: `doris-fe:9030`

### 构建注意事项

- 应用镜像使用多阶段构建，最终镜像基于 Alpine Linux，体积小巧
- `go.sum` 文件不在本地生成，而是在 Docker 构建过程中通过 `go mod tidy` 自动生成
- 应用以非 root 用户运行，增强安全性
- 包含健康检查机制，确保服务可用性

## 常用命令

```bash
make build    # 编译二进制到 ./bin/
make run      # 编译并运行
make dev      # 热重载（需 air）
make test     # 运行测试（含竞态检测 + 覆盖率）
make lint     # 代码检查（需 golangci-lint）
make tidy     # 整理 go.mod
make clean    # 清理构建产物
```
