# 错误处理：error、panic、recover

> 📖 Go 没有 try/catch——这是最让 Python/JS/Java 开发者不适应的地方。但 Go 的错误处理哲学非常清晰：**错误是值，显式处理**。

### 11.1 错误处理的基本模式

```go
// 几乎所有可能失败的函数都返回 (result, error)
func getUser(id int) (*User, error) {
    if id <= 0 {
        return nil, errors.New("invalid user id")
    }
    // ...
    return &User{ID: id}, nil
}

// 调用方：永远检查 error
u, err := getUser(-1)
if err != nil {
    // 处理错误
    log.Printf("getUser failed: %v", err)
    return err       // 向上传递
}
// 使用 u（此时 err 是 nil，u 是安全的）
fmt.Println(u.Name)
```

```python
# PY:  try: u = get_user(-1)  except ValueError as e: ...
# JS:  try { u = getUser(-1) } catch(e) { ... }
# Go:  u, err := getUser(-1); if err != nil { ... }
```

> ⚠️ **永远不要忽略 error**——`_ = err` 在生产代码里是炸弹。如果一个函数返回了 error，检查它是你的责任。

---

### 11.2 `error` 是一个 Interface

```go
// error 是 Go 中最简单也最重要的 interface
type error interface {
    Error() string
}
```

任何实现了 `Error() string` 方法的类型都是 error。这意味你可以自定义错误类型：

```go
// 自定义错误类型
type ValidationError struct {
    Field string
    Value any
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed: field=%s value=%v", e.Field, e.Value)
}

// 使用
func validate(u User) error {
    if u.Age < 0 {
        return &ValidationError{Field: "Age", Value: u.Age}
    }
    return nil
}
```

---

### 11.3 错误包装与检查（Go 1.13+）

```go
import "fmt"
import "errors"

// 创建错误
err := errors.New("something went wrong")
err := fmt.Errorf("user %d: %w", id, err)  // %w 包装原错误

// 判断错误类型
if errors.Is(err, sql.ErrNoRows) {         // 沿着错误链查找
    // 没找到记录
}

// 提取错误值
var valErr *ValidationError
if errors.As(err, &valErr) {               // 沿着错误链提取类型
    fmt.Println("bad field:", valErr.Field)
}
```

#### `errors.Is` vs `errors.As`

| | `errors.Is` | `errors.As` |
|------|-------------|-------------|
| 比较方式 | 值比较（`==`） | 类型匹配 |
| 用途 | 判断是不是某个具体错误 | 提取某个类型的错误 |
| 示例 | `errors.Is(err, io.EOF)` | `errors.As(err, &valErr)` |

---

### 11.4 错误处理的最佳实践

#### ✅ 每个错误只处理一次

```go
// ❌ 不好 — 既记录日志又返回错误，上层还会再记一遍
if err != nil {
    log.Printf("error: %v", err)
    return err
}

// ✅ 好 — 要么处理它（记日志），要么传递它（return err）
if err != nil {
    return fmt.Errorf("getUser(%d): %w", id, err)  // 添加上下文后传递
}
```

#### ✅ 用 `%w` 包装错误，保留原始错误链

```go
// ❌ 不好 — 用 %v 包装，丢失了原始错误类型
return fmt.Errorf("failed: %v", err)

// ✅ 好 — 用 %w 包装，errors.Is/As 能沿着链查找
return fmt.Errorf("getUser: %w", err)
```

#### ✅ Sentinel Error — 包级别预定义的错误值

```go
var (
    ErrNotFound   = errors.New("not found")
    ErrPermission = errors.New("permission denied")
    ErrInvalid    = errors.New("invalid argument")
)

// 调用方可以用 errors.Is 检查
if errors.Is(err, ErrNotFound) {
    // 返回 404
}
```

#### ✅ 自定义错误类型 — 需要携带更多上下文时

```go
type AppError struct {
    Code    int
    Message string
    Err     error
}

func (e *AppError) Error() string {
    return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
}

func (e *AppError) Unwrap() error {   // 实现 Unwrap 支持 errors.Is/As
    return e.Err
}
```

---

### 11.5 `panic` 和 `recover`

`panic` 是 Go 的"崩溃"机制——一旦触发，函数立即停止，沿调用栈向上冒泡，直到被 `recover` 捕获或者程序退出。

```go
// panic — 用于不可恢复的错误
func mustCompile(s string) *regexp.Regexp {
    r, err := regexp.Compile(s)
    if err != nil {
        panic("invalid regex: " + s)   // 这种情况不应该发生
    }
    return r
}

// recover — 只在 defer 中有效
func safeCall() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("recovered from:", r)
        }
    }()
    panic("boom")
}
// safeCall() 不会导致程序崩溃
```

#### 什么时候该用 panic？

| 场景 | 用 | 说明 |
|------|----|------|
| 正常业务错误 | `error` | ✅ 用户不存在、权限不足、网络超时 |
| 程序员的 bug | `panic` | ✅ 数组越界、nil 指针解引用（Go 自带 panic） |
| 不可恢复的状态 | `panic` | ✅ 配置文件缺失、数据库连不上（启动时） |
| 库函数 | `error` | ✅ 让调用方决定如何处理 |

> ✅ **库代码不要 panic**——把决定权交给调用方。`panic` 主要用在 init / main 或极端不可恢复的场景。

---

### 11.6 Go 错误处理 vs Python/JS

| | Go | Python | JavaScript |
|------|----|--------|-------------|
| 错误机制 | 返回值 `(T, error)` | `try/except` 异常 | `try/catch` 异常 |
| 错误类型 | `error` interface | `Exception` 类层次 | `Error` 类层次 |
| 忽略错误 | `_` 可以忽略，但不推荐 | 不 catch 就崩溃 | 不 catch 就崩溃 |
| 资源清理 | `defer` | `with` / `finally` | `finally` |
| 栈追踪 | `panic` 时有，error 没有 | `traceback` 自带 | `stack` 属性 |
| 错误包装 | `fmt.Errorf("%w")` + `errors.Is/As` | `raise ... from` | `cause` 属性 |

> Go 的选择：**错误是正常的控制流，不应该用抛异常的方式处理。** `error` 是值，和 `int`、`string` 一样在函数间传递。这让错误路径变得显式——没有隐藏的控制流跳转。

---

本节要点：

- `if err != nil { return err }` — Go 的错误处理标准模式
- `error` 是一个 interface，只有一个 `Error() string` 方法
- `fmt.Errorf("%w")` 包装错误；`errors.Is` / `errors.As` 检查错误
- `panic` 用于不可恢复的错误；`recover` 只能在 defer 中捕获
- 库代码不要 panic；把错误返回给调用方处理

---

[← 上一章：Interface](10-interfaces.md) | [下一章：并发编程 →](12-concurrency.md)
