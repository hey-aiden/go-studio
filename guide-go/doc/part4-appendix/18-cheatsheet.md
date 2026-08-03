# 更多差异速查

> 📖 本章是快速查阅表，覆盖函数、类/struct、模块、并发、编码风格等。适合在需要时翻阅，不必从头读到尾。

### 18.1 语法速查

#### 变量与常量

| | Python | JavaScript | Go |
|------|--------|------------|-----|
| 变量 | `x = 42` | `let x = 42` | `x := 42` / `var x int = 42` |
| 常量 | `X = 42`（约定大写） | `const X = 42` | `const X = 42` |
| 多变量 | `x, y = 1, 2` | `const [x, y] = [1, 2]` | `x, y := 1, 2` |
| 零值 | `None` | `undefined` | 各类型有自己的零值 |

#### 类型

| | Python | JavaScript | Go |
|------|--------|------------|-----|
| 整数 | `int` | `number` | `int`, `int64`, `int32`... |
| 浮点 | `float` | `number` | `float32`, `float64` |
| 字符串 | `str` | `string` | `string` |
| 布尔 | `bool` | `boolean` | `bool` |
| 数组 | `list` | `Array` | `[]T`（slice）/ `[N]T`（array） |
| 字典 | `dict` | `Object` / `Map` | `map[K]V` |
| 空值 | `None` | `null` / `undefined` | `nil`（有类型的） |
| 类型检查 | `type(x)` | `typeof x` | `reflect.TypeOf(x)` 或 `fmt.Sprintf("%T", x)` |
| 类型判断 | `isinstance(x, T)` | `x instanceof T` | 类型断言 `v, ok := x.(T)` |

#### 字符串

```go
// Go
s := "hello"
len(s)                          // 5 — 字节数
s[0]                            // 104 (byte)
"你好"                           // UTF-8

import "strings"
strings.Contains(s, "ll")       // true    — PY: "ll" in s     JS: s.includes("ll")
strings.Split("a,b", ",")       // ["a","b"] — PY: "a,b".split(",") JS: "a,b".split(",")
strings.Join(arr, ",")          // "a,b" — PY: ",".join(arr)  JS: arr.join(",")
strings.ToUpper(s)              // "HELLO" — PY: s.upper()    JS: s.toUpperCase()

import "strconv"
strconv.Itoa(42)                // "42"
strconv.Atoi("42")              // (42, nil)

import "fmt"
fmt.Sprintf("x=%d", 42)         // "x=42" — PY: f"x={42}"    JS: `x=${42}`
```

#### 条件与循环

```go
// if
// PY:  if x > 0: ... elif x < 0: ... else: ...
// JS:  if (x > 0) { ... } else if (x < 0) { ... } else { ... }
// Go:
if x > 0 {
    // ...
} else if x < 0 {
    // ...
} else {
    // ...
}

// for
// PY:  for i in range(10):
// JS:  for (let i = 0; i < 10; i++)
// Go:
for i := 0; i < 10; i++ { ... }

// PY:  for item in items:
// JS:  for (const item of items) / items.forEach()
// Go:
for _, item := range items { ... }

// PY:  while x < 100:
// JS:  while (x < 100)
// Go:
for x < 100 { ... }

// 无限循环
// PY:  while True:
// JS:  while (true)
// Go:
for { ... }

// switch — Go 默认不 fall through
// PY: match/case (3.10+)
// JS: switch () { case: break; }
// Go:
switch val {
case 1, 2:
    // ...
default:
    // ...
}
```

#### 函数

```go
// 定义
// PY:  def add(a, b): return a + b
// JS:  const add = (a, b) => a + b
// Go:
func add(a, b int) int { return a + b }

// 多返回值
// PY:  def div(a, b): return a/b, None 或 raise
// JS:  function div(a,b) { if (!b) throw...; return a/b; }
// Go:
func div(a, b float64) (float64, error) {
    if b == 0 { return 0, errors.New("div by zero") }
    return a / b, nil
}

// 可变参数
// PY:  def sum(*nums):        JS: function sum(...nums)
// Go:
func sum(nums ...int) int { ... }

// 闭包
// PY:  def outer(): x=0; def inner(): nonlocal x; x+=1; return x; return inner
// Go:
func outer() func() int {
    x := 0
    return func() int { x++; return x }
}

// defer — 类似 finally 但更灵活
// PY:  try: ...  finally: f.close()
// JS:  try { ... } finally { f.close() }
// Go:
f, _ := os.Open("file")
defer f.Close()
```

#### 错误处理

```go
// PY:  try: ... except ValueError as e: ...
// JS:  try { ... } catch(e) { ... }
// Go:
result, err := doSomething()
if err != nil {
    return err
}

// 忽略错误（不推荐）
result, _ := doSomething()
```

#### 类 / Struct

```go
// PY:  class User: def __init__(self, name, age): ...
// JS:  class User { constructor(name, age) { ... } }
// Go:
type User struct {
    Name string
    Age  int
}

// 方法
// PY:  class User: def greet(self): return f"Hello, {self.name}"
// JS:  class User { greet() { return `Hello, ${this.name}` } }
// Go:
func (u User) Greet() string {
    return "Hello, " + u.Name
}

// 构造函数习惯 — Go 没有 constructor，用工厂函数
// PY:  u = User("Alice", 30)
// JS:  const u = new User("Alice", 30)
// Go:
func NewUser(name string, age int) *User {
    return &User{Name: name, Age: age}
}
u := NewUser("Alice", 30)
```

---

### 18.2 没有的东西（以及替代方案）

| Python / JS 特性 | Go 的替代 |
|------------------|-----------|
| `try/catch` 异常 | 返回 `(result, error)`，手动检查 `if err != nil` |
| 类继承 `extends` | struct 嵌入（composition） + interface |
| `while` 循环 | `for condition { }` |
| `map()` / `filter()` | `for range` 循环（直接写循环是 Go 风格） |
| `list comprehension` | `for range` + `append` |
| 三元 `a ? b : c` 或 `b if a else c` | 没有！写 `if a { b } else { c }` |
| `??` 空值合并 / `or` | 没有！写 `if x == "" { x = "default" }` |
| `?.` 可选链 | `if x != nil { x.y }` 或检查 error |
| `typeof x` | `fmt.Sprintf("%T", x)` 或 `reflect.TypeOf(x)` |
| `instanceof` | 类型断言 `v, ok := x.(T)` |
| `set` | `map[T]struct{}` |
| `enum` | `const` + `iota` |
| 泛型（完整） | Go 1.18+ 有泛型，但语法较重 |
| `console.log` / `print` | `fmt.Println` |
| `async/await` | goroutine + channel + sync |
| Promise | goroutine + channel 或 `errgroup` |
| `__str__` / `toString()` | `func (t T) String() string`（实现 `fmt.Stringer` 接口） |

---

### 18.3 常用模式速查

#### 检查 key 是否存在

```go
// map
v, ok := m["key"]
if ok { /* 存在 */ }

// type assertion
v, ok := x.(string)

// channel receive
v, ok := <-ch
```

#### 三元替代

```go
// JS: const s = count > 0 ? "有" : "无"
// Go:  没有三元，用 if
var s string
if count > 0 {
    s = "有"
} else {
    s = "无"
}
```

#### slice 操作

```go
// push
a = append(a, item)

// pop
last := a[len(a)-1]
a = a[:len(a)-1]

// shift
first := a[0]
a = a[1:]

// unshift
a = append([]T{item}, a...)

// 删除索引 i
a = append(a[:i], a[i+1:]...)

// 复制
b := make([]T, len(a))
copy(b, a)

// 过滤
var filtered []T
for _, v := range a {
    if condition(v) {
        filtered = append(filtered, v)
    }
}
```

#### 单例 / 懒加载

```go
var (
    instance *Config
    once     sync.Once
)

func GetConfig() *Config {
    once.Do(func() {
        instance = loadConfig()
    })
    return instance
}
```

---

### 18.4 常见坑点汇总

| # | 坑 | 说明 |
|---|----|------|
| 1 | 未使用的变量/import | 编译错误！用 `_` 忽略不需要的变量 |
| 2 | `nil != nil` | interface 装了一个 nil 指针 → interface 不是 nil |
| 3 | slice 底层共享 | `b := a[0:2]` 修改 b 影响 a，用 `copy` |
| 4 | map 遍历随机 | 不要依赖 map 的遍历顺序 |
| 5 | defer 在循环中 | defer 在函数结束才执行，不是循环迭代结束 |
| 6 | goroutine + 闭包 | 循环变量被多个 goroutine 共享（Go 1.21 之前） |
| 7 | 无缓冲 channel 死锁 | `ch <- 1` 无人接收 → 永久阻塞 |
| 8 | 向已关闭 channel 发送 | panic: send on closed channel |
| 9 | `string(65)` = `"A"` | `string(int)` 是 Unicode 转换，不是 `strconv.Itoa` |
| 10 | `nil` map 不能写 | `var m map[K]V` 可以读（返回零值），但写会 panic |

---

### 18.5 编码风格速记

```go
// Go 命名约定（gofmt 强制不了的部分）
// 变量：camelCase     userCount, isActive
// 常量：PascalCase    MaxRetry, DefaultPort
// 导出：PascalCase    首字母大写就是 public
// 私有：camelCase     首字母小写就是 private
// 缩写：全大写        userID, serveHTTP (不是 userId, ServeHttp)

// 包名
// - 全小写，不用下划线：userservice ✓  user_service ✗
// - 短且有意义：auth ✓  authentication_utils ✗
// - 避免 util / common / base / helper

// 接收者命名
// - 用类型首字母小写：func (u *User) 而非 func (this *User) 或 func (self *User)

// 注释
// - 导出符号必须有注释（golint 检查）
// - 格式：// 函数名 做什么

// NewUser creates a new user with the given name.
func NewUser(name string) *User { ... }
```

---

### 18.6 命令行速查

```bash
# 项目初始化
go mod init github.com/name/project       # 创建 go.mod
go mod tidy                                # 清理依赖
go get github.com/gin-gonic/gin             # 添加依赖
go get -u github.com/gin-gonic/gin          # 升级依赖

# 编译与运行
go run main.go                             # 开发运行
go run .                                   # 运行当前 package main
go build                                   # 编译当前目录
go build -o myapp                          # 指定输出名
GOOS=linux GOARCH=amd64 go build           # 交叉编译
go install ./cmd/myapp                     # 安装到 $GOPATH/bin

# 测试
go test ./...                              # 运行所有测试
go test -v ./...                           # 详细输出
go test -race ./...                        # 竞态检测（开发必开）
go test -cover ./...                       # 测试覆盖率
go test -bench=. ./...                     # 性能测试

# 代码质量
go fmt ./...                               # 格式化
go vet ./...                               # 静态分析
golangci-lint run                          # 聚合 lint（需安装）

# 工具
go mod graph                               # 依赖图
go mod why github.com/foo/bar              # 为什么需要这个依赖
go env                                     # 查看 Go 环境变量
go doc fmt.Println                         # 查看文档
```

---

[← 返回 Part IV 目录](README.md) | [← 返回主页](../README.md)
