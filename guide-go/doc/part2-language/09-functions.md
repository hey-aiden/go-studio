# 函数、方法与 defer

> 📖 本章讲 Go 的函数和方法——Go 没有类，函数是第一公民。多返回值、方法接收者、defer 是 Go 函数体系的三大特色。

### 9.1 函数基础

```go
// 基本定义
func add(a int, b int) int {
    return a + b
}

// 参数类型相同，可以简写
func add(a, b int) int {
    return a + b
}

// Python: def add(a, b): return a + b
// JS:     const add = (a, b) => a + b
```

---

### 9.2 多返回值 — Go 的错误处理基础

```go
// 最经典的 Go 函数签名：结果 + 错误
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// 调用
result, err := divide(10, 0)
if err != nil {
    fmt.Println("error:", err)
    return
}
fmt.Println("result:", result)

// 不需要的返回值用 _ 忽略
result, _ := divide(10, 2)       // 忽略 error（⚠️ 不推荐，但确实需要时就用）
```

> Go 没有异常机制，多返回值是错误处理的基础。几乎所有可能失败的函数都返回 `(T, error)`。

#### 命名返回值

```go
// 命名返回值 — 函数体内它们是已声明的零值变量
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return        // naked return — 返回 x, y 的当前值
}

// 等价于
func split(sum int) (int, int) {
    x := sum * 4 / 9
    y := sum - x
    return x, y
}
```

> ✅ 命名返回值在短函数中很方便，用在 `defer` 中修改返回值也是经典模式。但裸 return 在长函数中可读性差——返回什么不直观。建议短函数稳妥用，长函数显式 return。

---

### 9.3 可变参数

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

sum(1, 2, 3)           // 6
sum(4, 5)              // 9

// 展开 slice 传入
nums := []int{1, 2, 3}
sum(nums...)            // 6
```

```python
# PY:  def sum(*nums):     —  *args
# JS:  function sum(...nums) — ...args
# Go:  func sum(nums ...int) — ...放在类型前面
```

---

### 9.4 函数是值（闭包）

```go
// 函数可以赋值给变量
add := func(a, b int) int {
    return a + b
}
add(1, 2)  // 3

// 闭包 — 内层函数引用外层变量
func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

c := makeCounter()
c()   // 1
c()   // 2
c()   // 3
```

> Go 的闭包和 Python/JS 一样，捕获的是变量的引用。

---

### 9.5 方法 — 为类型定义行为

Go 没有类，但可以为任何（本包内定义的）类型添加方法：

```go
type User struct {
    Name string
    Age  int
}

// 值接收者 — 操作的是副本
func (u User) Greet() string {
    return "Hello, " + u.Name
}

// 指针接收者 — 可以修改原值
func (u *User) Birthday() {
    u.Age++
}

// 使用
u := User{Name: "Alice", Age: 30}
u.Greet()        // "Hello, Alice"
u.Birthday()     // 自动取地址，不需要 (&u).Birthday()
fmt.Println(u.Age) // 31
```

#### 值接收者 vs 指针接收者

| | 值接收者 `func (u User)` | 指针接收者 `func (u *User)` |
|------|--------------------------|-----------------------------|
| 能否修改原值 | ❌ 修改的是副本 | ✅ 可以修改 |
| 复制开销 | 每次调用复制整个 struct | 只复制 8 字节指针 |
| 调用方式 | `u.Method()` | `u.Method()`（Go 自动取地址） |
| 何时使用 | 小 struct、不需要修改 | 需要修改 OR 大 struct |

> ✅ **简单原则：能确定不改就用值接收者，其他都用指针接收者。** 同一个类型的方法接收者应该统一——不要混用值接收者和指针接收者。

---

### 9.6 `defer` — 延迟执行

`defer` 注册的调用在函数返回前**必定执行**，用于资源清理：

```go
func readFile(path string) ([]byte, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()       // 函数返回前自动执行，不管怎么 return

    return io.ReadAll(f)
}
```

```python
# PY:  with open(path) as f:   — with 语句自动关闭
# JS:  try { ... } finally { f.close() }
# Go:  defer f.Close()  — 打开后马上写 defer，不会忘记
```

#### defer 的执行规则

**规则 1：defer 的参数在 defer 语句执行时就求值**

```go
func demo() {
    i := 0
    defer fmt.Println(i)   // 此时 i=0，输出 0（不是 1）
    i++
}
// 输出：0
```

**规则 2：多个 defer 按「后进先出」（LIFO）顺序执行**

```go
func demo() {
    defer fmt.Println("1")
    defer fmt.Println("2")
    defer fmt.Println("3")
}
// 输出：
// 3
// 2
// 1
```

**规则 3：defer 可以修改命名返回值**

```go
func demo() (result int) {
    defer func() { result++ }()
    return 10   // 实际返回 11
}
// defer 在 return 之后、函数真正返回之前执行，所以可以改返回值
```

> 这是面试常见题，也是实用的技巧——比如在 defer 中捕获 panic 并修改返回值。

#### ⚠️ defer 在循环中的坑

```go
// ❌ 错误 — defer 在函数结束才执行，不是循环迭代结束
for _, path := range paths {
    f, _ := os.Open(path)
    defer f.Close()    // 所有文件句柄堆积到函数结束才关
}

// ✅ 正确 — 把循环体抽成单独函数
for _, path := range paths {
    func() {
        f, _ := os.Open(path)
        defer f.Close()    // 每次迭代结束就关
        // ... 处理 f
    }()
}
```

---

### 9.7 函数类型与高阶函数

```go
// 函数类型
type Handler func(w http.ResponseWriter, r *http.Request)

// 函数作为参数
func apply(nums []int, fn func(int) int) []int {
    result := make([]int, len(nums))
    for i, n := range nums {
        result[i] = fn(n)
    }
    return result
}

doubled := apply([]int{1, 2, 3}, func(n int) int { return n * 2 })
// [2, 4, 6]
```

---

本节要点：

- 多返回值 `(T, error)` 是 Go 错误处理的基础模式
- 方法就是带接收者的函数，值接收者 vs 指针接收者的选择：想改就传指针
- `defer` 在函数返回前必定执行，用于资源清理
- defer 参数在声明时求值，多个 defer 按 LIFO 执行
- ⚠️ 不要在循环里 defer，把循环体抽成函数

---

[← 上一章：控制流](08-control-flow.md) | [下一章：Interface →](10-interfaces.md)
