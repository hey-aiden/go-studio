# 变量、零值与指针

> 📖 本章讲 Go 的变量声明方式、零值机制、以及指针的基本用法。Go 的零值概念让程序更安全——没有 `undefined` / `null` 恐慌。

### 7.1 变量声明的三种方式

```go
// ① 完整声明（var + 类型）
var name string
var age int = 30
var email = "a@b.com"           // 类型推断

// ② 短声明（:=）— 只能在函数内使用
name := "Alice"                  // Go 推导类型为 string
age := 30                       // int
x, y := 10, 20                  // 多变量声明

// ③ 批量声明
var (
    name   string = "Alice"
    age    int    = 30
    active bool   = true
)
```

#### `:=` vs `var` 的选择

| | `var` | `:=` |
|------|-------|------|
| 作用域 | 函数内 + 包级别 | 只能在函数内 |
| 零值声明 | `var s string`（零值 `""`） | 不支持零值声明，必须赋值 |
| 类型显式 | 可以 `var n int` | 类型由右值推导 |
| 重新声明 | 可以重新赋值 | 至少一个变量名是新的即可 `x, y := 1, 2` |

> ✅ 日常用 `:=` 就够了。需要声明零值变量或包级别变量时用 `var`。

---

### 7.2 零值（Zero Value）——安全的设计基础

Go 所有的变量声明后都有默认值，**不存在"未初始化"状态**：

```go
var i int           // 0
var f float64       // 0.0
var b bool          // false
var s string        // ""（空字符串，不是 nil！）
var p *int          // nil
var arr [3]int      // [0, 0, 0]
var sl []int        // nil
var m map[string]int // nil
var ch chan int     // nil
```

```python
# PY:  未初始化的变量直接访问会 NameError
# JS:  未声明的变量 undefined / ReferenceError
# Go:  每个变量都有零值，大胆声明直接用
```

> ⚠️ **string 的零值是 `""`（空字符串），不是 `nil`。** string 在 Go 里是值类型，不能为 nil。这是 Go 新手常见误区。

---

### 7.3 哪些值可以比较？

```go
// ✅ 可比较（== 和 !=）的「可比较类型」：数值、字符串、bool、指针、channel、interface（值非 nil）、struct（字段都可比较）、array（元素都可比较）
a := 1; b := 1
a == b           // true

// //❓   slice、map、function — 只能用 == nil 和 != nil 跟 nil 比较，不能互相比较
var s1, s2 []int
// s1 == s2        // ❌ 编译错误！slice 只能跟 nil 比较
s1 == nil         // ✅

var m1, m2 map[string]int
// m1 == m2        // ❌ 编译错误！map 只能跟 nil 比较
m1 == nil         // ✅

// 比较 slice — 用 reflect.DeepEqual(a, b)，或自己写循环比较
```

> 完整细节：Go Spec 定义了三类——**可比较类型**（comparable types）、**不可比较类型**（slice/map/function）和**接口类型**（零值/动态值的不同组合）。后两类不能用作 map key。

---

### 7.4 指针 —— 有 `&` 和 `*`，但没有指针运算

Go 保留了指针，但比 C 安全得多：

```go
// 取地址 &
x := 42
p := &x              // p 是 *int 类型，指向 x

// 解引用 *
fmt.Println(*p)      // 42 — 读取 p 指向的值
*p = 100             // 修改 p 指向的值
fmt.Println(x)       // 100 — x 也被改了

// 零值是 nil
var p *int           // nil
// *p = 42           // ❌ panic! nil 指针解引用
```

#### Go 的指针 vs C 的指针 vs Python/JS

| | Go | C | Python / JS |
|------|----|----|-------------|
| 有指针？ | ✅ | ✅ | ❌ |
| 指针运算？ | ❌ 不能 `p++` | ✅ 可以 `p++` | N/A |
| 安全性 | 编译时类型安全 + nil 检查 | 很容易段错误 | N/A |
| 用途 | 传递大对象、修改参数 | 手动内存管理 | 用引用传递代替 |

---

### 7.5 指针的使用场景

#### 场景一：函数需要修改传入的值

```go
func increment(n *int) {
    *n = *n + 1          // 通过指针修改原值
}

x := 10
increment(&x)             // 传地址
fmt.Println(x)            // 11
```

```python
# PY: 可变对象（list, dict）自动是引用传递
#     不可变对象（int, str）通过返回值修改
# Go: 想要改值就显式传指针——一目了然
```

#### 场景二：避免大 struct 的复制开销

```go
type BigStruct struct {
    Data [1024]int
}

// ❌ 不好：每次调用都复制整个 struct
func process(b BigStruct) { ... }

// ✅ 好：传指针，只复制 8 字节
func process(b *BigStruct) { ... }
```

> 不过，Go 编译器会做逸出分析（escape analysis），小对象的栈复制可能比堆分配 + 指针更快。不是所有情况都用指针更好——但作为起点，**想省复制就传指针**。

#### 场景三：区分零值和「不存在」

```go
type User struct {
    Name string
    Age  int
}

// Age=0 可能表示"没有填年龄"，也可能真的是 0 岁
type User struct {
    Name string
    Age  *int       // nil = 没填，非 nil 的 0 = 0 岁
}

age := 0
u := User{Name: "baby", Age: &age}
```

---

### 7.6 `new` 和 `&`

```go
// new(T) 分配零值 T，返回 *T
p := new(int)          // p 是 *int，*p = 0
// 等价于
var i int
p := &i

// 日常更常用 & 语法
u := &User{Name: "Alice"}   // 得到 *User

// new 和 & 在效果上等价，& 更灵活（可以直接给字段赋值）
```

> ✅ 日常用 `&T{}` 而非 `new(T)`。`new` 是 Go 早期的函数，现在社区更倾向 `&T{}`。

---

### 7.7 变量命名约定

```go
// ✅ Go 社区惯例
var userCount int       // camelCase
var isActive bool       // 布尔用 is/has/can 前缀
const MaxRetry = 3      // 常量用 PascalCase（大写开头 = 导出）

// 短作用域用短名字
for i, v := range items { ... }   // i, v, k 很常见
func (u *User) Name() string      // 接收者用类型首字母小写

// ❌ 避免
var user_count int      // Go 不用 snake_case
var uC int              // 不要缩写到不可读
```

---

本节要点：

- 函数内用 `:=`，包级别用 `var`
- 所有变量都有零值，不存在 undefined/null 恐慌
- Go 有指针但没有指针运算，安全的
- `&` 取地址，`*` 解引用
- 需要修改函数参数时传指针，省大对象复制时也传指针
- 日常用 `&T{}` 创建指针，别用 `new(T)`

---

[← 上一章：数据类型](06-data-types.md) | [下一章：控制流 →](08-control-flow.md)
