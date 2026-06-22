# Gin 框架基础教程

## 目录
- [1. Gin 简介](#1-gin-简介)
- [2. 快速开始](#2-快速开始)
- [3. 路由与参数](#3-路由与参数)
- [4. 请求处理](#4-请求处理)
- [5. 响应处理](#5-响应处理)
- [6. 中间件](#6-中间件)
- [7. 路由组](#7-路由组)
- [8. 实战案例](#8-实战案例)

---

## 1. Gin 简介

### 什么是 Gin？

Gin 是用 Go 编写的 HTTP Web 框架，特点：
- **高性能**：基于 httprouter，比标准库快 40 倍
- **轻量**：核心代码简洁，易于扩展
- **中间件支持**：灵活的中间件机制
- **零内存分配路由**：极致的性能优化
- **内置验证**：集成 validator v10

### 安装

```bash
go get -u github.com/gin-gonic/gin
```

当前项目版本：
```
github.com/gin-gonic/gin v1.12.0
```

---

## 2. 快速开始

### 最小示例

```go
package main

import "github.com/gin-gonic/gin"

func main() {
    // 创建默认引擎（包含 Logger 和 Recovery 中间件）
    router := gin.Default()
    
    // 定义路由
    router.GET("/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "pong",
        })
    })
    
    // 启动服务（默认 :8080）
    router.Run()
}
```

运行：
```bash
go run main.go
# 访问 http://localhost:8080/ping
```

### gin.H 是什么？

`gin.H` 是 `map[string]interface{}` 的别名，用于快速构建 JSON：

```go
// 等价写法
gin.H{"key": "value"}
map[string]interface{}{"key": "value"}
```

---

## 3. 路由与参数

### HTTP 方法

```go
router.GET("/get", getHandler)
router.POST("/post", postHandler)
router.PUT("/put", putHandler)
router.DELETE("/delete", deleteHandler)
router.PATCH("/patch", patchHandler)
router.HEAD("/head", headHandler)
router.OPTIONS("/options", optionsHandler)
```

### 路径参数（Path Parameters）

```go
// /user/:id
router.GET("/user/:id", func(c *gin.Context) {
    id := c.Param("id")
    c.JSON(200, gin.H{"user_id": id})
})

// /user/:id/book/:bookId
router.GET("/user/:id/book/:bookId", func(c *gin.Context) {
    userId := c.Param("id")
    bookId := c.Param("bookId")
    c.JSON(200, gin.H{
        "user_id": userId,
        "book_id": bookId,
    })
})
```

访问：
```
GET /user/123           → id = "123"
GET /user/123/book/456  → userId = "123", bookId = "456"
```

### 查询参数（Query Parameters）

```go
// /search?keyword=gin&page=1
router.GET("/search", func(c *gin.Context) {
    keyword := c.Query("keyword")               // 不存在返回 ""
    page := c.DefaultQuery("page", "1")         // 不存在返回默认值
    sort, ok := c.GetQuery("sort")              // 检查是否存在
    
    c.JSON(200, gin.H{
        "keyword": keyword,
        "page":    page,
        "sort":    sort,
        "exists":  ok,
    })
})
```

### 通配符路由

```go
// 匹配 /assets/ 后的所有路径
router.GET("/assets/*filepath", func(c *gin.Context) {
    path := c.Param("filepath")
    c.String(200, "File path: %s", path)
})
```

访问：
```
GET /assets/css/style.css  → filepath = "/css/style.css"
GET /assets/js/app.js      → filepath = "/js/app.js"
```

---

## 4. 请求处理

### 绑定 JSON 请求体

```go
type LoginRequest struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required,min=6"`
}

router.POST("/login", func(c *gin.Context) {
    var req LoginRequest
    
    // 绑定并验证
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(200, gin.H{
        "username": req.Username,
        "message":  "Login successful",
    })
})
```

### 绑定查询参数

```go
type PageQuery struct {
    Page     int    `form:"page" binding:"required,min=1"`
    PageSize int    `form:"page_size" binding:"required,max=100"`
    Keyword  string `form:"keyword"`
}

router.GET("/users", func(c *gin.Context) {
    var query PageQuery
    
    if err := c.ShouldBindQuery(&query); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(200, gin.H{
        "page":      query.Page,
        "page_size": query.PageSize,
        "keyword":   query.Keyword,
    })
})
```

### 绑定表单数据

```go
type UserForm struct {
    Name  string `form:"name" binding:"required"`
    Email string `form:"email" binding:"required,email"`
    Age   int    `form:"age" binding:"gte=0,lte=120"`
}

router.POST("/register", func(c *gin.Context) {
    var form UserForm
    
    // 支持 application/x-www-form-urlencoded 和 multipart/form-data
    if err := c.ShouldBind(&form); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(200, gin.H{"user": form})
})
```

### 常用验证标签

| 标签 | 说明 | 示例 |
|------|------|------|
| `required` | 必填 | `binding:"required"` |
| `min` | 最小值/长度 | `binding:"min=6"` |
| `max` | 最大值/长度 | `binding:"max=100"` |
| `email` | 邮箱格式 | `binding:"email"` |
| `url` | URL 格式 | `binding:"url"` |
| `oneof` | 枚举值 | `binding:"oneof=male female"` |
| `gte` | 大于等于 | `binding:"gte=0"` |
| `lte` | 小于等于 | `binding:"lte=120"` |

---

## 5. 响应处理

### JSON 响应

```go
// 方式 1：gin.H
c.JSON(200, gin.H{"message": "success"})

// 方式 2：结构体
type Response struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}
c.JSON(200, Response{Code: 0, Message: "success"})

// 方式 3：map
c.JSON(200, map[string]interface{}{
    "code": 0,
    "data": []string{"a", "b", "c"},
})
```

### 其他响应格式

```go
// 纯文本
c.String(200, "Hello, %s!", "World")

// XML
c.XML(200, gin.H{"message": "success"})

// YAML
c.YAML(200, gin.H{"message": "success"})

// ProtoBuf
c.ProtoBuf(200, &protoData)

// HTML
c.HTML(200, "index.html", gin.H{"title": "Home"})

// 文件下载
c.File("./files/report.pdf")

// 附件下载（指定文件名）
c.FileAttachment("./files/report.pdf", "report.pdf")
```

### 重定向

```go
// HTTP 重定向
c.Redirect(302, "https://google.com")

// 路由重定向
c.Request.URL.Path = "/new-path"
router.HandleContext(c)
```

### 设置响应头

```go
c.Header("Content-Type", "application/json")
c.Header("X-Custom-Header", "value")
```

---

## 6. 中间件

### 什么是中间件？

中间件是在请求到达处理函数之前或之后执行的函数，用于：
- 日志记录
- 身份认证
- 跨域处理
- 错误恢复
- 性能监控

### 使用内置中间件

```go
// 默认中间件（Logger + Recovery）
router := gin.Default()

// 空引擎（无中间件）
router := gin.New()

// 手动添加中间件
router.Use(gin.Logger())
router.Use(gin.Recovery())
```

### 自定义中间件

```go
// 日志中间件
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        t := time.Now()
        
        // 请求前
        fmt.Printf("[%s] %s %s\n", 
            c.Request.Method, 
            c.Request.URL.Path,
            time.Now().Format("2006-01-02 15:04:05"))
        
        // 执行请求
        c.Next()
        
        // 请求后
        latency := time.Since(t)
        fmt.Printf("Latency: %v\n", latency)
    }
}

// 使用
router.Use(Logger())
```

### 认证中间件

```go
func AuthRequired() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        
        if token == "" {
            c.JSON(401, gin.H{"error": "Unauthorized"})
            c.Abort()  // 阻止后续处理
            return
        }
        
        // 验证 token（示例）
        if token != "valid-token" {
            c.JSON(403, gin.H{"error": "Forbidden"})
            c.Abort()
            return
        }
        
        // 传递用户信息
        c.Set("user_id", 123)
        c.Next()
    }
}

// 使用
router.GET("/protected", AuthRequired(), func(c *gin.Context) {
    userId := c.GetInt("user_id")
    c.JSON(200, gin.H{"user_id": userId})
})
```

### CORS 中间件

```go
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}

router.Use(CORS())
```

---

## 7. 路由组

### 基本用法

```go
// API v1
v1 := router.Group("/api/v1")
{
    v1.GET("/users", listUsers)
    v1.POST("/users", createUser)
    v1.GET("/users/:id", getUser)
    v1.PUT("/users/:id", updateUser)
    v1.DELETE("/users/:id", deleteUser)
}

// API v2
v2 := router.Group("/api/v2")
{
    v2.GET("/users", listUsersV2)
    v2.POST("/users", createUserV2)
}
```

### 路由组中间件

```go
// 公开路由
public := router.Group("/api")
{
    public.POST("/login", login)
    public.POST("/register", register)
}

// 需要认证的路由
authorized := router.Group("/api")
authorized.Use(AuthRequired())
{
    authorized.GET("/profile", getProfile)
    authorized.POST("/logout", logout)
}

// 管理员路由
admin := router.Group("/admin")
admin.Use(AuthRequired(), AdminOnly())
{
    admin.GET("/users", listAllUsers)
    admin.DELETE("/users/:id", deleteUser)
}
```

---

## 8. 实战案例

### 完整的 User CRUD API

```go
package main

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
)

// 模型
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
}

// 内存存储（演示用）
var users = []User{
    {ID: 1, Name: "Alice", Email: "alice@example.com"},
    {ID: 2, Name: "Bob", Email: "bob@example.com"},
}
var nextID = 3

func main() {
    router := gin.Default()
    
    api := router.Group("/api/v1")
    {
        api.GET("/users", listUsers)
        api.POST("/users", createUser)
        api.GET("/users/:id", getUser)
        api.PUT("/users/:id", updateUser)
        api.DELETE("/users/:id", deleteUser)
    }
    
    router.Run(":8080")
}

// 列出所有用户
func listUsers(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "code": 0,
        "data": users,
    })
}

// 创建用户
func createUser(c *gin.Context) {
    var user User
    if err := c.ShouldBindJSON(&user); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "code":  400,
            "error": err.Error(),
        })
        return
    }
    
    user.ID = nextID
    nextID++
    users = append(users, user)
    
    c.JSON(http.StatusCreated, gin.H{
        "code": 0,
        "data": user,
    })
}

// 获取单个用户
func getUser(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    for _, user := range users {
        if user.ID == id {
            c.JSON(http.StatusOK, gin.H{
                "code": 0,
                "data": user,
            })
            return
        }
    }
    
    c.JSON(http.StatusNotFound, gin.H{
        "code":  404,
        "error": "User not found",
    })
}

// 更新用户
func updateUser(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    var input User
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "code":  400,
            "error": err.Error(),
        })
        return
    }
    
    for i, user := range users {
        if user.ID == id {
            users[i].Name = input.Name
            users[i].Email = input.Email
            
            c.JSON(http.StatusOK, gin.H{
                "code": 0,
                "data": users[i],
            })
            return
        }
    }
    
    c.JSON(http.StatusNotFound, gin.H{
        "code":  404,
        "error": "User not found",
    })
}

// 删除用户
func deleteUser(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    for i, user := range users {
        if user.ID == id {
            users = append(users[:i], users[i+1:]...)
            c.JSON(http.StatusOK, gin.H{
                "code":    0,
                "message": "User deleted",
            })
            return
        }
    }
    
    c.JSON(http.StatusNotFound, gin.H{
        "code":  404,
        "error": "User not found",
    })
}
```

### 测试 API

```bash
# 列出用户
curl http://localhost:8080/api/v1/users

# 创建用户
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Charlie","email":"charlie@example.com"}'

# 获取用户
curl http://localhost:8080/api/v1/users/1

# 更新用户
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice Updated","email":"alice@example.com"}'

# 删除用户
curl -X DELETE http://localhost:8080/api/v1/users/1
```

---

## 9. 最佳实践

### 统一响应格式

```go
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
    c.JSON(200, Response{
        Code: 0,
        Data: data,
    })
}

func Error(c *gin.Context, code int, message string) {
    c.JSON(code, Response{
        Code:    code,
        Message: message,
    })
}

// 使用
router.GET("/users", func(c *gin.Context) {
    users := []User{{ID: 1, Name: "Alice"}}
    Success(c, users)
})
```

### 错误处理中间件

```go
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        
        if len(c.Errors) > 0 {
            err := c.Errors.Last()
            c.JSON(500, gin.H{
                "code":  500,
                "error": err.Error(),
            })
        }
    }
}

router.Use(ErrorHandler())
```

### 分层架构

```
gin-serve/
├── main.go
├── handler/     # 路由处理器
├── service/     # 业务逻辑
├── repository/  # 数据访问
├── model/       # 数据模型
└── middleware/  # 中间件
```

---

## 参考资源

- [Gin 官方文档](https://gin-gonic.com/docs/)
- [Gin GitHub](https://github.com/gin-gonic/gin)
- [validator v10 文档](https://github.com/go-playground/validator)
