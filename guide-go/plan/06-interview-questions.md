# Go 高频面试题精选

## 目录
- [1. 基础语法](#1-基础语法)
- [2. 数据结构](#2-数据结构)
- [3. 并发编程](#3-并发编程)
- [4. 内存管理](#4-内存管理)
- [5. 接口与反射](#5-接口与反射)
- [6. 性能优化](#6-性能优化)
- [7. Web 开发](#7-web-开发)
- [8. 编码实践](#8-编码实践)

---

## 1. 基础语法

### Q1: Go 有哪些数据类型？

**基本类型**：
- 布尔：`bool`
- 整数：`int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `uintptr`
- 浮点：`float32`, `float64`
- 复数：`complex64`, `complex128`
- 字符串：`string`
- 字符：`rune`（int32 别名），`byte`（uint8 别名）

**复合类型**：
- 数组：`[n]T`
- 切片：`[]T`
- 映射：`map[K]V`
- 结构体：`struct`
- 指针：`*T`
- 函数：`func`
- 接口：`interface`
- 通道：`chan T`

---

### Q2: := 和 = 的区别？

```go
// := 短变量声明（自动推导类型）
// 只能在函数内使用，自动声明 + 赋值
x := 10

// = 赋值
// 变量必须已声明
var x int
x = 10

// 常见错误
var x int
x := 10  // ❌ 编译错误：x 重复声明
```

**要点**：
- `:=` 不能用于全局变量
- `:=` 左侧至少有一个新变量
- `=` 用于已声明的变量

---

### Q3: new 和 make 的区别？

```go
// new(T) 返回 *T，分配零值内存
p := new(int)       // *int，值为 0
fmt.Println(*p)     // 0

// make(T, ...) 返回 T，用于 slice、map、chan
s := make([]int, 5) // []int，长度为 5，值为 [0 0 0 0 0]
m := make(map[string]int)  // map，已初始化，可直接使用
c := make(chan int)        // chan，已初始化
```

**区别**：
- `new` 返回指针，适用所有类型
- `make` 返回值，仅用于 slice、map、chan
- `make` 可以指定长度和容量

---

### Q4: defer 的执行顺序？

```go
func example() {
    defer fmt.Println("1")
    defer fmt.Println("2")
    defer fmt.Println("3")
    fmt.Println("4")
}

// 输出：
// 4
// 3
// 2
// 1
```

**规则**：
1. **LIFO**（后进先出）：defer 按栈顺序执行
2. **参数立即求值**：defer 语句执行时就计算参数
3. **函数返回前执行**：在 return 之后、函数退出之前

**经典陷阱**：
```go
func trap() (i int) {
    defer func() { i++ }()
    return 1  // 先赋值 i=1，再执行 defer，最终 i=2
}
fmt.Println(trap())  // 输出：2
```

---

## 2. 数据结构

### Q5: Slice 和 Array 的区别？

| 特性 | Array | Slice |
|------|-------|-------|
| 长度 | 固定 | 动态 |
| 类型 | 值类型 | 引用类型 |
| 传递 | 完整拷贝 | 拷贝 slice header（24 字节） |
| 零值 | 元素零值 | `nil` |
| 使用场景 | 固定大小集合 | 绝大多数场景 |

```go
// Array
arr := [3]int{1, 2, 3}
arr2 := arr  // 完整拷贝
arr2[0] = 999
fmt.Println(arr[0])   // 1（不受影响）

// Slice
s := []int{1, 2, 3}
s2 := s  // 共享底层数组
s2[0] = 999
fmt.Println(s[0])     // 999（被修改）
```

---

### Q6: Slice 扩容机制？

**扩容策略**（Go 1.18+）：
1. 如果新容量 > 2 倍旧容量，直接使用新容量
2. 否则：
   - 旧容量 < 256：新容量 = 2 倍旧容量
   - 旧容量 >= 256：新容量 = 旧容量 + (旧容量 + 3*256) / 4

```go
s := make([]int, 0)
for i := 0; i < 10; i++ {
    s = append(s, i)
    fmt.Printf("len=%d cap=%d\n", len(s), cap(s))
}
// len=1 cap=1
// len=2 cap=2
// len=3 cap=4
// len=4 cap=4
// len=5 cap=8
// ...
```

**注意**：扩容会分配新数组，原 slice 引用失效。

---

### Q7: Map 是线程安全的吗？

**不是**。并发读写会 panic。

```go
m := make(map[int]int)

// ❌ 并发读写会 panic
go func() {
    for i := 0; i < 1000; i++ {
        m[i] = i
    }
}()
go func() {
    for i := 0; i < 1000; i++ {
        _ = m[i]
    }
}()
```

**解决方案**：
1. **sync.Map**：适合读多写少
2. **读写锁**：`sync.RWMutex`
3. **channel**：通过 goroutine 串行化访问

---

### Q8: Map 的 delete 会释放内存吗？

**不会立即释放**。删除键值对后，map 的内存不会缩减。

```go
m := make(map[int][128]byte)
for i := 0; i < 1000000; i++ {
    m[i] = [128]byte{}
}

// 删除所有元素
for k := range m {
    delete(m, k)
}

// map 仍占用大量内存
```

**解决方案**：
- 如果 map 很大且需要大量删除，考虑重新创建 map

---

## 3. 并发编程

### Q9: Goroutine 和线程的区别？

| 特性 | Goroutine | 线程 |
|------|-----------|------|
| 初始栈 | 2KB（可增长） | 1-2MB |
| 调度 | 用户态（Go 运行时） | 内核态 |
| 切换开销 | 极低 | 较高 |
| 数量 | 可轻松上万 | 受限 |

**M:N 调度模型**：
- M 个 goroutine 调度到 N 个 OS 线程上
- GMP 模型：G（goroutine）、M（machine/thread）、P（processor）

---

### Q10: Channel 有缓冲和无缓冲的区别？

```go
// 无缓冲（同步）
ch := make(chan int)
ch <- 1  // 阻塞，直到有接收者

// 有缓冲（异步）
ch := make(chan int, 2)
ch <- 1  // 不阻塞
ch <- 2  // 不阻塞
ch <- 3  // 阻塞，缓冲区已满
```

**特点**：
- 无缓冲：发送阻塞直到接收，保证同步
- 有缓冲：缓冲区未满时不阻塞，解耦发送和接收

---

### Q11: 如何优雅关闭 Channel？

**规则**：
- 只在发送方关闭
- 不要向已关闭的 channel 发送（panic）
- 关闭已关闭的 channel 会 panic

```go
// ✅ 正确
func producer(ch chan<- int) {
    defer close(ch)
    for i := 0; i < 10; i++ {
        ch <- i
    }
}

func consumer(ch <-chan int) {
    for v := range ch {  // 自动检测关闭
        fmt.Println(v)
    }
}

ch := make(chan int)
go producer(ch)
consumer(ch)
```

---

### Q12: 如何防止 Goroutine 泄漏？

**常见泄漏场景**：
1. Channel 阻塞（发送方永远等待）
2. 死循环
3. 等待永远不会到来的信号

```go
// ❌ 泄漏：goroutine 永久阻塞
func leak() {
    ch := make(chan int)
    go func() {
        ch <- 1  // 永久阻塞，无接收者
    }()
}

// ✅ 使用 context 控制生命周期
func noLeak(ctx context.Context) {
    ch := make(chan int)
    go func() {
        select {
        case ch <- 1:
        case <-ctx.Done():
            return  // 可退出
        }
    }()
}
```

---

### Q13: WaitGroup 使用注意事项？

```go
// ❌ 错误：Add 在 goroutine 内
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    go func() {
        wg.Add(1)  // ❌ 竞态：可能在 Wait 之后才 Add
        defer wg.Done()
        // do work
    }()
}
wg.Wait()

// ✅ 正确：Add 在启动 goroutine 之前
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        // do work
    }()
}
wg.Wait()
```

---

## 4. 内存管理

### Q14: Go 的 GC 机制？

**三色标记法 + 写屏障**：

1. **三色标记**：
   - 白色：未访问
   - 灰色：已访问，但子对象未扫描
   - 黑色：已访问，且子对象已扫描

2. **并发标记**：GC 与程序并发执行
3. **写屏障**：防止漏标（标记期间新增的引用）

**触发时机**：
- 内存分配达到阈值（GOGC 环境变量，默认 100%）
- 手动调用 `runtime.GC()`
- 2 分钟未触发 GC

---

### Q15: 如何减少 GC 压力？

1. **复用对象**：`sync.Pool`
2. **减少指针**：值类型减少扫描
3. **预分配**：避免频繁 append 扩容
4. **批量操作**：减少小对象分配

```go
// ❌ 大量小对象
for i := 0; i < 1000000; i++ {
    s := fmt.Sprintf("%d", i)  // 每次都分配
    _ = s
}

// ✅ 复用 buffer
var buf bytes.Buffer
for i := 0; i < 1000000; i++ {
    buf.Reset()
    buf.WriteString(strconv.Itoa(i))
    _ = buf.String()
}
```

---

### Q16: 栈内存和堆内存的区别？

| 特性 | 栈 | 堆 |
|------|-----|-----|
| 分配速度 | 快（移动栈指针） | 慢（需要 GC 管理） |
| 生命周期 | 函数返回后回收 | GC 回收 |
| 大小 | 有限（默认 2KB 起） | 理论无限 |

**逃逸分析**：编译器决定变量分配在栈还是堆。

```go
// 逃逸到堆
func escape() *int {
    x := 10
    return &x  // x 逃逸到堆
}

// 留在栈
func noEscape() int {
    x := 10
    return x  // x 在栈上
}
```

查看逃逸分析：
```bash
go build -gcflags="-m" main.go
```

---

## 5. 接口与反射

### Q17: Interface 的底层结构？

**两种类型**：
1. **eface**（空接口 `interface{}`）：
   ```go
   type eface struct {
       _type *_type        // 类型信息
       data  unsafe.Pointer // 数据指针
   }
   ```

2. **iface**（非空接口）：
   ```go
   type iface struct {
       tab  *itab         // 接口表（类型 + 方法）
       data unsafe.Pointer // 数据指针
   }
   ```

---

### Q18: 空接口和 nil 的坑？

```go
var p *int = nil
var i interface{} = p

fmt.Println(i == nil)  // false！

// 原因：i 不是真正的 nil，它包含类型信息
// i._type = *int, i.data = nil
```

**正确判断**：
```go
if i == nil || reflect.ValueOf(i).IsNil() {
    // 真正为 nil
}
```

---

### Q19: 类型断言和类型转换的区别？

```go
// 类型断言（接口 → 具体类型）
var i interface{} = "hello"
s := i.(string)  // 断言 i 是 string

// 安全断言
s, ok := i.(string)
if !ok {
    // 不是 string
}

// 类型转换（兼容类型之间）
var x int32 = 10
y := int64(x)  // 转换
```

---

## 6. 性能优化

### Q20: 字符串拼接哪种方式最快？

**性能排序**（从快到慢）：
1. `strings.Builder`（推荐）
2. `bytes.Buffer`
3. `[]byte` + `append`
4. `+` 拼接（最慢）

```go
// 推荐
var builder strings.Builder
builder.Grow(100)  // 预分配
for i := 0; i < 10; i++ {
    builder.WriteString("hello")
}
result := builder.String()
```

---

### Q21: 如何使用 pprof 分析性能？

```go
import _ "net/http/pprof"

func main() {
    go func() {
        http.ListenAndServe("localhost:6060", nil)
    }()
    // 你的应用
}
```

访问：
```bash
# CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# 内存 profile
go tool pprof http://localhost:6060/debug/pprof/heap
```

---

## 7. Web 开发

### Q22: Gin 的中间件原理？

**责任链模式**：
```go
func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 前置处理
        start := time.Now()
        
        c.Next()  // 执行下一个中间件/handler
        
        // 后置处理
        latency := time.Since(start)
        fmt.Println("Latency:", latency)
    }
}

// c.Abort() 可以中断后续执行
```

---

### Q23: GORM 的 N+1 查询问题？

```go
// ❌ N+1 查询
var users []User
db.Find(&users)
for _, user := range users {
    db.Model(&user).Association("Orders").Find(&user.Orders)
    // 每个 user 都查询一次，总共 N+1 次
}

// ✅ Preload 预加载
var users []User
db.Preload("Orders").Find(&users)
// 只有 2 次查询
```

---

## 8. 编码实践

### Q24: Context 的作用？

1. **取消信号**：通知 goroutine 停止
2. **超时控制**：自动取消超时操作
3. **传递请求范围数据**：如 trace ID、user ID

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

select {
case <-time.After(10 * time.Second):
    fmt.Println("work done")
case <-ctx.Done():
    fmt.Println("timeout:", ctx.Err())
}
```

---

### Q25: 如何实现单例模式？

```go
type Singleton struct{}

var (
    instance *Singleton
    once     sync.Once
)

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

---

## 实战编码题

### 题目 1：实现一个并发安全的缓存

```go
type Cache struct {
    mu   sync.RWMutex
    data map[string]interface{}
}

func NewCache() *Cache {
    return &Cache{
        data: make(map[string]interface{}),
    }
}

func (c *Cache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    val, ok := c.data[key]
    return val, ok
}

func (c *Cache) Set(key string, value interface{}) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value
}
```

---

### 题目 2：实现一个 Worker Pool

```go
func workerPool(tasks []func(), numWorkers int) {
    jobs := make(chan func(), len(tasks))
    
    // 启动 workers
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                job()
            }
        }()
    }
    
    // 发送任务
    for _, task := range tasks {
        jobs <- task
    }
    close(jobs)
    
    wg.Wait()
}
```

---

### 题目 3：交替打印奇偶数

```go
func printOddEven() {
    odd := make(chan int)
    even := make(chan int)
    done := make(chan bool)
    
    go func() {
        for i := 1; i <= 10; i += 2 {
            <-odd
            fmt.Println(i)
            even <- 1
        }
    }()
    
    go func() {
        for i := 2; i <= 10; i += 2 {
            <-even
            fmt.Println(i)
            if i < 10 {
                odd <- 1
            } else {
                done <- true
            }
        }
    }()
    
    odd <- 1
    <-done
}
```

---

## 参考资源

- [Go 面试题汇总](https://github.com/lifei6671/interview-go)
- [Go 高级编程](https://chai2010.cn/advanced-go-programming-book/)
- [Go 语言设计与实现](https://draveness.me/golang/)
