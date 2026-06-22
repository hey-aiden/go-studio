# Go Web 项目结构最佳实践

## 目录
- [1. 项目结构演进](#1-项目结构演进)
- [2. 标准项目布局](#2-标准项目布局)
- [3. 分层架构](#3-分层架构)
- [4. 目录说明](#4-目录说明)
- [5. 实战示例](#5-实战示例)
- [6. 依赖注入](#6-依赖注入)

---

## 1. 项目结构演进

### 阶段 1：单文件（学习阶段）

```
gin-serve/
├── main.go
└── go.mod
```

**适用场景**：快速原型、学习 Demo、简单脚本

**优点**：极简，快速上手
**缺点**：无法扩展，难以维护

---

### 阶段 2：简单分层（小项目）

```
gin-serve/
├── main.go
├── handler/
│   ├── user.go
│   └── product.go
├── model/
│   ├── user.go
│   └── product.go
└── go.mod
```

**适用场景**：小型 API、MVP、个人项目

**优点**：结构清晰，易于理解
**缺点**：缺乏业务逻辑层，handler 容易臃肿

---

### 阶段 3：标准分层（生产级）

```
gin-serve/
├── main.go
├── cmd/              # 多个可执行程序入口
├── internal/         # 私有代码（不可被外部导入）
│   ├── handler/      # 路由处理器
│   ├── service/      # 业务逻辑
│   ├── repository/   # 数据访问
│   ├── model/        # 数据模型
│   └── middleware/   # 中间件
├── pkg/              # 可被外部导入的库
├── config/           # 配置文件
├── docs/             # 文档
├── scripts/          # 构建脚本
└── go.mod
```

**适用场景**：生产项目、团队协作、长期维护

**优点**：
- 职责清晰，易于测试
- 符合 Go 社区规范
- 支持多入口程序

---

## 2. 标准项目布局

参考 [golang-standards/project-layout](https://github.com/golang-standards/project-layout)：

```
gin-serve/
├── cmd/                    # 主程序入口
│   └── server/
│       └── main.go
├── internal/               # 私有代码
│   ├── handler/           # HTTP 处理器
│   │   ├── user.go
│   │   └── product.go
│   ├── service/           # 业务逻辑
│   │   ├── user.go
│   │   └── product.go
│   ├── repository/        # 数据访问
│   │   ├── user.go
│   │   └── product.go
│   ├── model/             # 数据模型
│   │   ├── user.go
│   │   └── product.go
│   ├── middleware/        # 中间件
│   │   ├── auth.go
│   │   ├── cors.go
│   │   └── logger.go
│   └── config/            # 配置管理
│       └── config.go
├── pkg/                    # 可被外部导入的库
│   ├── util/
│   │   └── hash.go
│   └── validator/
│       └── custom.go
├── api/                    # API 定义
│   └── openapi.yaml
├── config/                 # 配置文件
│   ├── config.yaml
│   └── config.prod.yaml
├── docs/                   # 文档
│   └── api.md
├── scripts/                # 脚本
│   ├── build.sh
│   └── deploy.sh
├── test/                   # 额外测试文件
│   └── integration/
├── .gitignore
├── Makefile
├── go.mod
└── go.sum
```

---

## 3. 分层架构

### 三层架构

```
Handler (路由层)
   ↓
Service (业务层)
   ↓
Repository (数据层)
```

### 数据流向

```
HTTP 请求
   ↓
Handler: 解析请求 → 调用 Service
   ↓
Service: 业务逻辑 → 调用 Repository
   ↓
Repository: 数据库操作
   ↓
返回数据
   ↓
Handler: 返回响应
```

### 职责划分

| 层 | 职责 | 不应该做 |
|---|------|----------|
| **Handler** | 解析请求、参数验证、调用 Service、返回响应 | 业务逻辑、数据库操作 |
| **Service** | 业务逻辑、事务管理、调用多个 Repository | 直接操作数据库、HTTP 响应 |
| **Repository** | 数据库 CRUD、查询封装 | 业务逻辑、复杂计算 |

---

## 4. 目录说明

### `/cmd` - 主程序

每个子目录对应一个可执行程序：

```
cmd/
├── server/      # Web 服务
│   └── main.go
├── worker/      # 后台任务
│   └── main.go
└── migrate/     # 数据库迁移
    └── main.go
```

**main.go 职责**：
- 初始化配置
- 连接数据库
- 注册路由
- 启动服务器

```go
// cmd/server/main.go
package main

import (
    "gin-serve/internal/handler"
    "gin-serve/internal/config"
    "github.com/gin-gonic/gin"
)

func main() {
    // 加载配置
    cfg := config.Load()
    
    // 初始化路由
    r := gin.Default()
    handler.RegisterRoutes(r)
    
    // 启动服务
    r.Run(cfg.Port)
}
```

---

### `/internal` - 私有代码

**internal** 目录的特殊性：
- Go 编译器保证 internal 包不能被外部导入
- 只能被同一模块内的代码导入

示例：
```
module github.com/user/gin-serve

github.com/user/gin-serve/internal/model ✅ 可被本模块导入
github.com/other/project 导入 gin-serve/internal/model ❌ 编译错误
```

---

### `/internal/handler` - 路由处理器

**职责**：
- 解析 HTTP 请求
- 参数绑定与验证
- 调用 Service 层
- 返回 HTTP 响应

```go
// internal/handler/user.go
package handler

import (
    "gin-serve/internal/service"
    "gin-serve/internal/model"
    "github.com/gin-gonic/gin"
)

type UserHandler struct {
    userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

func (h *UserHandler) Create(c *gin.Context) {
    var req model.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    user, err := h.userService.CreateUser(&req)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(201, gin.H{"data": user})
}
```

---

### `/internal/service` - 业务逻辑

**职责**：
- 实现核心业务逻辑
- 事务管理
- 调用 Repository 层
- 数据转换

```go
// internal/service/user.go
package service

import (
    "gin-serve/internal/repository"
    "gin-serve/internal/model"
    "errors"
)

type UserService struct {
    userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
    return &UserService{userRepo: userRepo}
}

func (s *UserService) CreateUser(req *model.CreateUserRequest) (*model.User, error) {
    // 业务逻辑：检查用户是否存在
    exists, _ := s.userRepo.ExistsByEmail(req.Email)
    if exists {
        return nil, errors.New("email already exists")
    }
    
    // 创建用户
    user := &model.User{
        Name:  req.Name,
        Email: req.Email,
    }
    
    if err := s.userRepo.Create(user); err != nil {
        return nil, err
    }
    
    return user, nil
}
```

---

### `/internal/repository` - 数据访问

**职责**：
- 数据库 CRUD 操作
- 查询封装
- 数据持久化

```go
// internal/repository/user.go
package repository

import (
    "gin-serve/internal/model"
    "gorm.io/gorm"
)

type UserRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
    return r.db.Create(user).Error
}

func (r *UserRepository) FindByID(id uint) (*model.User, error) {
    var user model.User
    err := r.db.First(&user, id).Error
    return &user, err
}

func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
    var count int64
    err := r.db.Model(&model.User{}).Where("email = ?", email).Count(&count).Error
    return count > 0, err
}
```

---

### `/internal/model` - 数据模型

**职责**：
- 定义数据结构
- 数据库模型（GORM）
- 请求/响应结构体

```go
// internal/model/user.go
package model

import "time"

// 数据库模型
type User struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Name      string    `json:"name" gorm:"size:100;not null"`
    Email     string    `json:"email" gorm:"size:100;uniqueIndex;not null"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// 请求模型
type CreateUserRequest struct {
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
}

type UpdateUserRequest struct {
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
}

// 响应模型
type UserResponse struct {
    ID    uint   `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

---

### `/pkg` - 公共库

可被外部项目导入的代码：

```go
// pkg/util/hash.go
package util

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

---

## 5. 实战示例

### 完整目录结构

```
gin-serve/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   │   ├── router.go
│   │   └── user.go
│   ├── service/
│   │   └── user.go
│   ├── repository/
│   │   └── user.go
│   ├── model/
│   │   └── user.go
│   ├── middleware/
│   │   └── auth.go
│   └── config/
│       └── config.go
├── pkg/
│   └── util/
│       └── hash.go
├── config/
│   └── config.yaml
├── go.mod
└── go.sum
```

### 路由注册

```go
// internal/handler/router.go
package handler

import (
    "gin-serve/internal/middleware"
    "gin-serve/internal/service"
    "gin-serve/internal/repository"
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {
    // 初始化依赖
    userRepo := repository.NewUserRepository(db)
    userService := service.NewUserService(userRepo)
    userHandler := NewUserHandler(userService)
    
    // 公开路由
    public := r.Group("/api/v1")
    {
        public.POST("/register", userHandler.Create)
    }
    
    // 受保护路由
    protected := r.Group("/api/v1")
    protected.Use(middleware.AuthRequired())
    {
        protected.GET("/users/:id", userHandler.GetByID)
        protected.PUT("/users/:id", userHandler.Update)
        protected.DELETE("/users/:id", userHandler.Delete)
    }
}
```

### 主程序

```go
// cmd/server/main.go
package main

import (
    "gin-serve/internal/handler"
    "gin-serve/internal/config"
    "gin-serve/internal/model"
    "github.com/gin-gonic/gin"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func main() {
    // 加载配置
    cfg := config.Load()
    
    // 连接数据库
    db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
    if err != nil {
        panic(err)
    }
    
    // 自动迁移
    db.AutoMigrate(&model.User{})
    
    // 初始化路由
    r := gin.Default()
    handler.RegisterRoutes(r, db)
    
    // 启动服务
    r.Run(cfg.Port)
}
```

---

## 6. 依赖注入

### 问题：依赖链过长

```go
// 手动传递依赖
db := initDB()
userRepo := repository.NewUserRepository(db)
productRepo := repository.NewProductRepository(db)
userService := service.NewUserService(userRepo, productRepo)
productService := service.NewProductService(productRepo)
userHandler := handler.NewUserHandler(userService)
productHandler := handler.NewProductHandler(productService, userService)
```

### 解决方案：依赖注入容器

#### 使用 Wire（Google）

```bash
go get github.com/google/wire/cmd/wire
```

```go
// wire.go
//go:build wireinject
// +build wireinject

package main

import (
    "gin-serve/internal/handler"
    "gin-serve/internal/service"
    "gin-serve/internal/repository"
    "github.com/google/wire"
    "gorm.io/gorm"
)

func InitializeApp(db *gorm.DB) (*handler.UserHandler, error) {
    wire.Build(
        repository.NewUserRepository,
        service.NewUserService,
        handler.NewUserHandler,
    )
    return nil, nil
}
```

生成代码：
```bash
wire gen ./...
```

---

## 7. 最佳实践

### ✅ 推荐

1. **使用 internal 保护私有代码**
2. **Handler 只做请求处理，不包含业务逻辑**
3. **Service 层可复用，不依赖 HTTP**
4. **Repository 只做数据访问，不包含业务逻辑**
5. **使用依赖注入，避免全局变量**
6. **配置文件与代码分离**

### ❌ 避免

1. **在 Handler 中直接操作数据库**
2. **在 Repository 中写业务逻辑**
3. **过度设计：小项目不需要复杂分层**
4. **循环依赖：A 依赖 B，B 依赖 A**
5. **全局变量耦合**

---

## 参考资源

- [golang-standards/project-layout](https://github.com/golang-standards/project-layout)
- [Google Wire](https://github.com/google/wire)
- [Clean Architecture (Go)](https://github.com/bxcodec/go-clean-arch)
