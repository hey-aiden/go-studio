# Go 的方法设计：为什么函数要挂在类型上

## 问题起点

其他主流语言把数据和操作锁在一起：

```java
// Java
class Counter {
    int value;
    void add(int n) { this.value += n; }  // 方法在 class 里面
}
```

```python
# Python
class Counter:
    def __init__(self):
        self.value = 0
    def add(self, n):          # 方法在 class 里面
        self.value += n
```

Go 的做法恰恰相反——**类型只定义数据，方法写在外面**：

```go
// Go
type Counter struct { Value int }    // ← 只有数据，没有函数

func (c *Counter) add(n int) {      // ← 方法独立定义，挂在类型上
    c.Value += n
}
```

## 设计哲学

Go 的设计者（Ken Thompson, Rob Pike, Robert Griesemer）刻意拒绝了 class 体系。核心考量：

### 1. 类型和方法是正交的

class 语言里，数据和操作被强制封装在一起。Go 把它们拆成两条独立的线：

```
┌─────────────────┐     ┌──────────────────────────┐
│   type 定义数据   │     │  func 定义方法（散落各处）   │
│                  │     │                          │
│  type Counter    │     │  func (c *Counter) add() │
│  type Score int  │     │  func (s Score) pass()   │
│  type User       │     │  func (u User) name()    │
└─────────────────┘     └──────────────────────────┘
         ↕                          ↕
    没有耦合关系，方法可以在包的任何文件中追加
```

优势：按**功能**而非按**类型**拆分文件。一个包的所有 User 相关方法可以分散在 `user.go`、`user_json.go`、`user_db.go` 中，各管各的。

### 2. 不只是 struct——任何类型都能有方法

在 class 语言中，只有 class 能定义方法。Go 里内置类型别名、甚至原生类型别名都可以有方法：

```go
type Score int                    // 基于 int 的新类型

func (s Score) pass() bool {
    return s >= 60
}

var s Score = 85
fmt.Println(s.pass())             // true — int 也可以有方法
```

这在 Java/Python 里是不可想象的——你不能给 `int` 加个 `.pass()` 方法。

### 3. 方法只是语法糖——接收者就是第一个参数

Go 的方法在运行时和普通函数**完全等价**：

```go
// 这两者在内存布局和执行上没有任何区别
func addPtr(c *Counter, n int) { c.Value += n }       // 普通函数
func (c *Counter) addPtr(n int) { c.Value += n }      // 方法

// 调用对比
addPtr(&c, 10)     // 函数：传指针作为第一个参数
c.addPtr(10)       // 方法：接收者前移到 func 后面，只是写法不同
```

这个设计来自 C 的传统——Ken Thompson 不想发明一套全新的调度机制，方法就是函数，接收者就是第一个参数。

### 4. 显式的值 vs 指针语义

class 语言的 `this`/`self` 在 Java 里是引用，在 C++ 里可以是引用或指针——你得靠记忆。Go 直接写在签名里：

```go
func (c Counter) addValue(n int) { ... }    // 一目了然：值接收者（副本）
func (c *Counter) addPtr(n int) { ... }     // 一目了然：指针接收者（原值）
```

读代码的人不用查文档就知道函数会不会修改原值。这是 Go 显式哲学的一个体现。

### 5. 接口隐式实现

因为没有 class，Go 的接口不需要声明 "implements"：

```go
// 标准库定义的 error 接口（builtin 内置）
type error interface {
    Error() string
}

// 任何类型只要有 Error() string 方法，就自动是 error
type DivideError struct {
    Dividend int
    Divisor  int
}

func (e *DivideError) Error() string {         // 实现了 Error() string
    return fmt.Sprintf("cannot divide %d by %d", e.Dividend, e.Divisor)
}
// *DivideError 自动就是 error 类型，什么都不用声明
```

class 语言需要写 `class DivideError implements Error`，Go 的方法定义了就行，接口由**使用者定义**，实现者甚至不知道接口的存在。

## 和其他语言的对照

| | Java | Python | Go |
|------|------|--------|-----|
| 类型体系 | class | class | type（struct 或自定义类型） |
| 方法定义 | 在 class 内部 | 在 class 内部 | 在 type 外部，通过接收者绑定 |
| 接收者关键字 | `this`（隐式） | `self`（显式第一个参数） | 在 `func` 后显式声明 `(c *T)` |
| 值/引用语义 | 隐式（基本类型值，对象引用） | 隐式（可变/不可变） | 显式 `(c T)` vs `(c *T)` |
| 接口实现 | 显式 `implements` | 鸭子类型 | 只靠方法签名匹配 |
| 能否给基础类型加方法 | ❌ | ❌ | ✅ `type Score int` 即可 |

## 简言之

> Go 的方法就是**把函数的第一个参数挪到 func 后面去**——没有额外的运行时开销，没有虚拟方法表，没有复杂的继承链。它只是让调用方式从 `fn(obj, arg)` 变成 `obj.fn(arg)`。

这种设计贯穿了 Go 的核心理念：**简单的东西不应该包装成复杂的东西**。一个方法就是一个函数，一个接口就是一组方法签名，一个结构体就是一组字段。它们之间通过最简单的规则组合，不需要 class 这个中间概念。
