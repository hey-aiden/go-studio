# Go 错误处理完整指南

## 目录
- [1. Go 错误处理基础](#1-go-错误处理基础)
- [2. 错误创建](#2-错误创建)
- [3. 错误检查](#3-错误检查)
- [4. 错误包装](#4-错误包装)
- [5. 自定义错误](#5-自定义错误)
- [6. Web 应用错误处理](#6-web-应用错误处理)
- [7. 最佳实践](#7-最佳实践)

---

## 1. Go 错误处理基础

### 为什么不用异常？

Go 没有 try-catch 异常机制，而是使用**显式错误返回值**：

```go
// ❌ 其他语言
try {
    result = doSomething()
} catch (Exception e) {
    handleError(e)
}

// ✅ Go
result, err := doSomething()
if err != nil {
    handleError(err)
}
```

**优势**：
- 错误处理显式，强制开发者考虑错误情况
- 代码可读性高，不会隐藏控制流
- 性能好，无异常栈展开开销

---

## 2. 错误创建

### 使用 errors.New

```go
import "errors"

func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

### 使用 fmt.Errorf

```go
import "fmt"

func getUser(id int) (*User, error) {
    if id < 0 {
        return nil, fmt.Errorf("invalid user id: %d", id)
    }
    // ...
}
```

### 预定义错误（哨兵错误）

```go
var (
    ErrNotFound      = errors.New("user not found")
    ErrUnauthorized  = errors.New("unauthorized")
    ErrInvalidInput  = errors.New("invalid input")
)

func getUser(id int) (*User, error) {
    // ...
    if user == nil {
        return nil, ErrNotFound
    }
    return user, nil
}

// 调用方可以比较
user, err := getUser(123)
if err == ErrNotFound {
    // 处理未找到的情况
}
```

---

## 3. 错误检查

### 标准检查

```go
result, err := doSomething()
if err != nil {
    // 处理错误
    return err
}
// 使用 result
```

### 多返回值链式检查

```go
func processUser(id int) error {
    user, err := getUser(id)
    if err != nil {
        return err
    }
    
    profile, err := getProfile(user.ID)
    if err != nil {
        return err
    }
    
    err = updateProfile(profile)
    if err != nil {
        return err
    }
    
    return nil
}
```

### 忽略错误（谨慎使用）

```go
// 明确不关心错误时用 _
_, _ = fmt.Println("Hello")

// 但这样很危险，可能隐藏问题
file.Close()  // ❌ 没检查错误
```

---

## 4. 错误包装

### Go 1.13+ 错误包装

```go
import "fmt"

func getUser(id int) (*User, error) {
    user, err := db.Query(id)
    if err != nil {
        // 包装错误，添加上下文信息
        return nil, fmt.Errorf("failed to get user %d: %w", id, err)
    }
    return user, nil
}
```

**%w 的作用**：
- 保留原始错误
- 允许使用 errors.Is 和 errors.As 检查

### errors.Is - 判断错误类型

```go
import "errors"

func processUser(id int) error {
    user, err := getUser(id)
    if err != nil {
        // 检查是否是特定错误
        if errors.Is(err, ErrNotFound) {
            return fmt.Errorf("user does not exist")
        }
        return err
    }
    // ...
}
```

### errors.As - 提取错误类型

```go
type ValidationError struct {
    Field string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func processRequest(req *Request) error {
    err := validate(req)
    if err != nil {
        var validationErr *ValidationError
        if errors.As(err, &validationErr) {
            // 获取到具体的 ValidationError
            fmt.Printf("Validation failed: %s\n", validationErr.Field)
        }
        return err
    }
    // ...
}
```

---

## 5. 自定义错误

### 实现 error 接口

```go
type error interface {
    Error() string
}
```

### 自定义错误类型

```go
type NotFoundError struct {
    Resource string
    ID       int
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s with id %d not found", e.Resource, e.ID)
}

// 使用
func getUser(id int) (*User, error) {
    // ...
    if user == nil {
        return nil, &NotFoundError{
            Resource: "User",
            ID:       id,
        }
    }
    return user, nil
}

// 检查
user, err := getUser(123)
if err != nil {
    var notFoundErr *NotFoundError
    if errors.As(err, &notFoundErr) {
        fmt.Printf("Resource: %s, ID: %d\n", notFoundErr.Resource, notFoundErr.ID)
    }
}
```

### 带 HTTP 状态码的错误

```go
type HTTPError struct {
    Code    int
    Message string
}

func (e *HTTPError) Error() string {
    return e.Message
}

var (
    ErrBadRequest   = &HTTPError{Code: 400, Message: "Bad Request"}
    ErrUnauthorized = &HTTPError{Code: 401, Message: "Unauthorized"}
    ErrNotFound     = &HTTPError{Code: 404, Message: "Not Found"}
    ErrInternal     = &HTTPError{Code: 500, Message: "Internal Server Error"}
)
```

---

## 6. Web 应用错误处理

### Gin 错误处理中间件

```go
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        
        // 检查是否有错误
        if len(c.Errors) > 0 {
            err := c.Errors.Last().Err
            
            // 根据错误类型返回不同响应
            var httpErr *HTTPError
            if errors.As(err, &httpErr) {
                c.JSON(httpErr.Code, gin.H{
                    "error": httpErr.Message,
                })
                return
            }
            
            // 默认 500
            c.JSON(500, gin.H{
                "error": "Internal Server Error",
            })
        }
    }
}

// 使用
router := gin.Default()
router.Use(ErrorHandler())
```

### 统一错误响应

```go
type ErrorResponse struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

func RespondError(c *gin.Context, err error) {
    var httpErr *HTTPError
    if errors.As(err, &httpErr) {
        c.JSON(httpErr.Code, ErrorResponse{
            Code:    httpErr.Code,
            Message: httpErr.Message,
        })
        return
    }
    
    // 未知错误
    c.JSON(500, ErrorResponse{
        Code:    500,
        Message: "Internal Server Error",
    })
}

// Handler 中使用
func (h *UserHandler) GetByID(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    user, err := h.userService.GetByID(id)
    if err != nil {
        RespondError(c, err)
        return
    }
    
    c.JSON(200, gin.H{"data": user})
}
```

### 分层错误处理

```go
// Repository 层
func (r *UserRepository) FindByID(id int) (*User, error) {
    var user User
    err := r.db.First(&user, id).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, &NotFoundError{Resource: "User", ID: id}
        }
        return nil, fmt.Errorf("database error: %w", err)
    }
    return &user, nil
}

// Service 层
func (s *UserService) GetByID(id int) (*User, error) {
    if id <= 0 {
        return nil, &HTTPError{Code: 400, Message: "Invalid user ID"}
    }
    
    user, err := s.userRepo.FindByID(id)
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

// Handler 层
func (h *UserHandler) GetByID(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    
    user, err := h.userService.GetByID(id)
    if err != nil {
        RespondError(c, err)
        return
    }
    
    c.JSON(200, gin.H{"data": user})
}
```

---

## 7. 最佳实践

### ✅ 推荐做法

#### 1. 总是检查错误

```go
// ✅ 好
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()

// ❌ 坏
file, _ := os.Open("file.txt")
```

#### 2. 添加上下文信息

```go
// ✅ 好
if err != nil {
    return fmt.Errorf("failed to read config file: %w", err)
}

// ❌ 坏：直接返回原始错误，丢失上下文
if err != nil {
    return err
}
```

#### 3. 使用 %w 包装错误

```go
// ✅ 好：保留错误链
return fmt.Errorf("database query failed: %w", err)

// ❌ 坏：破坏错误链
return fmt.Errorf("database query failed: %v", err)
```

#### 4. 预定义常见错误

```go
// ✅ 好：可以比较
var ErrNotFound = errors.New("not found")

if err == ErrNotFound {
    // 特殊处理
}

// ❌ 坏：每次创建新错误，无法比较
return errors.New("not found")
```

#### 5. 及早返回

```go
// ✅ 好：减少嵌套
func process() error {
    if err := step1(); err != nil {
        return err
    }
    if err := step2(); err != nil {
        return err
    }
    return nil
}

// ❌ 坏：嵌套过深
func process() error {
    if err := step1(); err == nil {
        if err := step2(); err == nil {
            return nil
        } else {
            return err
        }
    } else {
        return err
    }
}
```

---

### ❌ 避免的做法

#### 1. 忽略错误

```go
// ❌ 非常危险
db.Close()
file.Write(data)
json.Unmarshal(data, &obj)
```

#### 2. panic 用于业务逻辑

```go
// ❌ 不要用 panic 处理预期错误
if user == nil {
    panic("user not found")  // 错误！
}

// ✅ 返回错误
if user == nil {
    return nil, ErrNotFound
}
```

**何时使用 panic？**
- 程序初始化失败（无法继续运行）
- 不可恢复的错误（如内存耗尽）
- 永远不应该发生的情况（编程错误）

#### 3. 错误字符串格式不当

```go
// ❌ 错误字符串不应该大写或以标点结尾
errors.New("File not found.")
errors.New("Database Error!")

// ✅ 小写开头，无标点
errors.New("file not found")
errors.New("database error")
```

#### 4. 过度包装错误

```go
// ❌ 过度包装，信息重复
func getUser(id int) error {
    user, err := db.Query(id)
    if err != nil {
        return fmt.Errorf("failed to get user: failed to query database: %w", err)
    }
    // ...
}

// ✅ 适度包装
func getUser(id int) error {
    user, err := db.Query(id)
    if err != nil {
        return fmt.Errorf("failed to get user %d: %w", id, err)
    }
    // ...
}
```

---

## 8. 第三方库

### pkg/errors（已过时）

```go
// 不推荐：Go 1.13+ 已原生支持错误包装
import "github.com/pkg/errors"
```

### go-multierror

用于聚合多个错误：

```go
import "github.com/hashicorp/go-multierror"

func processAll(items []Item) error {
    var result error
    
    for _, item := range items {
        if err := process(item); err != nil {
            result = multierror.Append(result, err)
        }
    }
    
    return result
}
```

---

## 9. 实战示例

### 完整的 Service 层错误处理

```go
package service

import (
    "errors"
    "fmt"
    "gin-serve/internal/model"
    "gin-serve/internal/repository"
)

var (
    ErrUserNotFound    = errors.New("user not found")
    ErrEmailExists     = errors.New("email already exists")
    ErrInvalidPassword = errors.New("invalid password")
)

type UserService struct {
    userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
    return &UserService{userRepo: userRepo}
}

func (s *UserService) GetByID(id int) (*model.User, error) {
    if id <= 0 {
        return nil, fmt.Errorf("invalid user id: %d", id)
    }
    
    user, err := s.userRepo.FindByID(id)
    if err != nil {
        if errors.Is(err, repository.ErrNotFound) {
            return nil, ErrUserNotFound
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    
    return user, nil
}

func (s *UserService) Create(req *model.CreateUserRequest) (*model.User, error) {
    // 检查邮箱是否已存在
    exists, err := s.userRepo.ExistsByEmail(req.Email)
    if err != nil {
        return nil, fmt.Errorf("failed to check email: %w", err)
    }
    if exists {
        return nil, ErrEmailExists
    }
    
    // 创建用户
    user := &model.User{
        Name:  req.Name,
        Email: req.Email,
    }
    
    if err := s.userRepo.Create(user); err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }
    
    return user, nil
}
```

### Handler 错误处理

```go
package handler

import (
    "errors"
    "gin-serve/internal/service"
    "github.com/gin-gonic/gin"
    "net/http"
)

func (h *UserHandler) GetByID(c *gin.Context) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid user ID",
        })
        return
    }
    
    user, err := h.userService.GetByID(id)
    if err != nil {
        switch {
        case errors.Is(err, service.ErrUserNotFound):
            c.JSON(http.StatusNotFound, gin.H{
                "error": "User not found",
            })
        default:
            c.JSON(http.StatusInternalServerError, gin.H{
                "error": "Internal server error",
            })
        }
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"data": user})
}
```

---

## 参考资源

- [Go Blog: Error handling and Go](https://go.dev/blog/error-handling-and-go)
- [Go Blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Effective Go: Errors](https://go.dev/doc/effective_go#errors)
