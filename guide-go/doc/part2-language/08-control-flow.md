# 控制流：if / for / switch / select

> 📖 本章讲 Go 的流程控制。Go 的控制流关键字很少：`if`、`for`、`switch`、`select`——其中 `for` 是唯一的循环关键字，`select` 是并发专属。简洁，但够用。

### 8.1 `if` — 条件判断

```go
// 基本形式
if x > 0 {
    fmt.Println("positive")
} else if x < 0 {
    fmt.Println("negative")
} else {
    fmt.Println("zero")
}

// ⚠️ Go 强制要求：
// - 条件不要加括号（go fmt 会自动去掉）
// - 开大括号 { 必须跟 if 在同一行
// - else 必须跟前一个 } 在同一行

// if 可带初始化语句（Go 特色！）
if err := doSomething(); err != nil {
    return err    // err 的作用域只在这个 if-else 块里
}

// 从 map 取值 + 判断的经典模式
if val, ok := m["key"]; ok {
    fmt.Println(val)
}

// 类型断言 + 判断
if v, ok := x.(string); ok {
    fmt.Println("it's a string:", v)
}
```

> Go 的 `if` 初始化语句非常常用——尤其在错误处理中。变量作用域只限于 if/else 块，避免了泄漏。

---

### 8.2 `for` — 唯一的循环关键字

Go 把 `while`、`do-while`、`for (;;)` 全部合并到了 `for` 一个关键字：

```go
// ① 经典 C 风格
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// ② while 风格 — 只写条件 = while
for x < 100 {
    x += x
}

// ③ 无限循环 — 三部分都不写 = while true
for {
    // ...
    if done {
        break        // break 退出循环
    }
}

// ④ range 遍历
for i, v := range items { ... }         // slice / array：索引 + 值
for k, v := range m { ... }             // map：键 + 值
for i, ch := range "你好" { ... }       // string：索引(字节) + rune
for _, v := range items { ... }         // 只要值
for i := range items { ... }            // 只要索引

// ⑤ 遍历 channel（直到关闭）
for v := range ch { ... }               // channel 关闭后自动退出
```

```python
# PY:  for i in range(10):  /  while x < 100:
# JS:  for (let i=0; i<10; i++)  /  while (x<100)
# Go:  for 包揽一切
```

#### `break` 和 `continue`

```go
// break + 标签 — 跳出多重循环
outer:
for i := 0; i < 10; i++ {
    for j := 0; j < 10; j++ {
        if i*j > 50 {
            break outer    // 跳出外层循环
        }
    }
}

// continue + 标签 — 跳到外层循环的下一次迭代
outer:
for i := 0; i < 10; i++ {
    for j := 0; j < 10; j++ {
        if j%2 == 0 {
            continue outer  // 跳到外层循环的 i++
        }
    }
}
```

---

### 8.3 `switch` — Go 的 switch 比 C 系语言更强大

```go
// ① 基本 switch — 不需要 break！Go 自动 break
switch day {
case "Mon":
    fmt.Println("Monday")
case "Tue", "Wed":               // 多个值
    fmt.Println("Midweek")
default:
    fmt.Println("Other")
}

// ② switch true — 用条件代替值（比 if-else 链更清晰）
switch {
case score >= 90:
    grade = "A"
case score >= 80:
    grade = "B"
case score >= 70:
    grade = "C"
default:
    grade = "F"
}

// ③ switch 带初始化
switch val := getValue(); val {
case 1, 2, 3:
    fmt.Println("small")
default:
    fmt.Println("other")
}

// ④ 类型 switch（用于 interface 类型判断）
switch v := x.(type) {
case int:
    fmt.Println("int:", v)
case string:
    fmt.Println("string:", v)
case nil:
    fmt.Println("nil")
default:
    fmt.Printf("unknown type: %T\n", v)
}
```

> **`fallthrough`**：如果想要 C 风格的「直落到下一个 case」，用 `fallthrough` 关键字。但极少使用——Go 的 switch 默认不 fall through 是有意为之的安全设计。

```go
switch n {
case 1:
    fmt.Println("one")
    fallthrough     // 继续执行 case 2
case 2:
    fmt.Println("one or two")
}
```

```python
# PY: Python 3.10+ 有 match/case（比 switch 更强）
# JS: switch 会 fall through，需要手动 break
# Go: 默认不 fall through，想直落要显式写 fallthrough
```

---

### 8.4 `select` — channel 多路复用

`select` 是 Go 并发编程的核心控制结构，用于同时等待多个 channel 操作：

```go
select {
case msg1 := <-ch1:
    fmt.Println("from ch1:", msg1)
case msg2 := <-ch2:
    fmt.Println("from ch2:", msg2)
case ch3 <- value:
    fmt.Println("sent to ch3")
case <-time.After(1 * time.Second):
    fmt.Println("timeout")
default:
    fmt.Println("no channel ready")
}
```

`select` 的行为：
- 随机选择一个就绪的 case 执行（防止饿死）
- 如果多个 case 同时就绪，**随机选一个**
- 有 `default` 时，没人就绪就走 default（非阻塞）
- 没有 `default` 时，阻塞等待直到有 case 就绪

> 详细用法见第 12 章「并发编程」。

---

### 8.5 `goto` — 存在但不推荐

Go 有 `goto`，但除了在某些错误处理的退出模式中，极少使用：

```go
func cleanup() {
    f, err := os.Open("file")
    if err != nil {
        goto Exit
    }
    // ... do work ...
Exit:
    f.Close()
}
```

> 大部分 `goto` 场景都可以用 `defer` 替代。少用。

---

本节要点：

- `for` 是 Go 唯一的循环关键字，覆盖 for/while/无限循环
- `switch` 默认不 fall through，不需要 `break`
- `switch` 可以不带变量（switch true），可以带类型判断
- `if` 带初始化语句是 Go 特色，尤其适合错误处理
- `select` 是 channel 专用的多路复用，并发章节详解

---

[← 上一章：变量与指针](07-variables.md) | [下一章：函数、方法与 defer →](09-functions.md)
