# 数据类型对照

> 📖 本章是 Go 语言基础的第一站，以 Python / JS 对照方式讲解所有内置类型。

### 6.1 整体映射

| Python | JavaScript | Go | 关键差异 |
|--------|------------|-----|----------|
| `int` | `number` | `int` / `int8` / `int64`... | Go 的 `int` 大小跟平台有关（32位或64位） |
| `float` | `number` | `float32` / `float64` | JS 统一 64-bit 浮点；Go 区分两种精度 |
| — | `bigint` | `int64` / `uint64` | Go 没有原生大整数，需要用 `math/big` |
| `bool` | `boolean` | `bool` | 都是 `true` / `false`，但 Go 不能跟数字互转 |
| `str` | `string` | `string` | Python/Go 都是不可变；JS 也是不可变 |
| `None` | `null` / `undefined` | `nil` | `nil` 有类型（pointer/slice/map/chan/func/interface 可以为 nil） |
| `bytes` | `Uint8Array` | `[]byte` | Go 的 `[]byte` 就是字节切片 |
| `list` | `Array` | `[]T` (slice) | Go 有 slice 和 array 两种，slice 是主力 |
| `tuple` | — | ❌ 无对应 | Go 没有元组类型，用 struct 或多返回值 |
| `dict` | `Object` / `Map` | `map[K]V` | Go 的 map 键类型可比即可，不需要可哈希 |
| `set` | `Set` | ❌ 无内置 | Go 没有 set，用 `map[T]struct{}` 代替 |
| `type` / `class` | `class` | `struct` | Go 的 struct 只有数据，方法单独定义 |
| — | `Symbol` | ❌ 无对应 | Go 通常用常量或 `iota` |

---

### 6.2 各类型详解

#### 整数 — `int`, `int8`, `int16`, `int32`, `int64`, `uint`...

Go 的整数类型比 Python/JS 多得多，按场景选择：

```go
// 常用
var a int        // 跟平台有关（64-bit on 64-bit OS），最常用
var b int64      // 显式 64-bit，数据库 ID、时间戳用这个
var c uint       // 无符号整数，很少用（除非处理位运算或网络协议）

// 不常用但有特定用途
var d int8       // -128 ~ 127
var e uint8      // 0 ~ 255，同 byte
var f int32      // 同 rune（Unicode 码点）
var g uintptr    // 大到能存指针，几乎不直接使用

// PY: x = 42
// Go:
x := 42          // 默认 int
x := int64(42)   // 显式指定

// 可以用 _ 分隔大数字
oneMillion := 1_000_000   // 纯视觉辅助
```

> ⚠️ **不同整数类型之间不能直接运算**，必须显式转换：`int(a) + int(b)`。Go 没有隐式类型转换。

#### 浮点数 — `float32` / `float64`

```go
var f float64 = 3.14      // 默认 float64（和 JS number 一样是 64-bit）

// 浮点精度问题 — 和各语言一样
0.1 + 0.2                  // 0.30000000000000004

// 比较浮点数：不用 ==，用差值判断
import "math"
math.Abs(a - b) < 0.0001   // 约等于比较
```

> ✅ `float64` 是默认选择。`float32` 只在内存敏感的极端场景使用（图形、嵌入式）。

#### 布尔 — `bool`

```go
var ok bool = true
var fail bool = false

// ⚠️ Go 的 bool 和 int 完全不互通！
// var n int = true       // ❌ 编译错误！不能把 true 当 1
// if 1 { ... }           // ❌ 编译错误！1 不是布尔值
// 这点和 C/Python/JS 都不一样

// 必须显式比较
if x > 0 { ... }           // ✅
```

#### 字符串 — `string`

```go
s := "hello"                    // 双引号
s := `multi
line
string`                         // 反引号 = 原始字符串（类似 Python r"""..."""）

// 拼接
s := "hello " + "world"         // + 拼接
s := fmt.Sprintf("x=%d", 42)    // 格式化，类似 Python f-string

// 常用操作
len("hello")                    // 5  （字节数！不是字符数）
"hello"[0]                      // 104 （byte，不是 "h"！）

// ⚠️ Unicode 字符串的坑
len("你好")                      // 6（UTF-8 编码后每个中文 3 字节）
len([]rune("你好"))              // 2（用 rune 算字符数）

import "strings"
strings.Contains("hello", "el")  // true  — 同 Python "el" in "hello"
strings.HasPrefix("hi.txt", "hi") // true
strings.Split("a,b,c", ",")      // ["a", "b", "c"]
strings.Join([]string{"a","b"}, ",") // "a,b"
strings.ToUpper("hello")         // "HELLO"
strings.TrimSpace(" hi ")        // "hi"
```

> ⚠️ Go 的 `string` 底层是 UTF-8 编码的**不可变字节序列**。`len()` 返回的是字节数不是字符数。遍历字符串用 `for range` 会自动按 rune 处理。

#### 数组 — `[N]T`（固定长度）

```go
var arr [3]int                     // [0, 0, 0] — 零值初始化
arr := [3]int{1, 2, 3}            // 声明 + 初始化
arr := [...]int{1, 2, 3}          // 编译器推导长度
arr[0] = 10                        // 修改元素

// ⚠️ 数组是值类型 — 传递时会复制整个数组！
func modify(arr [3]int) {
    arr[0] = 999                   // 只改了副本，外部不受影响
}
// 想要修改原数组，传指针
func modify(arr *[3]int) {
    arr[0] = 999
}
```

> 数组长度是类型的一部分：`[3]int` 和 `[4]int` 是不同类型。**日常几乎不用数组，用 slice。**

#### Slice — `[]T`（动态数组，主力数据结构）

```go
// 创建
s := []int{1, 2, 3}              // 字面量
s := make([]int, 3)               // make([]T, length)，零值 [0, 0, 0]
s := make([]int, 3, 5)            // make([]T, length, capacity)

// 增删改查
s = append(s, 4)                  // [1, 2, 3, 4] — 追加（返回新的 slice）
s = append(s, s2...)              // 拼接两个 slice（... 展开）
s[1] = 20                         // 修改
s[0:2]                            // 切片 [1, 20] — 左闭右开

// ⚠️ 删除元素 — Go 没有内置的 delete，用 append
i := 1                            // 要删除的索引
s = append(s[:i], s[i+1:]...)     // 删除索引 1

// 遍历
for i, v := range s { ... }       // i = 索引, v = 值
for _, v := range s { ... }       // 只要值
for i := range s { ... }          // 只要索引

// ⚠️ slice 底层共享数组
a := []int{1, 2, 3, 4, 5}
b := a[0:2]                       // b = [1, 2]
b[0] = 999                        // a 也变了！a = [999, 2, 3, 4, 5]
// 想要独立副本：
b := make([]int, len(a))
copy(b, a)                        // b 现在是独立副本
```

#### Slice 常用操作速查

```go
import "slices"  // Go 1.21+ 标准库

s := []int{3, 1, 4, 2}

// 查找
slices.Contains(s, 4)           // true — 是否包含

// 排序
slices.Sort(s)                  // [1, 2, 3, 4] — 原地排序
slices.Reverse(s)               // [4, 3, 2, 1] — 原地反转
slices.SortFunc(users, func(a, b User) int { return cmp.Compare(a.Age, b.Age) })

// 插入、删除、替换
s = slices.Insert(s, 2, 99)     // [1, 2, 99, 3, 4] — 在索引 2 插入 99
s = slices.Delete(s, 1, 3)      // [1, 4] — 删除索引 [1, 3) 区间
s = slices.Replace(s, 0, 2, 99) // [99, 3, 4] — 替换索引 [0, 2) 为 99

// 拷贝
s2 := slices.Clone(s)           // 浅拷贝（独立底层数组）

// 去重（需先排序）
slices.Sort(s)
s = slices.Compact(s)           // 移除相邻重复

// 裁剪容量
s = slices.Clip(s)              // cap 裁剪到等于 len，释放多余内存

// 比较
slices.Equal(a, b)              // 元素逐个相等
```

Go 1.21 以前的手动写法：

```go
// 过滤（没有内置，自己写）
var filtered []int
for _, v := range s {
    if v > 2 {
        filtered = append(filtered, v)
    }
}

// 查找（slices.Contains 出现前）
found := false
for _, v := range s {
    if v == 4 { found = true; break }
}
```

```python
# PY:   a = [1, 2, 3]; a.append(4); a.pop()
# JS:   a.push(4); a.pop()
# Go:   a = append(a, 4); slices.Delete(s, i, i+1) 或手动 append(s[:i], s[i+1:]...)
```

#### Slice 的内部结构

```
slice 是一个描述符（24 字节）：
┌──────────┐
│  ptr     │ → 指向底层数组
│  len     │   当前元素个数
│  cap     │   底层数组容量
└──────────┘

append 时：
  - len < cap → 直接在底层数组上追加（共享！）
  - len == cap → 分配新数组，拷贝数据，追加（不共享了）
```

**`append` 共享底层数组的坑（最常见的 slice 陷阱）：**

```go
// 初始切片：len=3, cap=5
a := make([]int, 3, 5)
a[0], a[1], a[2] = 1, 2, 3

// append 一个元素，没超过 cap=5
b := append(a, 4)
// a=[1,2,3]  b=[1,2,3,4]  ← 同一个底层数组！

a[0] = 999
// a=[999,2,3]  b=[999,2,3,4]
//                  ↑ b[0] 也变了！因为底层数组共享

// 但如果 append 超过 cap，会脱离关系
c := make([]int, 3, 3)
c[0], c[1], c[2] = 10, 20, 30
d := append(c, 40)   // cap=3 不够了 → 分配新数组
c[0] = 999
// c=[999,20,30]  d=[10,20,30,40]
//                         ↑ d 没变，因为 append 时扩容了，d 指向了新数组
```

> 🛑 **关键**：`append` 返回的切片不一定独立——没超过 cap 就还是同一个底层数组。要彻底独立，用 `copy`：`dst := make([]int, len(src)); copy(dst, src)`。

**二维切片（嵌套 append 的坑）：**

```go
multiList := [][]int{}
list1 := []int{1, 2, 3}
list2 := []int{4, 5, 6}

// ❌ 这样 append 进去，list1 和 multiList[0] 共享底层数组
multiList = append(multiList, list1, list2)
list1[0] = 999
fmt.Println(multiList[0][0]) // 999，跟着变了！

// ✅ 正确做法：每一行都 make + copy，确保独立
for _, row := range [][]int{list1, list2} {
    clone := make([]int, len(row))
    copy(clone, row)
    multiList = append(multiList, clone)
}
// 或手写每一行：
// row1 := make([]int, len(list1)); copy(row1, list1)
// row2 := make([]int, len(list2)); copy(row2, list2)
// multiList = append(multiList, row1, row2)
```

> 🛑 **Go 没有内置深拷贝**。`append` 只拷贝 slice 头（24 字节），不拷贝底层数据。二维切片的每一行都需要手动 `make` + `copy` 逐层处理。

> ⚠️ **slice 的底层数组共享是 Go 新手最常见的坑**。`a[0:2]` 切片出来的 slice 和原 slice 共享同一个底层数组。不确定时，用 `copy()`。

#### Map — `map[K]V`

```go
// 创建
m := map[string]int{
    "alice": 30,
    "bob":   25,
}
m := make(map[string]int)        // 空 map

// 增删查
m["charlie"] = 35                  // 增/改
delete(m, "alice")                 // 删
age, ok := m["alice"]              // 安全查找 — ok=true 表示键存在
if !ok {
    fmt.Println("key not found")
}

// ⚠️ 不存在的键返回零值，不会报错
m["nonexist"]                      // 0（int 的零值），不 panic！
// 所以一定要用 ok 模式判断是否存在

// 遍历 — 顺序随机！Go 故意打乱 map 遍历顺序
for key, value := range m { ... }
for key := range m { ... }

// nil map
var m map[string]int               // nil map
m["key"] = 1                       // ❌ panic! nil map 只能读不能写
m := make(map[string]int)          // ✅ 可读可写
```

> ⚠️ **`delete(m, key)` 即使 key 不存在也不会报错**——安全操作。map 的遍历顺序是随机的，不要依赖遍历顺序。

#### Struct — 结构体

```go
type User struct {
    Name    string    // 首字母大写 = 导出
    Age     int
    email   string    // 首字母小写 = 私有
}

// 创建
u := User{"Alice", 30, "a@b.com"}         // 按位置（不推荐）
u := User{Name: "Alice", Age: 30}          // 按字段名（推荐）
u := User{}                                 // 零值初始化

// 访问
u.Name = "Bob"
fmt.Println(u.Name)
```

struct 在第 9 章（函数与方法）和第 10 章（Interface）中会深入讲解。

#### Set — Go 没有内置 set

```go
// 用 map[T]struct{} 代替
seen := make(map[string]struct{})
seen["apple"] = struct{}{}           // 添加
if _, ok := seen["apple"]; ok {      // 检查存在
    fmt.Println("exists")
}
delete(seen, "apple")                 // 删除
```

`struct{}` 不占内存，是最省空间的 value 类型。

---

### 6.3 类型转换

```go
// Go 必须显式类型转换，没有隐式转换
var i int = 42
var f float64 = float64(i)          // int → float64
var u uint = uint(f)                 // float64 → uint

// 字符串 ↔ 数字 — 必须用 strconv
import "strconv"
s := strconv.Itoa(42)                // int → string  → "42"
n, err := strconv.Atoi("42")         // string → int  → 42, nil
f, err := strconv.ParseFloat("3.14", 64) // string → float64

// 字符串 ↔ []byte
b := []byte("hello")                 // string → []byte
s := string(b)                       // []byte → string
```

> Go 没有 Python 的 `int("42")` 或 JS 的 `parseInt("42")` 那样的直接转换——数字和字符串互转必须通过 `strconv` 包。

---

### 6.4 类型速查表

| | Python | JavaScript | Go |
|------|--------|------------|-----|
| 动态数组 | `list` | `Array` | `[]T` (slice) |
| 固定数组 | N/A | `TypedArray` | `[N]T` |
| 哈希表 | `dict` | `Object` / `Map` | `map[K]V` |
| 无重复集合 | `set` | `Set` | `map[T]struct{}` |
| 记录/对象 | `class` / `dataclass` | `class` / `{}` | `struct` |
| 多类型组合 | `tuple` | `[]` | 多返回值或 struct |
| 字符串 | `str` | `string` | `string` |
| 字节 | `bytes` | `Uint8Array` | `[]byte` |

---

本节要点：

- 日常用 `int`、`float64`、`string`、`bool`、`[]T`、`map[K]V`、`struct`
- slice 是主力数据结构；数组很少直接使用
- map 遍历顺序随机；取不存在的 key 返回零值不 panic
- Go 没有 set，用 `map[T]struct{}` 代替
- 类型转换必须显式；字符串↔数字用 `strconv`

---

[← 返回 Part II 目录](README.md) | [下一章：变量、零值与指针 →](07-variables.md)
