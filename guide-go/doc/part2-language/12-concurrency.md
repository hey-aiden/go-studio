# 并发编程：goroutine、channel、sync

> 📖 Go 的并发模型是它最大的特色。goroutine（轻量协程）、channel（通信管道）、select（多路复用）三位一体。**不要通过共享内存来通信，而要通过通信来共享内存。**

### 12.1 goroutine — 启动一个并发任务

```go
// 在函数调用前加 go 关键字
go doSomething()         // 在新的 goroutine 中异步运行

// 匿名函数
go func() {
    fmt.Println("running in background")
}()

// ⚠️ 闭包捕获循环变量（Go 1.22 之前需要小心）
for _, item := range items {
    // ❌ Go 1.21 及之前：item 被所有 goroutine 共享（经典的循环变量捕获 bug）
    go func() { process(item) }()

    // ✅ 正确方式：作为参数传入
    go func(item Item) { process(item) }(item)
}
// Go 1.22+ 修复了循环变量语义，直接捕获也可以
```

> `go` 启动的不是操作系统线程——是 goroutine。一个 goroutine 初始栈只有 **2KB**（线程通常是 1-8MB）。一台机器跑几万到几十万个 goroutine 是正常的。

#### goroutine 不是线程

| | goroutine | OS Thread |
|------|-----------|-----------|
| 栈大小 | 初始 2KB，动态增长 | 固定 1-8MB |
| 切换成本 | ~几百 ns（用户态） | ~几 μs（内核态） |
| 调度 | Go 运行时调度（M:N 模型） | OS 内核调度 |
| 数量 | 几万 ~ 几十万 | 几十 ~ 几百 |

---

### 12.2 channel — goroutine 之间的通信管道

```go
// 创建 channel
ch := make(chan int)          // 无缓冲 channel
ch := make(chan int, 10)      // 有缓冲 channel，容量 10

// 发送和接收
ch <- 42                      // 发送
v := <-ch                     // 接收
v, ok := <-ch                 // 接收 + 检查是否已关闭

// 关闭 channel（发送方关闭）
close(ch)

// 遍历 channel（直到关闭）
for v := range ch {
    fmt.Println(v)
}
```

#### 无缓冲 vs 有缓冲

```go
// 无缓冲 channel：发送方阻塞直到接收方取走
ch := make(chan int)
go func() { ch <- 1 }()     // 需要另一个 goroutine 在接收
<-ch                         // 阻塞直到有数据

// 有缓冲 channel：缓冲区没满就不阻塞
ch := make(chan int, 3)
ch <- 1                       // 不阻塞
ch <- 2                       // 不阻塞
ch <- 3                       // 不阻塞
// ch <- 4                    // 阻塞！缓冲区满了
```

| | 无缓冲 | 有缓冲 |
|------|--------|--------|
| 容量 | 0 | N |
| 发送阻塞条件 | 没有接收者 | 缓冲区满 |
| 接收阻塞条件 | 没有发送者 | 缓冲区空 |
| 使用场景 | 同步信号、交接所有权 | 削峰填谷、限流 |

#### ⚠️ channel 关闭规则

```go
// ✅ 只有发送方应该关闭 channel
close(ch)

// ✅ 接收方可以用 ok 检查
v, ok := <-ch
if !ok {
    fmt.Println("channel closed")
}

// ❌ 向已关闭的 channel 发送 → panic
close(ch)
ch <- 1   // panic: send on closed channel

// ✅ 关闭已关闭的 channel → panic
close(ch)
close(ch) // panic: close of closed channel

// ✅ 从已关闭的 channel 接收 → 返回零值，不阻塞
close(ch)
v := <-ch   // 返回 int 的零值 0
```

> **channel 关闭口诀**：发送方关闭，接收方检查。不要从接收方关闭 channel。

---

### 12.3 select — 多路复用

```go
// 同时等待多个 channel
select {
case msg := <-ch1:
    fmt.Println("from ch1:", msg)
case msg := <-ch2:
    fmt.Println("from ch2:", msg)
case ch3 <- val:
    fmt.Println("sent to ch3")
case <-time.After(1 * time.Second):
    fmt.Println("timeout!")
default:
    fmt.Println("nothing ready")
}
```

select 的行为：
- **随机选择**一个就绪的 case（防止某条路径饿死）
- 如果都阻塞 + 有 `default` → 走 default（非阻塞操作）
- 如果都阻塞 + 无 `default` → 阻塞等待
- 如果多个 case 同时就绪 → **随机选一个**

#### select 常见模式

```go
// ① 超时控制
select {
case result := <-ch:
    fmt.Println(result)
case <-time.After(3 * time.Second):
    fmt.Println("timeout")
}

// ② 非阻塞发送/接收
select {
case ch <- val:
    fmt.Println("sent")
default:
    fmt.Println("channel full, dropped")
}

// ③ 监听 context 取消
select {
case <-ctx.Done():
    return ctx.Err()
case result := <-ch:
    return process(result)
}
```

---

### 12.4 sync 包 — 同步原语

channel 不是银弹。有些场景用传统的锁更合适：

#### `sync.WaitGroup` — 等待一组 goroutine 完成

```go
var wg sync.WaitGroup

for i := 0; i < 10; i++ {
    wg.Add(1)                    // 计数器 +1
    go func(id int) {
        defer wg.Done()          // 完成时 -1
        fmt.Println("worker", id)
    }(i)
}

wg.Wait()                        // 等待所有 Done
fmt.Println("all done")
```

```python
# PY:   asyncio.gather(*tasks)
# JS:   Promise.all(tasks)
# Go:   sync.WaitGroup
```

#### `sync.Mutex` — 互斥锁

```go
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.count
}
```

#### `sync.RWMutex` — 读写锁

```go
type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func (c *Cache) Get(key string) string {
    c.mu.RLock()               // 读锁：允许多个 goroutine 同时读
    defer c.mu.RUnlock()
    return c.data[key]
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()                // 写锁：独占
    defer c.mu.Unlock()
    c.data[key] = value
}
```

#### `sync.Once` — 只执行一次（单例模式）

```go
var (
    once   sync.Once
    config *Config
)

func GetConfig() *Config {
    once.Do(func() {
        config = loadConfig()    // 只执行一次，线程安全
    })
    return config
}
```

---

### 12.5 `context.Context` — 传递取消信号和超时

`context` 是 Go 并发编程的基础设施，几乎所有涉及网络的库都用它：

```go
// 创建 context
ctx := context.Background()           // 根 context
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)  // 5 秒超时
defer cancel()                         // ⚠️ 一定要 defer cancel()，否则泄漏

// 传递 context 给下游
resp, err := http.NewRequestWithContext(ctx, "GET", url, nil)

// 检查 context 是否已取消
select {
case <-ctx.Done():
    return ctx.Err()                   // context.Canceled 或 context.DeadlineExceeded
default:
    // 继续工作
}
```

#### context 使用规则

```go
// ✅ 1. context 作为函数的第一个参数
func GetUser(ctx context.Context, id int) (*User, error)

// ✅ 2. 不要存到 struct 里（http.Request 除外）
type Service struct {
    ctx context.Context    // ❌ 不要这样
}

// ✅ 3. ctx 不传 nil — 不确定用什么就用 context.TODO()
func Process() {
    ctx := context.TODO()   // 先占位，后续再补充
}

// ✅ 4. defer cancel() — 资源不会泄漏
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

---

### 12.6 并发模式速览

#### 模式一：Worker Pool（限制并发数）

```go
func workerPool(tasks []Task, concurrency int) []Result {
    tasksCh := make(chan Task, len(tasks))
    resultsCh := make(chan Result, len(tasks))

    // 启动 N 个 worker
    var wg sync.WaitGroup
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for task := range tasksCh {
                resultsCh <- process(task)
            }
        }()
    }

    // 发送任务
    for _, t := range tasks {
        tasksCh <- t
    }
    close(tasksCh)

    // 等待完成
    wg.Wait()
    close(resultsCh)

    // 收集结果
    var results []Result
    for r := range resultsCh {
        results = append(results, r)
    }
    return results
}
```

#### 模式二：Pipeline（流水线）

```go
func pipeline(input []int) []int {
    // 阶段 1：生成数字
    gen := func(nums ...int) <-chan int {
        out := make(chan int)
        go func() {
            for _, n := range nums {
                out <- n
            }
            close(out)
        }()
        return out
    }

    // 阶段 2：平方
    sq := func(in <-chan int) <-chan int {
        out := make(chan int)
        go func() {
            for n := range in {
                out <- n * n
            }
            close(out)
        }()
        return out
    }

    // 串联
    c := gen(2, 3, 4)
    out := sq(c)

    var result []int
    for n := range out {
        result = append(result, n)
    }
    return result // [4, 9, 16]
}
```

#### 模式三：Fan-out / Fan-in

```go
// Fan-out: 一个输入 → 多个 worker
// Fan-in:  多个 worker → 一个输出
func fanIn(chs ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    for _, ch := range chs {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v
            }
        }(ch)
    }
    go func() {
        wg.Wait()
        close(out)
    }()
    return out
}
```

---

### 12.7 竞态检测

Go 自带 race detector，开发/测试时必开：

```bash
go test -race ./...           # 测试时检测竞态
go run -race main.go          # 运行时检测
go build -race -o myapp       # 编译带竞态检测的二进制（慢，仅调试用）
```

> ⚠️ race detector 会让程序慢 5-10 倍，只能用于测试/调试。但它是发现并发 bug 最有效的工具——没有之一。

---

### 12.8 channel vs 锁：什么时候用哪个？

| 场景 | 推荐 | 理由 |
|------|------|------|
| goroutine 间传递数据 | channel | 自然的通信语义 |
| 信号通知（事件、超时） | channel | `make(chan struct{})` 信号 channel |
| 保护共享状态（计数器、缓存） | Mutex | 比 channel 更直接 |
| 限流、流量控制 | 有缓冲 channel | 天然的缓冲区 |
| 等待一组任务完成 | WaitGroup | 专门为此设计 |
| 只初始化一次 | Once | 标准模式 |

> "Don't communicate by sharing memory; share memory by communicating."  
> — 不是叫你绝不使用 Mutex，而是优先考虑 channel。锁在合适的场景完全没问题。

---

本节要点：

- `go fn()` 启动 goroutine——轻量、便宜、随便开
- channel 用于 goroutine 间通信：无缓冲 = 同步，有缓冲 = 异步队列
- select 多路复用 channel，配合 timeout / default / context
- `sync.WaitGroup` 等待一组 goroutine，`sync.Mutex` 保护共享状态
- `context.Context` 传递取消和超时
- 开发测试时永远 `go test -race`

---

[← 上一章：错误处理](11-error-handling.md) | [下一章：标准库速览 →](13-standard-library.md)
