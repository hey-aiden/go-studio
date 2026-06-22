# Go 测试完整指南

## 目录
- [1. 测试基础](#1-测试基础)
- [2. 表驱动测试](#2-表驱动测试)
- [3. HTTP 测试](#3-http-测试)
- [4. 数据库测试](#4-数据库测试)
- [5. Mock 与桩](#5-mock-与桩)
- [6. 基准测试](#6-基准测试)
- [7. 测试覆盖率](#7-测试覆盖率)

---

## 1. 测试基础

### 测试文件命名

```
user.go       → user_test.go
handler.go    → handler_test.go
```

### 基本测试结构

```go
// user.go
package user

func Add(a, b int) int {
    return a + b
}

// user_test.go
package user

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    expected := 5
    
    if result != expected {
        t.Errorf("Add(2, 3) = %d; want %d", result, expected)
    }
}
```

### 运行测试

```bash
go test                    # 当前目录
go test ./...              # 所有子目录
go test -v                 # 详细输出
go test -run TestAdd       # 只运行匹配的测试
go test -short             # 跳过长时间测试
```

### 测试函数要求

- 函数名以 `Test` 开头
- 参数必须是 `*testing.T`
- 在 `_test.go` 文件中

---

## 2. 表驱动测试

### 基本模式

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"正数相加", 2, 3, 5},
        {"负数相加", -2, -3, -5},
        {"零值", 0, 0, 0},
        {"正负数", 5, -3, 2},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", 
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### 复杂场景

```go
func TestDivide(t *testing.T) {
    tests := []struct {
        name      string
        a, b      float64
        expected  float64
        shouldErr bool
    }{
        {"正常除法", 10, 2, 5, false},
        {"除以零", 10, 0, 0, true},
        {"负数除法", -10, 2, -5, false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := Divide(tt.a, tt.b)
            
            if tt.shouldErr {
                if err == nil {
                    t.Error("expected error, got nil")
                }
                return
            }
            
            if err != nil {
                t.Errorf("unexpected error: %v", err)
                return
            }
            
            if result != tt.expected {
                t.Errorf("Divide(%f, %f) = %f; want %f", 
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

---

## 3. HTTP 测试

### 使用 httptest

```go
package handler

import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/gin-gonic/gin"
)

func TestPingHandler(t *testing.T) {
    // 设置 Gin 为测试模式
    gin.SetMode(gin.TestMode)
    
    // 创建路由
    router := gin.Default()
    router.GET("/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "pong"})
    })
    
    // 创建请求
    req := httptest.NewRequest("GET", "/ping", nil)
    w := httptest.NewRecorder()
    
    // 执行请求
    router.ServeHTTP(w, req)
    
    // 验证响应
    if w.Code != 200 {
        t.Errorf("Expected status 200, got %d", w.Code)
    }
    
    expected := `{"message":"pong"}`
    if w.Body.String() != expected {
        t.Errorf("Expected %s, got %s", expected, w.Body.String())
    }
}
```

### 测试 POST 请求

```go
func TestCreateUser(t *testing.T) {
    gin.SetMode(gin.TestMode)
    
    router := gin.Default()
    router.POST("/users", CreateUserHandler)
    
    // 准备 JSON 数据
    body := `{"name":"Alice","email":"alice@example.com"}`
    req := httptest.NewRequest("POST", "/users", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    if w.Code != 201 {
        t.Errorf("Expected status 201, got %d", w.Code)
    }
}
```

### 完整的 Handler 测试

```go
func TestUserHandler(t *testing.T) {
    tests := []struct {
        name           string
        method         string
        path           string
        body           string
        expectedStatus int
        expectedBody   string
    }{
        {
            name:           "获取用户成功",
            method:         "GET",
            path:           "/users/1",
            expectedStatus: 200,
            expectedBody:   `{"id":1,"name":"Alice"}`,
        },
        {
            name:           "用户不存在",
            method:         "GET",
            path:           "/users/999",
            expectedStatus: 404,
            expectedBody:   `{"error":"User not found"}`,
        },
        {
            name:           "创建用户成功",
            method:         "POST",
            path:           "/users",
            body:           `{"name":"Bob","email":"bob@example.com"}`,
            expectedStatus: 201,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            router := setupRouter()
            
            var req *http.Request
            if tt.body != "" {
                req = httptest.NewRequest(tt.method, tt.path, 
                    strings.NewReader(tt.body))
                req.Header.Set("Content-Type", "application/json")
            } else {
                req = httptest.NewRequest(tt.method, tt.path, nil)
            }
            
            w := httptest.NewRecorder()
            router.ServeHTTP(w, req)
            
            if w.Code != tt.expectedStatus {
                t.Errorf("Expected status %d, got %d", 
                    tt.expectedStatus, w.Code)
            }
            
            if tt.expectedBody != "" && w.Body.String() != tt.expectedBody {
                t.Errorf("Expected body %s, got %s", 
                    tt.expectedBody, w.Body.String())
            }
        })
    }
}
```

---

## 4. 数据库测试

### 使用内存数据库

```go
func setupTestDB(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    if err != nil {
        t.Fatalf("Failed to connect to test database: %v", err)
    }
    
    // 自动迁移
    db.AutoMigrate(&User{})
    
    return db
}

func TestUserRepository(t *testing.T) {
    db := setupTestDB(t)
    repo := NewUserRepository(db)
    
    // 测试创建
    user := &User{Name: "Alice", Email: "alice@example.com"}
    err := repo.Create(user)
    if err != nil {
        t.Fatalf("Failed to create user: %v", err)
    }
    
    // 测试查询
    found, err := repo.FindByID(user.ID)
    if err != nil {
        t.Fatalf("Failed to find user: %v", err)
    }
    
    if found.Name != "Alice" {
        t.Errorf("Expected name Alice, got %s", found.Name)
    }
}
```

### 测试事务

```go
func TestTransactionRollback(t *testing.T) {
    db := setupTestDB(t)
    
    err := db.Transaction(func(tx *gorm.DB) error {
        user := &User{Name: "Bob"}
        if err := tx.Create(user).Error; err != nil {
            return err
        }
        
        // 模拟错误，触发回滚
        return errors.New("rollback")
    })
    
    if err == nil {
        t.Error("Expected transaction to fail")
    }
    
    // 验证回滚
    var count int64
    db.Model(&User{}).Count(&count)
    if count != 0 {
        t.Errorf("Expected 0 users after rollback, got %d", count)
    }
}
```

---

## 5. Mock 与桩

### 使用 interface 实现 Mock

```go
// service.go
type UserRepository interface {
    FindByID(id int) (*User, error)
    Create(user *User) error
}

type UserService struct {
    repo UserRepository
}

func (s *UserService) GetUser(id int) (*User, error) {
    return s.repo.FindByID(id)
}

// service_test.go
type MockUserRepository struct {
    users map[int]*User
}

func (m *MockUserRepository) FindByID(id int) (*User, error) {
    user, ok := m.users[id]
    if !ok {
        return nil, errors.New("user not found")
    }
    return user, nil
}

func (m *MockUserRepository) Create(user *User) error {
    m.users[user.ID] = user
    return nil
}

func TestUserService_GetUser(t *testing.T) {
    mockRepo := &MockUserRepository{
        users: map[int]*User{
            1: {ID: 1, Name: "Alice"},
        },
    }
    
    service := &UserService{repo: mockRepo}
    
    user, err := service.GetUser(1)
    if err != nil {
        t.Fatalf("Unexpected error: %v", err)
    }
    
    if user.Name != "Alice" {
        t.Errorf("Expected Alice, got %s", user.Name)
    }
}
```

### 使用 testify/mock

```bash
go get github.com/stretchr/testify
```

```go
import (
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/assert"
)

type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) FindByID(id int) (*User, error) {
    args := m.Called(id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*User), args.Error(1)
}

func TestUserService_WithTestify(t *testing.T) {
    mockRepo := new(MockUserRepository)
    
    // 设置期望
    expectedUser := &User{ID: 1, Name: "Alice"}
    mockRepo.On("FindByID", 1).Return(expectedUser, nil)
    
    service := &UserService{repo: mockRepo}
    user, err := service.GetUser(1)
    
    assert.NoError(t, err)
    assert.Equal(t, "Alice", user.Name)
    
    // 验证 mock 被调用
    mockRepo.AssertExpectations(t)
}
```

---

## 6. 基准测试

### 基本用法

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}
```

### 运行基准测试

```bash
go test -bench=.                # 运行所有基准测试
go test -bench=Add              # 运行匹配的测试
go test -bench=. -benchmem      # 显示内存分配
go test -bench=. -cpuprofile=cpu.prof  # 生成 CPU profile
```

### 复杂基准测试

```go
func BenchmarkJSONMarshal(b *testing.B) {
    user := User{
        ID:    1,
        Name:  "Alice",
        Email: "alice@example.com",
    }
    
    b.ResetTimer()  // 重置计时器，排除准备时间
    
    for i := 0; i < b.N; i++ {
        json.Marshal(user)
    }
}

func BenchmarkMapVsSlice(b *testing.B) {
    sizes := []int{10, 100, 1000, 10000}
    
    for _, size := range sizes {
        b.Run(fmt.Sprintf("Map-%d", size), func(b *testing.B) {
            m := make(map[int]int, size)
            for i := 0; i < size; i++ {
                m[i] = i
            }
            
            b.ResetTimer()
            for i := 0; i < b.N; i++ {
                _ = m[size/2]
            }
        })
        
        b.Run(fmt.Sprintf("Slice-%d", size), func(b *testing.B) {
            s := make([]int, size)
            for i := 0; i < size; i++ {
                s[i] = i
            }
            
            b.ResetTimer()
            for i := 0; i < b.N; i++ {
                _ = s[size/2]
            }
        })
    }
}
```

---

## 7. 测试覆盖率

### 生成覆盖率报告

```bash
# 生成覆盖率文件
go test -coverprofile=coverage.out ./...

# 查看覆盖率
go tool cover -func=coverage.out

# 生成 HTML 报告
go tool cover -html=coverage.out -o coverage.html
```

### 目标覆盖率

```bash
# 设置最低覆盖率
go test -cover ./... | grep "coverage:"
```

---

## 最佳实践

### ✅ 推荐

1. **测试文件与源文件同目录**
2. **使用表驱动测试**：易于扩展和维护
3. **测试边界条件**：空值、零值、最大值、负数
4. **测试错误路径**：不只测试成功情况
5. **每个测试独立**：不依赖其他测试的状态
6. **使用 t.Helper()**：标记辅助函数，错误时显示正确行号
7. **清理资源**：使用 `t.Cleanup()` 或 `defer`

### ❌ 避免

1. **测试内部实现细节**：只测试公开接口
2. **测试依赖外部服务**：用 mock 或内存数据库
3. **测试太慢**：长时间测试用 `-short` 标记跳过
4. **忽略并发问题**：使用 `-race` 检测竞态

---

## 参考资源

- [Go Testing Package](https://pkg.go.dev/testing)
- [Testify](https://github.com/stretchr/testify)
- [Go Blog: Table Driven Tests](https://go.dev/wiki/TableDrivenTests)
