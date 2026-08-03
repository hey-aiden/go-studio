# Go 工程化实践指南

## 目录
- [1. 依赖注入 Wire](#1-依赖注入-wire)
- [2. API 文档 Swagger](#2-api-文档-swagger)
- [3. 配置管理 Viper](#3-配置管理-viper)
- [4. 日志 Zap](#4-日志-zap)
- [5. CI/CD](#5-cicd)
- [6. Docker 化](#6-docker-化)

---

## 1. 依赖注入 Wire

### 为什么需要依赖注入？

解决依赖链过长的问题：

```go
// 手动管理依赖（复杂且易出错）
db := initDB()
userRepo := repository.NewUserRepository(db)
productRepo := repository.NewProductRepository(db)
orderRepo := repository.NewOrderRepository(db)
userService := service.NewUserService(userRepo, productRepo)
orderService := service.NewOrderService(orderRepo, userService, productRepo)
userHandler := handler.NewUserHandler(userService)
orderHandler := handler.NewOrderHandler(orderService)
```

### 安装 Wire

```bash
go install github.com/google/wire/cmd/wire@latest
```

### 基本用法

```go
// wire.go
//go:build wireinject
// +build wireinject

package main

import (
    "github.com/google/wire"
    "your-project/handler"
    "your-project/repository"
    "your-project/service"
)

// ProvideDB 提供数据库连接
func ProvideDB() *gorm.DB {
    db, _ := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
    return db
}

// InitializeApp 注入所有依赖
func InitializeApp() *handler.UserHandler {
    wire.Build(
        ProvideDB,
        repository.NewUserRepository,
        service.NewUserService,
        handler.NewUserHandler,
    )
    return nil
}
```

生成代码：
```bash
wire gen ./...
```

生成的 `wire_gen.go`：
```go
func InitializeApp() *handler.UserHandler {
    db := ProvideDB()
    userRepository := repository.NewUserRepository(db)
    userService := service.NewUserService(userRepository)
    userHandler := handler.NewUserHandler(userService)
    return userHandler
}
```

### Provider Sets

```go
// wire.go
var RepositorySet = wire.NewSet(
    repository.NewUserRepository,
    repository.NewProductRepository,
    repository.NewOrderRepository,
)

var ServiceSet = wire.NewSet(
    service.NewUserService,
    service.NewOrderService,
)

var HandlerSet = wire.NewSet(
    handler.NewUserHandler,
    handler.NewOrderHandler,
)

func InitializeApp() *App {
    wire.Build(
        ProvideDB,
        ProvideConfig,
        RepositorySet,
        ServiceSet,
        HandlerSet,
        NewApp,
    )
    return nil
}
```

---

## 2. API 文档 Swagger

### 安装 Swag

```bash
go install github.com/swaggo/swag/cmd/swag@latest
go get -u github.com/swaggo/gin-swagger
go get -u github.com/swaggo/files
```

### 添加注解

```go
// main.go
// @title           Gin Serve API
// @version         1.0
// @description     这是 Gin Serve 项目的 API 文档
// @host            localhost:8080
// @BasePath        /api/v1
func main() {
    router := gin.Default()
    // ...
}

// handler/user.go
// @Summary      获取用户
// @Description  根据 ID 获取用户信息
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  User
// @Failure      404  {object}  ErrorResponse
// @Router       /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
    // ...
}

// @Summary      创建用户
// @Description  创建新用户
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      CreateUserRequest  true  "User Info"
// @Success      201   {object}  User
// @Failure      400   {object}  ErrorResponse
// @Router       /users [post]
func (h *UserHandler) Create(c *gin.Context) {
    // ...
}
```

### 生成文档

```bash
swag init
```

生成的文件：
```
docs/
├── docs.go
├── swagger.json
└── swagger.yaml
```

### 集成到 Gin

```go
import (
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
    _ "your-project/docs"  // 导入生成的文档
)

func main() {
    router := gin.Default()
    
    // API 路由
    api := router.Group("/api/v1")
    {
        // ...
    }
    
    // Swagger 文档
    router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    
    router.Run(":8080")
}
```

访问：`http://localhost:8080/swagger/index.html`

---

## 3. 配置管理 Viper

### 安装

```bash
go get github.com/spf13/viper
```

### 配置文件

```yaml
# config/config.yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 5432
  username: admin
  password: secret
  database: mydb

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

jwt:
  secret: your-secret-key
  expiration: 24h
```

### 加载配置

```go
package config

import (
    "github.com/spf13/viper"
)

type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    JWT      JWTConfig      `mapstructure:"jwt"`
}

type ServerConfig struct {
    Port int    `mapstructure:"port"`
    Mode string `mapstructure:"mode"`
}

type DatabaseConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    Username string `mapstructure:"username"`
    Password string `mapstructure:"password"`
    Database string `mapstructure:"database"`
}

type RedisConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    Password string `mapstructure:"password"`
    DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
    Secret     string `mapstructure:"secret"`
    Expiration string `mapstructure:"expiration"`
}

func Load() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath("./config")
    viper.AddConfigPath(".")
    
    // 环境变量覆盖
    viper.AutomaticEnv()
    
    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }
    
    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, err
    }
    
    return &config, nil
}
```

### 使用配置

```go
func main() {
    cfg, err := config.Load()
    if err != nil {
        log.Fatal(err)
    }
    
    gin.SetMode(cfg.Server.Mode)
    router := gin.Default()
    
    // ...
    
    router.Run(fmt.Sprintf(":%d", cfg.Server.Port))
}
```

---

## 4. 日志 Zap

### 安装

```bash
go get -u go.uber.org/zap
```

### 基本用法

```go
package logger

import (
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

func Init(mode string) {
    var config zap.Config
    
    if mode == "production" {
        config = zap.NewProductionConfig()
    } else {
        config = zap.NewDevelopmentConfig()
    }
    
    config.EncoderConfig.TimeKey = "timestamp"
    config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    
    var err error
    Logger, err = config.Build()
    if err != nil {
        panic(err)
    }
}

func Info(msg string, fields ...zap.Field) {
    Logger.Info(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
    Logger.Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
    Logger.Fatal(msg, fields...)
}
```

### 在 Gin 中使用

```go
func main() {
    logger.Init("debug")
    defer logger.Logger.Sync()
    
    router := gin.New()
    
    // 日志中间件
    router.Use(LoggerMiddleware())
    router.Use(gin.Recovery())
    
    // ...
}

func LoggerMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        
        c.Next()
        
        duration := time.Since(start)
        
        logger.Logger.Info("HTTP Request",
            zap.String("method", c.Request.Method),
            zap.String("path", path),
            zap.Int("status", c.Writer.Status()),
            zap.Duration("duration", duration),
            zap.String("client_ip", c.ClientIP()),
        )
    }
}
```

### 结构化日志

```go
logger.Info("User created",
    zap.Int("user_id", 123),
    zap.String("email", "user@example.com"),
)

logger.Error("Database error",
    zap.Error(err),
    zap.String("query", "SELECT * FROM users"),
)
```

---

## 5. CI/CD

### GitHub Actions

```yaml
# .github/workflows/go.yml
name: Go CI

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.25'
    
    - name: Install dependencies
      run: go mod download
    
    - name: Run tests
      run: go test -v -race -coverprofile=coverage.out ./...
    
    - name: Upload coverage
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out
    
    - name: Build
      run: go build -v ./...
    
    - name: Run linter
      uses: golangci/golangci-lint-action@v3
      with:
        version: latest
```

### GitLab CI

```yaml
# .gitlab-ci.yml
image: golang:1.25

stages:
  - test
  - build
  - deploy

test:
  stage: test
  script:
    - go test -v -race -coverprofile=coverage.out ./...
    - go tool cover -func=coverage.out

build:
  stage: build
  script:
    - go build -o bin/app ./cmd/server
  artifacts:
    paths:
      - bin/app
    expire_in: 1 week

deploy:
  stage: deploy
  script:
    - echo "Deploying to production..."
  only:
    - main
```

---

## 6. Docker 化

### Dockerfile（多阶段构建）

```dockerfile
# 构建阶段
FROM golang:1.25-alpine AS builder

WORKDIR /app

# 安装依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .
COPY --from=builder /app/config ./config

EXPOSE 8080

CMD ["./main"]
```

### docker-compose.yml

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=postgres
      - DB_PORT=5432
      - REDIS_HOST=redis
    depends_on:
      - postgres
      - redis
    volumes:
      - ./config:/root/config

  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: mydb
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data

volumes:
  postgres_data:
  redis_data:
```

### Makefile

```makefile
.PHONY: build run test docker-build docker-up docker-down

build:
	go build -o bin/app ./cmd/server

run:
	go run ./cmd/server

test:
	go test -v -race -coverprofile=coverage.out ./...

docker-build:
	docker build -t gin-serve:latest .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f app

lint:
	golangci-lint run

swagger:
	swag init

wire:
	wire gen ./...
```

---

## 最佳实践

### 项目结构

```
gin-serve/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   ├── model/
│   └── middleware/
├── pkg/
├── config/
│   └── config.yaml
├── docs/
├── scripts/
├── .github/
│   └── workflows/
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── wire.go
├── .gitignore
└── README.md
```

### 代码质量工具

```bash
# golangci-lint 配置
# .golangci.yml
linters:
  enable:
    - gofmt
    - golint
    - govet
    - errcheck
    - staticcheck
    - unused
    - gosimple
    - structcheck
```

---

## 参考资源

- [Wire](https://github.com/google/wire)
- [Swag](https://github.com/swaggo/swag)
- [Viper](https://github.com/spf13/viper)
- [Zap](https://github.com/uber-go/zap)
