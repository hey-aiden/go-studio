# Go 性能优化指南

## 目录
- [1. pprof 性能分析](#1-pprof-性能分析)
- [2. CPU 性能优化](#2-cpu-性能优化)
- [3. 内存优化](#3-内存优化)
- [4. 并发优化](#4-并发优化)
- [5. I/O 优化](#5-io-优化)
- [6. 常见性能陷阱](#6-常见性能陷阱)

---

## 1. pprof 性能分析

### 集成 pprof

```go
import (
    _ "net/http/pprof"
    "net/http"
)

func main() {
    // 启动 pprof 服务器
    go func() {
        http.ListenAndServe("localhost:6060", nil)
    }()
    
    // 你的应用代码
    // ...
}
```

### 访问 pprof

```bash
# Web 界面
open http://localhost:6060/debug/pprof/

# CPU Profile（采样 30 秒）
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# 内存 Profile
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutine Profile
go tool pprof http://localhost:6060/debug/pprof/goroutine

# 互斥锁 Profile
go tool pprof http://localhost:6060/debug/pprof/mutex
```

### 分析 Profile

```bash
# 进入交互模式
go tool pprof cpu.prof

# 常用命令
(pprof) top           # 显示前 10 个耗时函数
(pprof) top20         # 显示前 20 个
(pprof) list funcName # 查看函数详细信息
(pprof) web           # 生成调用图（需要 graphviz）
(pprof) pdf           # 生成 PDF 报告
```

### 在测试中使用 pprof

```go
func TestPerformance(t *testing.T) {
    // CPU Profile
    f, _ := os.Create("cpu.prof")
    pprof.StartCPUProfile(f)
    defer pprof.StopCPUProfile()
    
    // 运行测试代码
    heavyFunction()
}

func BenchmarkWithProfile(b *testing.B) {
    for i := 0; i < b.N; i++ {
        expensiveOperation()
    }
}
```

运行：
```bash
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
```

---

## 2. CPU 性能优化

### 减少不必要的计算

```go
// ❌ 每次调用都计算
func process(data []int) {
    for _, v := range data {
        result := expensiveCalculation(v)
        use(result)
    }
}

// ✅ 缓存计算结果
var cache = make(map[int]int)
var mu sync.RWMutex

func processOptimized(data []int) {
    for _, v := range data {
        mu.RLock()
        result, ok := cache[v]
        mu.RUnlock()
        
        if !ok {
            result = expensiveCalculation(v)
            mu.Lock()
            cache[v] = result
            mu.Unlock()
        }
        use(result)
    }
}
```

### 避免反射

```go
// ❌ 使用反射（慢）
func sum(data interface{}) int {
    v := reflect.ValueOf(data)
    sum := 0
    for i := 0; i < v.Len(); i++ {
        sum += int(v.Index(i).Int())
    }
    return sum
}

// ✅ 使用泛型（Go 1.18+）
func sumGeneric[T ~int | ~int64](data []T) T {
    var sum T
    for _, v := range data {
        sum += v
    }
    return sum
}
```

### 字符串拼接优化

```go
// ❌ 循环中 + 拼接（产生大量临时字符串）
func concat(strs []string) string {
    result := ""
    for _, s := range strs {
        result += s  // 每次都重新分配内存
    }
    return result
}

// ✅ 使用 strings.Builder
func concatOptimized(strs []string) string {
    var builder strings.Builder
    builder.Grow(estimatedSize)  // 预分配
    for _, s := range strs {
        builder.WriteString(s)
    }
    return builder.String()
}

// ✅ 使用 bytes.Buffer
func concatBytes(strs []string) string {
    var buf bytes.Buffer
    for _, s := range strs {
        buf.WriteString(s)
    }
    return buf.String()
}
```

---

## 3. 内存优化

### 预分配 Slice

```go
// ❌ 动态增长
func process(n int) []int {
    var result []int
    for i := 0; i < n; i++ {
        result = append(result, i)  // 多次重新分配
    }
    return result
}

// ✅ 预分配容量
func processOptimized(n int) []int {
    result := make([]int, 0, n)
    for i := 0; i < n; i++ {
        result = append(result, i)  // 无需重新分配
    }
    return result
}
```

### 使用 sync.Pool 复用对象

```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func processWithPool(data []byte) string {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufferPool.Put(buf)
    }()
    
    buf.Write(data)
    // 处理...
    return buf.String()
}
```

### 避免不必要的内存复制

```go
// ❌ 值传递大结构体
func process(data BigStruct) {
    // data 被完整复制
}

// ✅ 指针传递
func processOptimized(data *BigStruct) {
    // 只复制指针（8 字节）
}

// ❌ 返回大数组
func getData() [1000000]int {
    var data [1000000]int
    // ...
    return data  // 复制 1M 个 int
}

// ✅ 返回切片
func getDataOptimized() []int {
    data := make([]int, 1000000)
    // ...
    return data  // 只复制 slice header
}
```

### 减少指针使用（提升 GC 效率）

```go
// ❌ 大量指针（GC 扫描慢）
type Node struct {
    Value *int
    Next  *Node
}

// ✅ 值类型（小对象）
type Node struct {
    Value int
    Next  *Node  // 仅必要的指针
}
```

---

## 4. 并发优化

### 使用 Worker Pool

```go
// ❌ 无限制并发
for _, task := range tasks {
    go processTask(task)  // 可能创建成千上万 goroutine
}

// ✅ Worker Pool 限制并发
func workerPool(tasks []Task, numWorkers int) {
    jobs := make(chan Task, len(tasks))
    results := make(chan Result, len(tasks))
    
    // 启动固定数量的 worker
    for w := 0; w < numWorkers; w++ {
        go worker(jobs, results)
    }
    
    // 发送任务
    for _, task := range tasks {
        jobs <- task
    }
    close(jobs)
    
    // 收集结果
    for range tasks {
        <-results
    }
}

func worker(jobs <-chan Task, results chan<- Result) {
    for task := range jobs {
        results <- processTask(task)
    }
}
```

### 使用 errgroup

```go
import "golang.org/x/sync/errgroup"

func processParallel(tasks []Task) error {
    g, ctx := errgroup.WithContext(context.Background())
    
    // 限制并发数
    g.SetLimit(10)
    
    for _, task := range tasks {
        task := task  // 捕获循环变量
        g.Go(func() error {
            return processTask(ctx, task)
        })
    }
    
    return g.Wait()
}
```

### 减少锁竞争

```go
// ❌ 粗粒度锁
type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Inc() {
    c.mu.Lock()
    c.value++
    c.mu.Unlock()
}

// ✅ 使用原子操作
type Counter struct {
    value atomic.Int64
}

func (c *Counter) Inc() {
    c.value.Add(1)
}

// ✅ 分片锁（减少竞争）
type ShardedMap struct {
    shards [16]struct {
        sync.RWMutex
        m map[string]string
    }
}

func (sm *ShardedMap) Get(key string) string {
    shard := &sm.shards[hash(key)%16]
    shard.RLock()
    defer shard.RUnlock()
    return shard.m[key]
}
```

---

## 5. I/O 优化

### 使用缓冲 I/O

```go
// ❌ 无缓冲读取
func readFile(path string) ([]string, error) {
    file, _ := os.Open(path)
    defer file.Close()
    
    var lines []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }
    return lines, scanner.Err()
}

// ✅ 已经使用 bufio，这是推荐方式
```

### 批量数据库操作

```go
// ❌ 逐条插入
for _, user := range users {
    db.Create(&user)  // N 次数据库调用
}

// ✅ 批量插入
db.CreateInBatches(users, 100)  // 分批，每批 100 条
```

### HTTP 连接复用

```go
// ✅ 复用连接
var httpClient = &http.Client{
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
    Timeout: 10 * time.Second,
}

func makeRequest(url string) (*http.Response, error) {
    return httpClient.Get(url)
}
```

---

## 6. 常见性能陷阱

### 1. 循环中的 defer

```go
// ❌ defer 在函数结束时才执行，会累积
func processFiles(paths []string) error {
    for _, path := range paths {
        file, _ := os.Open(path)
        defer file.Close()  // 所有文件都打开直到函数结束
        process(file)
    }
    return nil
}

// ✅ 使用匿名函数立即关闭
func processFilesOptimized(paths []string) error {
    for _, path := range paths {
        func() {
            file, _ := os.Open(path)
            defer file.Close()
            process(file)
        }()
    }
    return nil
}
```

### 2. 不必要的类型转换

```go
// ❌ 重复转换
func process(data []byte) {
    s := string(data)
    if strings.Contains(s, "keyword") {
        // ...
    }
    if strings.HasPrefix(s, "prefix") {
        // ...
    }
}

// ✅ 转换一次
func processOptimized(data []byte) {
    s := string(data)
    if strings.Contains(s, "keyword") {
        // ...
    }
    if strings.HasPrefix(s, "prefix") {
        // ...
    }
}

// 更好：使用 bytes 包避免转换
func processBetter(data []byte) {
    if bytes.Contains(data, []byte("keyword")) {
        // ...
    }
    if bytes.HasPrefix(data, []byte("prefix")) {
        // ...
    }
}
```

### 3. Map 的并发安全

```go
// ❌ 普通 map 不是并发安全的
var cache = make(map[string]string)

func get(key string) string {
    return cache[key]  // 并发读写会 panic
}

// ✅ 使用 sync.Map
var cache sync.Map

func getOptimized(key string) string {
    value, _ := cache.Load(key)
    return value.(string)
}

// ✅ 或使用互斥锁
var (
    cache = make(map[string]string)
    mu    sync.RWMutex
)

func getSafe(key string) string {
    mu.RLock()
    defer mu.RUnlock()
    return cache[key]
}
```

### 4. 时间操作

```go
// ❌ 反复调用 time.Now()
func trackDuration() {
    start := time.Now()
    // do something
    duration1 := time.Since(start)
    // do more
    duration2 := time.Now().Sub(start)  // 重复计算
}

// ✅ 只调用一次
func trackDurationOptimized() {
    start := time.Now()
    // do something
    duration := time.Since(start)
}
```

---

## 性能优化清单

### 优化前

- [ ] 使用 pprof 找到瓶颈
- [ ] 编写基准测试确认问题
- [ ] 设定优化目标（如"减少 50% CPU 使用"）

### 优化原则

- [ ] 先保证正确性，再考虑性能
- [ ] 优化最热的代码路径（80/20 原则）
- [ ] 每次只优化一个地方
- [ ] 用基准测试验证优化效果

### 常见优化点

- [ ] 预分配 slice 和 map 容量
- [ ] 使用 sync.Pool 复用对象
- [ ] 减少不必要的内存分配
- [ ] 避免反射和类型转换
- [ ] 使用并发优化 I/O 密集型任务
- [ ] 批量处理数据库操作
- [ ] 使用缓存减少重复计算

---

## 参考资源

- [Go Blog: Profiling Go Programs](https://go.dev/blog/pprof)
- [Effective Go: Performance](https://go.dev/doc/effective_go)
- [Go Performance Tips](https://github.com/dgryski/go-perfbook)
