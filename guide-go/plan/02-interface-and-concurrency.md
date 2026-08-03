# Go Interface 与并发编程指南

## 目录
- [1. Interface 接口](#1-interface-接口)
- [2. Goroutine 协程](#2-goroutine-协程)
- [3. Channel 通道](#3-channel-通道)
- [4. 并发控制](#4-并发控制)
- [5. Context 上下文](#5-context-上下文)
- [6. 实战案例](#6-实战案例)

---

## 1. Interface 接口

### 什么是 Interface？

Go 的接口是**隐式实现**的（duck typing）：只要类型实现了接口的所有方法，就自动满足该接口。

```go
// 定义接口
type Writer interface {
    Write([]byte) (int, error)
}

// 任何有 Write 方法的类型都实现了 Writer 接口
type FileWriter struct {
    path string
}

func (f *FileWriter) Write(data []byte) (int, error) {
    // 实现写入逻辑
    return len(data), nil
}

// 无需显式声明，FileWriter 已经实现了 Writer
var w Writer = &FileWriter{path: "/tmp/file"}
```

### 空接口

```go
// Go 1.18 之前
var x interface{}
x = 42
x = "hello"
x = []int{1, 2, 3}

// Go 1.18+ 推荐
var y any
y = 42
y = "hello"
```

### 类型断言

```go
// 单返回值（不安全）
var i interface{} = "hello"
s := i.(string)  // 成功
n := i.(int)     // panic!

// 双返回值（安全）
s, ok := i.(string)
if ok {
    fmt.Println(s)
}

n, ok := i.(int)
if !ok {
    fmt.Println("not an int")
}
```

### Type Switch

```go
func describe(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Printf("整数: %d\n", v)
    case string:
        fmt.Printf("字符串: %s\n", v)
    case bool:
        fmt.Printf("布尔: %t\n", v)
    default:
        fmt.Printf("未知类型: %T\n", v)
    }
}
```

### 接口组合

```go
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

// 组合接口
type ReadWriter interface {
    Reader
    Writer
}
```

### 常用标准库接口

```go
// io.Reader - 读取数据
type Reader interface {
    Read(p []byte) (n int, err error)
}

// io.Writer - 写入数据
type Writer interface {
    Write(p []byte) (n int, err error)
}

// fmt.Stringer - 自定义字符串表示
type Stringer interface {
    String() string
}

// 示例
type Point struct {
    X, Y int
}

func (p Point) String() string {
    return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

p := Point{3, 4}
fmt.Println(p)  // 输出: (3, 4)
```

---

## 2. Goroutine 协程

### 基础用法

```go
// 启动一个 goroutine
go func() {
    fmt.Println("Hello from goroutine")
}()

// 带参数
go func(msg string) {
    fmt.Println(msg)
}("Hello")

// 调用函数
func sayHello() {
    fmt.Println("Hello")
}
go sayHello()
```

### Goroutine 特点

- **轻量**：初始栈 2KB，可动态增长
- **高效**：上下文切换成本极低
- **大量并发**：可轻松创建上万个 goroutine

```go
// 创建 10000 个 goroutine
for i := 0; i < 10000; i++ {
    go func(n int) {
        time.Sleep(time.Second)
        fmt.Println(n)
    }(i)
}
```

### 注意事项

```go
// ❌ 错误：循环变量捕获问题
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i)  // 可能全输出 5
    }()
}

// ✅ 正确：传参或创建局部变量
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}

// 或
for i := 0; i < 5; i++ {
    i := i  // 创建新变量
    go func() {
        fmt.Println(i)
    }()
}
```

---

## 3. Channel 通道

### 基础操作

```go
// 创建 channel
ch := make(chan int)          // 无缓冲
ch := make(chan int, 10)      // 带缓冲（容量 10）

// 发送数据
ch <- 42

// 接收数据
value := <-ch

// 关闭 channel
close(ch)
```

### 无缓冲 vs 有缓冲

```go
// 无缓冲：同步，发送方会阻塞直到接收方接收
ch := make(chan int)
go func() {
    ch <- 42  // 阻塞，直到有人接收
}()
value := <-ch  // 接收

// 有缓冲：异步，缓冲区未满时不阻塞
ch := make(chan int, 2)
ch <- 1  // 不阻塞
ch <- 2  // 不阻塞
ch <- 3  // 阻塞，缓冲区已满
```

### 遍历 Channel

```go
ch := make(chan int, 3)
ch <- 1
ch <- 2
ch <- 3
close(ch)  // 必须关闭，否则 range 会死锁

for value := range ch {
    fmt.Println(value)
}
```

### Select 多路复用

```go
ch1 := make(chan string)
ch2 := make(chan string)

go func() {
    time.Sleep(1 * time.Second)
    ch1 <- "from ch1"
}()

go func() {
    time.Sleep(2 * time.Second)
    ch2 <- "from ch2"
}()

// select 会等待第一个就绪的 case
select {
case msg1 := <-ch1:
    fmt.Println(msg1)
case msg2 := <-ch2:
    fmt.Println(msg2)
case <-time.After(3 * time.Second):
    fmt.Println("timeout")
}
```

### 关闭 Channel 的语义

```go
ch := make(chan int, 2)
ch <- 1
ch <- 2
close(ch)

// 关闭后仍可读取已有数据
fmt.Println(<-ch)  // 1
fmt.Println(<-ch)  // 2
fmt.Println(<-ch)  // 0（零值），不会阻塞

// 检查 channel 是否关闭
value, ok := <-ch
if !ok {
    fmt.Println("channel closed")
}
```

**注意**：
- 向已关闭的 channel 发送数据会 panic
- 重复关闭 channel 会 panic
- 只有发送方才应该关闭 channel

---

## 4. 并发控制

### sync.WaitGroup

等待一组 goroutine 完成：

```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)  // 计数器 +1
    go func(n int) {
        defer wg.Done()  // 完成时计数器 -1
        fmt.Println(n)
    }(i)
}

wg.Wait()  // 阻塞，直到计数器归零
fmt.Println("All done")
```

### sync.Mutex 互斥锁

保护共享资源：

```go
type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *Counter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}
```

### sync.RWMutex 读写锁

读多写少场景：

```go
type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func (c *Cache) Get(key string) string {
    c.mu.RLock()         // 读锁
    defer c.mu.RUnlock()
    return c.data[key]
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()          // 写锁
    defer c.mu.Unlock()
    c.data[key] = value
}
```

### sync.Once 单次执行

```go
var once sync.Once
var config Config

func getConfig() Config {
    once.Do(func() {
        // 只执行一次，线程安全
        config = loadConfig()
    })
    return config
}
```

---

## 5. Context 上下文

### 为什么需要 Context？

- 传递请求范围的数据
- 控制超时和取消
- 跨 API 边界传递截止时间

### 创建 Context

```go
// 1. 根 context（不应被取消）
ctx := context.Background()
ctx := context.TODO()  // 不确定用哪个时用

// 2. 带取消功能
ctx, cancel := context.WithCancel(ctx)
defer cancel()

// 3. 带超时
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

// 4. 带截止时间
deadline := time.Now().Add(10 * time.Second)
ctx, cancel := context.WithDeadline(ctx, deadline)
defer cancel()

// 5. 带值（慎用，仅用于请求范围数据）
ctx := context.WithValue(ctx, "userID", 123)
```

### 使用 Context

```go
func doWork(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            // context 被取消或超时
            return ctx.Err()
        default:
            // 执行工作
            time.Sleep(100 * time.Millisecond)
        }
    }
}

// 调用
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()

if err := doWork(ctx); err != nil {
    fmt.Println("Error:", err)
}
```

### Context 传递取消信号

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    
    go worker(ctx, "Worker 1")
    go worker(ctx, "Worker 2")
    
    time.Sleep(2 * time.Second)
    cancel()  // 取消所有 worker
    time.Sleep(1 * time.Second)
}

func worker(ctx context.Context, name string) {
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("%s stopped\n", name)
            return
        default:
            fmt.Printf("%s working...\n", name)
            time.Sleep(500 * time.Millisecond)
        }
    }
}
```

---

## 6. 实战案例

### 案例 1：并发抓取 URL（限制并发数）

```go
package main

import (
    "context"
    "fmt"
    "io"
    "net/http"
    "sync"
    "time"
)

func fetchURL(ctx context.Context, url string) (string, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return "", err
    }
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }
    
    return string(body), nil
}

func fetchAll(urls []string, maxConcurrency int, timeout time.Duration) map[string]string {
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()
    
    // 限制并发数
    sem := make(chan struct{}, maxConcurrency)
    results := make(map[string]string)
    var mu sync.Mutex
    var wg sync.WaitGroup
    
    for _, url := range urls {
        wg.Add(1)
        go func(url string) {
            defer wg.Done()
            
            // 获取信号量
            sem <- struct{}{}
            defer func() { <-sem }()
            
            body, err := fetchURL(ctx, url)
            
            mu.Lock()
            if err != nil {
                results[url] = fmt.Sprintf("Error: %v", err)
            } else {
                results[url] = body[:min(100, len(body))]  // 只取前 100 字符
            }
            mu.Unlock()
        }(url)
    }
    
    wg.Wait()
    return results
}

func main() {
    urls := []string{
        "https://www.google.com",
        "https://www.github.com",
        "https://www.stackoverflow.com",
    }
    
    results := fetchAll(urls, 3, 5*time.Second)
    for url, result := range results {
        fmt.Printf("%s: %s\n", url, result)
    }
}
```

### 案例 2：生产者-消费者模式

```go
package main

import (
    "fmt"
    "math/rand"
    "sync"
    "time"
)

// 生产者
func producer(id int, jobs chan<- int, wg *sync.WaitGroup) {
    defer wg.Done()
    for i := 0; i < 5; i++ {
        job := rand.Intn(100)
        fmt.Printf("Producer %d: 生产 job %d\n", id, job)
        jobs <- job
        time.Sleep(time.Millisecond * 500)
    }
}

// 消费者
func consumer(id int, jobs <-chan int, wg *sync.WaitGroup) {
    defer wg.Done()
    for job := range jobs {
        fmt.Printf("Consumer %d: 处理 job %d\n", id, job)
        time.Sleep(time.Millisecond * 1000)
    }
}

func main() {
    jobs := make(chan int, 10)
    var producerWg, consumerWg sync.WaitGroup
    
    // 启动 2 个生产者
    for i := 1; i <= 2; i++ {
        producerWg.Add(1)
        go producer(i, jobs, &producerWg)
    }
    
    // 启动 3 个消费者
    for i := 1; i <= 3; i++ {
        consumerWg.Add(1)
        go consumer(i, jobs, &consumerWg)
    }
    
    // 等待生产者完成
    producerWg.Wait()
    close(jobs)  // 关闭 channel，消费者会自动退出
    
    // 等待消费者完成
    consumerWg.Wait()
    fmt.Println("All done")
}
```

### 案例 3：超时控制的 HTTP 请求

```go
package main

import (
    "context"
    "fmt"
    "net/http"
    "time"
)

func fetchWithTimeout(url string, timeout time.Duration) error {
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()
    
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return err
    }
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    fmt.Printf("Status: %s\n", resp.Status)
    return nil
}

func main() {
    err := fetchWithTimeout("https://www.google.com", 2*time.Second)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
    }
}
```

---

## 最佳实践

### ✅ 推荐

1. **总是传递 context**：尤其是在 Web 服务、数据库查询、RPC 调用中
2. **使用 defer 关闭资源**：`defer cancel()`、`defer wg.Done()`
3. **限制并发数**：用 channel 或 semaphore 控制，避免资源耗尽
4. **检查 context.Done()**：在长时间运行的循环中定期检查
5. **只在需要时用锁**：优先用 channel 通信，避免共享内存

### ❌ 避免

1. **不要在循环中创建大量 goroutine**：用 worker pool 模式
2. **不要忽略 goroutine 泄漏**：确保所有 goroutine 都能退出
3. **不要滥用空接口**：能用泛型（Go 1.18+）就用泛型
4. **不要在 select 中遗漏 default**：可能导致死锁
5. **不要用 context 传递业务参数**：只用于传递请求范围数据

---

## 参考资源

- [Go Blog: Concurrency](https://go.dev/blog/pipelines)
- [Effective Go: Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Go Context](https://pkg.go.dev/context)
- [Go Sync Package](https://pkg.go.dev/sync)
