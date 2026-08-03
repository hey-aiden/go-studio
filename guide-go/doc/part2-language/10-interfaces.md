# Interface：Go 的抽象之道

> 📖 Interface 是理解 Go 的关键。Go 没有类继承、没有 `implements` 关键字，interface 是纯隐式的——这就是 Go 的抽象哲学。

### 10.1 什么是 Interface？

Interface 定义了一组方法签名。任何类型只要实现了这些方法，就**自动**实现了这个 interface。

```go
// 定义一个 interface
type Speaker interface {
    Speak() string
}

// Dog 类型
type Dog struct{ Name string }
func (d Dog) Speak() string {
    return d.Name + " says woof!"
}

// Cat 类型
type Cat struct{ Name string }
func (c Cat) Speak() string {
    return c.Name + " says meow!"
}

// 注意：Dog 和 Cat 都没有写 implements Speaker
// 它们"自动"实现了 Speaker 接口

// 使用
func Greet(s Speaker) {
    fmt.Println(s.Speak())
}

d := Dog{"Rex"}
c := Cat{"Whiskers"}
Greet(d)   // "Rex says woof!"
Greet(c)   // "Whiskers says meow!"
```

> **隐式实现（Duck Typing + 编译时检查）**：Go 不需要 `class Dog implements Speaker`。只要 Dog 有 `Speak() string` 方法，它就自动满足 Speaker 接口。编译器会检查，不是运行时。

```python
# PY:  Duck typing — 运行时检查（AttributeError on missing method）
#      Protocol class — 显式继承（静态检查工具会报）
# Java: implements 关键字 — 编译时检查但必须显式声明
# Go:   不需要声明，编译时自动检查 — 最佳结合
```

---

### 10.2 Interface 的基本用法

```go
// 最常用的 Go 标准库接口
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// 组合接口
type ReadWriter interface {
    Reader
    Writer
}

// 任何有 Read 方法的类型都是 Reader
// 文件、网络连接、bytes.Buffer、strings.Reader... 都是 Reader
var r io.Reader
r = os.Stdin         // ✅ 都有 Read 方法
r = &bytes.Buffer{}  // ✅
r = strings.NewReader("hello") // ✅
```

---

### 10.3 空 Interface — `interface{}` / `any`

空 interface 没有任何方法，所以**任何类型都实现了它**——类似泛型的祖宗：

```go
// 旧写法（Go 1.17 之前）
var x interface{}
x = 42
x = "hello"
x = struct{ Name string }{"Alice"}

// Go 1.18+ 推荐写法
var x any          // any 是 interface{} 的别名，完全等价
x = 42
x = "hello"
```

```python
# PY:  Any / object  — 但 Go 的 any 更底层
# JS:  any / unknown
# Go:  interface{} / any  — 真正的万能类型容器
```

> ⚠️ `any` 变量里存的到底是什么类型？你**必须**用类型断言才能取出来用。直接拿 `any` 变量做不了任何操作（除了重新赋值）。

---

### 10.4 类型断言（Type Assertion）

```go
var x any = "hello"

// ① 标准断言 — 失败会 panic
s := x.(string)         // "hello"
// n := x.(int)         // ❌ panic! x 存的是 string 不是 int

// ② 安全断言（comma ok 模式）— 推荐的写法
s, ok := x.(string)     // s="hello", ok=true
n, ok := x.(int)        // n=0, ok=false (不 panic)

// ③ 类型 switch
switch v := x.(type) {
case string:
    fmt.Println("string:", v)
case int:
    fmt.Println("int:", v)
case nil:
    fmt.Println("nil")
default:
    fmt.Printf("unknown type: %T\n", v)
}
```

---

### 10.5 ⚠️ Interface 的 nil 陷阱

这是 Go 最著名的坑之一——interface 的 nil 判断要看两部分：

```go
func getError() error {
    var p *MyError = nil   // p 是指针，值为 nil
    return p               // 返回的 error 接口不是 nil！
}

func main() {
    err := getError()
    if err != nil {
        fmt.Println("error:", err)  // 会执行这行！虽然 p 是 nil
    }
    // err != nil 为 true，因为 interface 内部 (type=*MyError, value=nil)
    // interface nil 要求 type 和 value 都 nil
}
```

```
interface 的内部表示 = (type, value)

var i interface{}      // (nil, nil)   — 真正的 nil
i = (*MyError)(nil)    // (*MyError, nil) — type 不是 nil，所以 i != nil

正确做法：
func getError() error {
    // 直接 return nil
    return nil          // ✅ error 接口的 nil
}
```

> **记忆口诀：interface nil = type nil + value nil。** 当函数的返回类型是 interface（如 `error`），不要返回一个"装着 nil 指针"的接口——直接 `return nil`。

---

### 10.6 Interface 设计原则

Go 社区有一套关于 interface 的共识：

#### 原则一：Accept interfaces, return structs

```go
// ✅ 好：参数用 interface，接收面广
func Save(w io.Writer, data []byte) error {
    _, err := w.Write(data)
    return err
}
// Save 接受任何实现了 Write 的东西：文件、网络、buffer...

// ✅ 好：返回具体类型，调用方知道拿到的是什么
func NewUser(name string) *User {
    return &User{Name: name}
}
```

#### 原则二：Interface 在使用处定义，不是实现处

```go
// ❌ 不好：在实现处定义 interface
// user.go
type UserService interface { ... }   // 跟 User 放一起
type User struct { ... }

// ✅ 好：在调用处定义 interface
// handler.go
type userGetter interface {           // 调用方只定义自己需要的方法
    GetUser(id int) (*User, error)
}

func HandleGetUser(s userGetter) http.HandlerFunc {
    // ...
}
// 这样 userGetter 只需要 GetUser —— 即使 UserService 有 20 个方法，这里只暴露 1 个
```

#### 原则三：Interface 要小

```go
// ✅ Go 标准库的 interface 几乎都是 1-3 个方法
type Reader interface { Read([]byte) (int, error) }
type Writer interface { Write([]byte) (int, error) }
type Stringer interface { String() string }

// ❌ 大 interface 是反模式
type MegaService interface {   // 10+ 个方法 = 设计有问题
    GetUser() ...
    CreateUser() ...
    DeleteUser() ...
    GetOrder() ...
    // ...
}
```

---

### 10.7 常用标准库 Interface

| Interface | 方法 | 场景 |
|-----------|------|------|
| `io.Reader` | `Read([]byte) (int, error)` | 一切读取操作 |
| `io.Writer` | `Write([]byte) (int, error)` | 一切写入操作 |
| `io.Closer` | `Close() error` | 可关闭的资源 |
| `fmt.Stringer` | `String() string` | 自定义打印格式（类似 `__str__`） |
| `error` | `Error() string` | 错误类型（Go 中最常用的 interface） |
| `http.Handler` | `ServeHTTP(ResponseWriter, *Request)` | HTTP 处理器 |
| `sort.Interface` | `Len() / Less() / Swap()` | 自定义排序 |

---

### 10.8 Interface vs 其他语言的对比

| | Go Interface | Python Protocol | Java Interface | TypeScript Interface |
|------|-------------|-----------------|----------------|---------------------|
| 实现方式 | 隐式（有方法即可） | 隐式（运行时） | 显式 `implements` | 结构匹配 |
| 检查时机 | 编译时 | 运行时 | 编译时 | 编译时 |
| 需要声明？ | ❌ 不需要 | ❌ 不需要 | ✅ 需要 | 可选 |
| 空接口 | `interface{}` / `any` | `Any` | `Object` | `unknown` |

---

本节要点：

- Interface 是隐式的——实现所有方法就算实现了接口，不需要声明
- `any`（`interface{}`）是万能容器，取出来必须类型断言
- ⚠️ interface nil = type nil + value nil，不要把 nil 指针装进 interface 返回
- 设计原则：小接口，在使用处定义，接受接口返回 struct
- `io.Reader` / `io.Writer` / `error` / `fmt.Stringer` 是最常用的标准接口

---

[← 上一章：函数与方法](09-functions.md) | [下一章：错误处理 →](11-error-handling.md)
