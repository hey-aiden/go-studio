# Gin 框架入门：路由、中间件、参数绑定

> 📖 用第 14 章的原生 User API 对照本文——你会立刻感受到 Gin 的便利。Gin 是目前 Go 生态最流行的 Web 框架，高性能 + API 友好。

### 15.1 最小的 Gin 服务

```bash
go get github.com/gin-gonic/gin
```

```go
package main

import "github.com/gin-gonic/gin"

func main() {
    r := gin.Default()          // 带 Logger 和 Recovery 中间件

    r.GET("/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "pong",
        })
    })

    r.Run(":8080")              // 默认监听 :8080
}
```

```python
# PY (Flask):  app = Flask(__name__)
#              @app.route("/ping")
#              def ping(): return {"message": "pong"}
#
# JS (Express): app.get("/ping", (req, res) => res.json({message: "pong"}))
#
# Go (Gin):     r.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"message": "pong"}) })
```

---

### 15.2 路由

```go
r := gin.Default()

// HTTP 方法
r.GET("/users", getUsers)
r.POST("/users", createUser)
r.PUT("/users/:id", updateUser)
r.DELETE("/users/:id", deleteUser)
r.PATCH("/users/:id", partialUpdate)

// 匹配所有方法
r.Any("/webhook", handleWebhook)

// 路由组
v1 := r.Group("/api/v1")
{
    v1.GET("/users", getUsersV1)
    v1.POST("/users", createUserV1)
}

v2 := r.Group("/api/v2")
{
    v2.GET("/users", getUsersV2)
}

// 路由组嵌套
api := r.Group("/api")
{
    v1 := api.Group("/v1")
    {
        v1.GET("/users", getUsers)
    }
}
```

#### 路径参数

```go
// :name — 匹配单个路径段
r.GET("/users/:id", func(c *gin.Context) {
    id := c.Param("id")       // "42"
})

// *action — 匹配剩余的路径（包括 /）
r.GET("/files/*filepath", func(c *gin.Context) {
    path := c.Param("filepath") // "/images/avatar.png"
})
```

---

### 15.3 参数绑定与校验

Gin 的自动绑定是它最便利的功能之一：

```go
// Query 参数  ?name=Alice&age=30
type ListQuery struct {
    Name   string `form:"name"`
    Age    int    `form:"age"`
    Page   int    `form:"page" binding:"min=1"`
    Size   int    `form:"size" binding:"min=1,max=100"`
}

r.GET("/users", func(c *gin.Context) {
    var q ListQuery
    if err := c.ShouldBindQuery(&q); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    // 使用 q.Name, q.Age, q.Page, q.Size
})

// JSON Body  {"name": "Alice", "age": 30}
type CreateUser struct {
    Name  string `json:"name" binding:"required,min=2,max=50"`
    Age   int    `json:"age" binding:"required,gte=0,lte=150"`
    Email string `json:"email" binding:"required,email"`
}

r.POST("/users", func(c *gin.Context) {
    var input CreateUser
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    // 使用 input.Name, input.Age, input.Email
})

// URI 参数  /users/42
r.GET("/users/:id", func(c *gin.Context) {
    var uri struct {
        ID int `uri:"id" binding:"required"`
    }
    if err := c.ShouldBindUri(&uri); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    // 使用 uri.ID
})
```

#### 常用校验标签

| 标签 | 说明 |
|------|------|
| `required` | 必填 |
| `min=N`, `max=N` | 数字最小/最大值 |
| `len=N` | 长度等于 N |
| `oneof=a b c` | 必须是其中一个值 |
| `email` | 邮箱格式 |
| `url` | URL 格式 |
| `gte=N`, `lte=N` | ≥ / ≤ |
| `gt=N`, `lt=N` | > / < |

---

### 15.4 响应

```go
// JSON 响应
c.JSON(200, gin.H{
    "user": user,
    "meta": gin.H{"total": 100},
})

// 直接序列化 struct
c.JSON(200, user)

// 状态码快捷方法
c.String(200, "OK")
c.JSON(http.StatusCreated, user)
c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})

// 文件
c.File("./static/index.html")

// 重定向
c.Redirect(http.StatusMovedPermanently, "/new-url")
```

---

### 15.5 中间件

```go
// ① 全局中间件
r.Use(gin.Logger())
r.Use(gin.Recovery())    // 捕获 panic 返回 500

// ② 路由组中间件
auth := r.Group("/api")
auth.Use(AuthMiddleware())
{
    auth.GET("/profile", getProfile)
}

// ③ 单个路由中间件
r.GET("/admin", AuthMiddleware(), AdminMiddleware(), adminHandler)
```

#### 自定义中间件

```go
// 计时中间件
func TimerMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()

        c.Next()                        // 执行后续 handler

        elapsed := time.Since(start)
        fmt.Printf("%s %s took %v\n", c.Request.Method, c.Request.URL.Path, elapsed)
    }
}

// 认证中间件
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "missing token"})
            return        // ⚠️ Abort 之后必须 return
        }
        // 验证 token...
        c.Set("userID", 42)             // 在 context 中存储值，传给后续 handler
        c.Next()                         // 继续
    }
}
```

> ⚠️ `c.Abort()` 之后必须 `return`，否则还会继续执行后面的代码（只是不调后续 handler）。

---

### 15.6 用 Gin 重写第 14 章的 User API

```go
package main

import (
    "net/http"
    "strconv"
    "sync"

    "github.com/gin-gonic/gin"
)

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Age  int    `json:"age"`
}

type UserStore struct {
    mu     sync.RWMutex
    users  map[int]User
    nextID int
}

func (s *UserStore) List() []User {
    s.mu.RLock()
    defer s.mu.RUnlock()
    result := make([]User, 0, len(s.users))
    for _, u := range s.users {
        result = append(result, u)
    }
    return result
}

func (s *UserStore) Get(id int) (User, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    u, ok := s.users[id]
    return u, ok
}

func (s *UserStore) Create(name string, age int) User {
    s.mu.Lock()
    defer s.mu.Unlock()
    u := User{ID: s.nextID, Name: name, Age: age}
    s.users[u.ID] = u
    s.nextID++
    return u
}

func (s *UserStore) Delete(id int) bool {
    s.mu.Lock()
    defer s.mu.Unlock()
    _, ok := s.users[id]
    if ok {
        delete(s.users, id)
    }
    return ok
}

func main() {
    store := &UserStore{users: make(map[int]User), nextID: 1}
    r := gin.Default()

    r.GET("/users", func(c *gin.Context) {
        c.JSON(200, store.List())
    })

    r.POST("/users", func(c *gin.Context) {
        var input struct {
            Name string `json:"name" binding:"required"`
            Age  int    `json:"age" binding:"required,gte=0"`
        }
        if err := c.ShouldBindJSON(&input); err != nil {
            c.JSON(400, gin.H{"error": err.Error()})
            return
        }
        u := store.Create(input.Name, input.Age)
        c.JSON(http.StatusCreated, u)
    })

    r.GET("/users/:id", func(c *gin.Context) {
        id, _ := strconv.Atoi(c.Param("id"))
        u, ok := store.Get(id)
        if !ok {
            c.JSON(404, gin.H{"error": "user not found"})
            return
        }
        c.JSON(200, u)
    })

    r.DELETE("/users/:id", func(c *gin.Context) {
        id, _ := strconv.Atoi(c.Param("id"))
        if !store.Delete(id) {
            c.JSON(404, gin.H{"error": "user not found"})
            return
        }
        c.Status(http.StatusNoContent)
    })

    r.Run(":8080")
}
```

> 对比第 14 章的原生版本：路由更清晰、参数绑定更简洁、JSON 响应少了很多样板代码。

---

### 15.7 Gin vs net/http 对照

| | net/http | Gin |
|------|----------|-----|
| 路由注册 | `mux.HandleFunc("GET /path", fn)` | `r.GET("/path", fn)` |
| 路径参数 | `r.PathValue("id")` | `c.Param("id")` |
| JSON 解析 | `json.NewDecoder(r.Body).Decode(&v)` | `c.ShouldBindJSON(&v)` |
| JSON 响应 | `json.NewEncoder(w).Encode(v)` | `c.JSON(200, v)` |
| 参数校验 | 手写 if/else | `binding:"required,min=1"` |
| 中间件 | 手写包装函数 | `r.Use(mw)` |
| 路由分组 | 手写路径前缀 | `r.Group("/api/v1")` |

---

本节要点：

- `c.ShouldBindJSON` / `c.ShouldBindQuery` / `c.ShouldBindUri` — 参数绑定
- `binding` 标签 — 声明式校验，不用手写 if/else
- 中间件用 `c.Next()` 继续、`c.Abort()` 终止
- `gin.H` 是 `map[string]any` 的快捷方式
- 路由组让 API 版本管理变简单

---

[← 上一章：原生 net/http](14-net-http.md) | [下一章：Gin CRUD 实战 →](16-gin-crud.md)
