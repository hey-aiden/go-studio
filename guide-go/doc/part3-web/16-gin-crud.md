# Gin 实战：User CRUD 完整实现

> 📖 本章把 User 的 CRUD 做完整：分页、模糊查询、统一响应格式、错误处理中间件。这是你面试和实际项目中会反复用到的模式。

### 16.1 项目结构

```
gin-crud/
├── go.mod
├── main.go                 # 入口
├── handler/
│   └── user.go             # HTTP handler 层
├── service/
│   └── user.go             # 业务逻辑层
├── model/
│   └── user.go             # 数据模型
└── middleware/
    └── error.go            # 全局错误处理中间件
```

---

### 16.2 Model — 数据模型

```go
// model/user.go
package model

import "time"

type User struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Age       int       `json:"age"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// 与数据库表无关的请求/响应结构体
type CreateUserRequest struct {
    Name  string `json:"name" binding:"required,min=2,max=50"`
    Email string `json:"email" binding:"required,email"`
    Age   int    `json:"age" binding:"required,gte=0,lte=150"`
}

type UpdateUserRequest struct {
    Name  *string `json:"name" binding:"omitempty,min=2,max=50"`  // 指针区分"不传"和"传空字符串"
    Email *string `json:"email" binding:"omitempty,email"`
    Age   *int    `json:"age" binding:"omitempty,gte=0,lte=150"`
}

type ListUsersQuery struct {
    Page   int    `form:"page" binding:"min=1"`
    Size   int    `form:"size" binding:"min=1,max=100"`
    Name   string `form:"name"`
    SortBy string `form:"sort_by"`     // "name" / "created_at"
}
```

---

### 16.3 Service — 业务逻辑

```go
// service/user.go
package service

import (
    "errors"
    "sort"
    "strings"
    "sync"
    "time"

    "github.com/yourname/gin-crud/model"
)

var (
    ErrNotFound     = errors.New("user not found")
    ErrEmailExists  = errors.New("email already exists")
)

type UserService struct {
    mu     sync.RWMutex
    users  map[int]*model.User
    nextID int
}

func NewUserService() *UserService {
    return &UserService{
        users:  make(map[int]*model.User),
        nextID: 1,
    }
}

func (s *UserService) Create(req model.CreateUserRequest) (*model.User, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    // 检查邮箱唯一性
    for _, u := range s.users {
        if u.Email == req.Email {
            return nil, ErrEmailExists
        }
    }

    now := time.Now()
    u := &model.User{
        ID:        s.nextID,
        Name:      req.Name,
        Email:     req.Email,
        Age:       req.Age,
        CreatedAt: now,
        UpdatedAt: now,
    }
    s.users[u.ID] = u
    s.nextID++
    return u, nil
}

func (s *UserService) Get(id int) (*model.User, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    u, ok := s.users[id]
    if !ok {
        return nil, ErrNotFound
    }
    return u, nil
}

func (s *UserService) List(query model.ListUsersQuery) ([]*model.User, int) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    // 过滤
    var filtered []*model.User
    query.Name = strings.ToLower(query.Name)
    for _, u := range s.users {
        if query.Name != "" && !strings.Contains(strings.ToLower(u.Name), query.Name) {
            continue
        }
        filtered = append(filtered, u)
    }

    // 排序
    sort.Slice(filtered, func(i, j int) bool {
        switch query.SortBy {
        case "name":
            return filtered[i].Name < filtered[j].Name
        case "created_at":
            return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
        default:
            return filtered[i].ID < filtered[j].ID
        }
    })

    total := len(filtered)

    // 分页
    page, size := query.Page, query.Size
    if page == 0 {
        page = 1
    }
    if size == 0 {
        size = 10
    }
    start := (page - 1) * size
    if start > total {
        return []*model.User{}, total
    }
    end := start + size
    if end > total {
        end = total
    }

    return filtered[start:end], total
}

func (s *UserService) Update(id int, req model.UpdateUserRequest) (*model.User, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    u, ok := s.users[id]
    if !ok {
        return nil, ErrNotFound
    }

    if req.Name != nil {
        u.Name = *req.Name
    }
    if req.Email != nil {
        // 检查邮箱唯一性
        for _, other := range s.users {
            if other.ID != id && other.Email == *req.Email {
                return nil, ErrEmailExists
            }
        }
        u.Email = *req.Email
    }
    if req.Age != nil {
        u.Age = *req.Age
    }
    u.UpdatedAt = time.Now()

    return u, nil
}

func (s *UserService) Delete(id int) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, ok := s.users[id]; !ok {
        return ErrNotFound
    }
    delete(s.users, id)
    return nil
}
```

---

### 16.4 Handler — HTTP 层

```go
// handler/user.go
package handler

import (
    "errors"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "github.com/yourname/gin-crud/model"
    "github.com/yourname/gin-crud/service"
)

type UserHandler struct {
    svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
    return &UserHandler{svc: svc}
}

func (h *UserHandler) Register(r *gin.RouterGroup) {
    users := r.Group("/users")
    {
        users.GET("", h.List)
        users.POST("", h.Create)
        users.GET("/:id", h.Get)
        users.PUT("/:id", h.Update)
        users.DELETE("/:id", h.Delete)
    }
}

func (h *UserHandler) Create(c *gin.Context) {
    var req model.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    u, err := h.svc.Create(req)
    if err != nil {
        if errors.Is(err, service.ErrEmailExists) {
            c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
        return
    }

    c.JSON(http.StatusCreated, u)
}

func (h *UserHandler) Get(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }

    u, err := h.svc.Get(id)
    if err != nil {
        if errors.Is(err, service.ErrNotFound) {
            c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
        return
    }

    c.JSON(http.StatusOK, u)
}

func (h *UserHandler) List(c *gin.Context) {
    var query model.ListUsersQuery
    if err := c.ShouldBindQuery(&query); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    users, total := h.svc.List(query)

    c.JSON(http.StatusOK, gin.H{
        "data": users,
        "meta": gin.H{
            "total": total,
            "page":  query.Page,
            "size":  query.Size,
        },
    })
}

func (h *UserHandler) Update(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }

    var req model.UpdateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    u, err := h.svc.Update(id, req)
    if err != nil {
        if errors.Is(err, service.ErrNotFound) {
            c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
            return
        }
        if errors.Is(err, service.ErrEmailExists) {
            c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
        return
    }

    c.JSON(http.StatusOK, u)
}

func (h *UserHandler) Delete(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }

    if err := h.svc.Delete(id); err != nil {
        if errors.Is(err, service.ErrNotFound) {
            c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
        return
    }

    c.Status(http.StatusNoContent)
}
```

---

### 16.5 统一错误处理中间件

```go
// middleware/error.go
package middleware

import (
    "log"
    "net/http"

    "github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next() // 执行后续 handler

        // 检查是否有错误
        if len(c.Errors) > 0 {
            err := c.Errors.Last()
            log.Printf("request error: %v", err)

            c.JSON(http.StatusInternalServerError, gin.H{
                "error": "internal server error",
            })
        }
    }
}
```

---

### 16.6 main.go — 组装

```go
// main.go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/yourname/gin-crud/handler"
    "github.com/yourname/gin-crud/service"
)

func main() {
    r := gin.Default()

    // 初始化依赖
    userSvc := service.NewUserService()
    userHandler := handler.NewUserHandler(userSvc)

    // 注册路由
    api := r.Group("/api/v1")
    userHandler.Register(api)

    r.Run(":8080")
}
```

---

### 16.7 API 测试

```bash
# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","age":30}'

# 获取用户
curl http://localhost:8080/api/v1/users/1

# 列表（带分页和过滤）
curl "http://localhost:8080/api/v1/users?page=1&size=10&name=alice"

# 部分更新（只更新 age）
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"age":31}'

# 删除
curl -X DELETE http://localhost:8080/api/v1/users/1
```

---

### 16.8 分层架构总结

```
请求
  │
  ▼
Handler (HTTP 层)
  │ 解析参数、校验、序列化响应
  │
  ▼
Service (业务逻辑层)
  │ 业务规则、数据处理
  │
  ▼
Repository / Store (数据层)
  │ 数据存取（本章用内存 map，第 17 章换成 GORM）
  │
  ▼
Model (数据结构)
```

每一层只跟下一层打交道：
- **Handler** 不知道数据怎么存的（map？数据库？文件？）——只调用 Service
- **Service** 不知道 HTTP 的存在——它可以被 CLI、gRPC、测试复用
- **Store** 不知道业务逻辑——只管存取

> ✅ 这种分层在 Go 项目里是标准做法，面试中也是高频考点。简单项目可以合 layer，但理解每个 layer 的职责是关键。

---

本节要点：

- Model、Service、Handler 三层分离
- 用指针字段 `*string` 区分「不传」和「传零值」
- Service 返回自定义 error（`ErrNotFound`），Handler 负责转成 HTTP 状态码
- 列表接口统一返回 `{data, meta}` 格式
- `PUT` 做部分更新用指针字段 + `omitempty`

---

[← 上一章：Gin 框架入门](15-gin-intro.md) | [下一章：GORM + 数据库 →](17-gorm-database.md)
