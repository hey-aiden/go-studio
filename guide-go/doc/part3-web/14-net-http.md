# 原生 net/http：不依赖框架写 HTTP 服务

> 📖 Go 标准库自带的 `net/http` 就可以写出生产级 HTTP 服务。理解原生 Handler 的工作方式，才能理解 Gin 为什么那样设计。

### 14.1 最小的 HTTP 服务

```go
package main

import (
    "fmt"
    "net/http"
)

func main() {
    // 注册路由
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, %s!", r.URL.Path[1:])
    })

    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        w.Write([]byte("OK"))
    })

    // 启动服务
    fmt.Println("Listening on :8080")
    http.ListenAndServe(":8080", nil)
}
```

```python
# PY:  Flask
# app = Flask(__name__)
# @app.route("/")
# def hello(): return "Hello!"
#
# JS:  Express
# const app = express()
# app.get("/", (req, res) => res.send("Hello!"))
# app.listen(8080)
#
# Go:  只用标准库就够了
```

---

### 14.2 Handler — Go HTTP 的核心抽象

```go
// Handler 是 Go 最重要的 HTTP 接口
type Handler interface {
    ServeHTTP(http.ResponseWriter, *http.Request)
}
```

任何实现了 `ServeHTTP(w, r)` 的类型都是一个 HTTP handler。这让你可以：

```go
// 把 handler 做成有状态的结构体
type UserHandler struct {
    db    *sql.DB
    cache *redis.Client
}

func (h *UserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    // h.db 和 h.cache 都可以使用
    users, _ := h.getUsers()
    json.NewEncoder(w).Encode(users)
}
```

> 这种「handler 是 struct + 依赖注入」的模式是 Go Web 服务的标准写法。Gin 也是基于这个模型。

---

### 14.3 路由分发 — `http.ServeMux`

Go 1.22+ 的路由支持方法匹配和路径参数：

```go
mux := http.NewServeMux()

// 方法 + 路径
mux.HandleFunc("GET /users", handleGetUsers)
mux.HandleFunc("POST /users", handleCreateUser)
mux.HandleFunc("GET /users/{id}", handleGetUser)    // {id} 路径参数
mux.HandleFunc("DELETE /users/{id}", handleDeleteUser)

http.ListenAndServe(":8080", mux)
```

路径参数取值：

```go
func handleGetUser(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")           // Go 1.22+
    // ...
}
```

#### Go 1.21 及之前的路由

```go
mux := http.NewServeMux()
mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case "GET":
        // 列表
    case "POST":
        // 创建
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
})

mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
    // 用 r.URL.Path 手动解析 ID
    id := strings.TrimPrefix(r.URL.Path, "/users/")
    // ...
})
```

---

### 14.4 请求处理

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // 请求行
    method := r.Method                  // GET / POST / PUT / DELETE
    path := r.URL.Path                  // /users?page=1 → /users
    query := r.URL.Query()              // map[string][]string
    page := query.Get("page")           // "1"

    // 请求头
    auth := r.Header.Get("Authorization")
    ct := r.Header.Get("Content-Type")

    // 请求体
    body, _ := io.ReadAll(r.Body)
    defer r.Body.Close()

    // JSON 解析
    var user User
    if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
}
```

---

### 14.5 响应

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // 设置响应头（必须在 WriteHeader 之前）
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("X-Custom", "value")

    // 状态码
    w.WriteHeader(http.StatusCreated) // 201

    // 响应体
    w.Write([]byte(`{"status":"ok"}`))

    // 或者：JSON 响应
    json.NewEncoder(w).Encode(map[string]any{
        "status": "ok",
    })
}
```

> ⚠️ `w.WriteHeader()` 只能调用一次，且必须在 `w.Write()` 之前。`w.Write()` 如果没有先调用 `WriteHeader`，会默认 200。

---

### 14.6 完整示例：User API

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
    "sync"
)

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Age  int    `json:"age"`
}

type UserStore struct {
    mu    sync.RWMutex
    users map[int]User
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

type Server struct {
    store *UserStore
}

func (s *Server) routes() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /users", s.handleListUsers)
    mux.HandleFunc("POST /users", s.handleCreateUser)
    mux.HandleFunc("GET /users/{id}", s.handleGetUser)
    mux.HandleFunc("DELETE /users/{id}", s.handleDeleteUser)
    return mux
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
    users := s.store.List()
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
    var input struct {
        Name string `json:"name"`
        Age  int    `json:"age"`
    }
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "invalid JSON", http.StatusBadRequest)
        return
    }
    u := s.store.Create(input.Name, input.Age)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(u)
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.Atoi(r.PathValue("id"))
    u, ok := s.store.Get(id)
    if !ok {
        http.Error(w, "user not found", http.StatusNotFound)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(u)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.Atoi(r.PathValue("id"))
    if !s.store.Delete(id) {
        http.Error(w, "user not found", http.StatusNotFound)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

func main() {
    s := &Server{
        store: &UserStore{
            users:  make(map[int]User),
            nextID: 1,
        },
    }
    fmt.Println("Listening on :8080")
    http.ListenAndServe(":8080", s.routes())
}
```

```bash
# 运行
go run main.go

# 测试
curl localhost:8080/users                          # GET 列表
curl -X POST localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","age":30}'                   # POST 创建
curl localhost:8080/users/1                        # GET 单个
curl -X DELETE localhost:8080/users/1              # DELETE
```

---

### 14.7 原生 vs 框架的选择

| 场景 | 选择 |
|------|------|
| 微服务（几个接口） | `net/http` 就够 |
| API 网关、代理 | `net/http` + `httputil.ReverseProxy` |
| RESTful API（大量路由） | Gin / Chi |
| 需要参数校验、中间件链 | Gin（自带） |
| 想理解底层机制 | 先用 `net/http` 写，再上框架 |

> ✅ 先用 `net/http` 写出本章的 User API，再翻到第 15 章看 Gin 怎么做同样的事——对比会让你瞬间理解框架的价值。

---

本节要点：

- `http.Handler` 接口是 Go Web 的基石
- Go 1.22+ 路由原生支持方法匹配和路径参数 `{id}`
- Handler 做成 struct 以注入数据库、缓存等依赖
- `w.WriteHeader()` 必须在 `w.Write()` 之前，且只能调用一次

---

[← 返回 Part III 目录](README.md) | [下一章：Gin 框架入门 →](15-gin-intro.md)
