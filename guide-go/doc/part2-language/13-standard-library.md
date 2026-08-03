# 标准库速览

> 📖 本章是 Go 标准库的快速索引，帮你知道「什么功能在哪个包里」。不需要通读，当作速查表用。

### 13.1 常用标准库一览

#### 输入输出

| 包 | 主要用途 | 常用函数/类型 |
|----|----------|-------------|
| `fmt` | 格式化输入输出 | `Println`, `Printf`, `Sprintf`, `Scanf`, `Errorf` |
| `io` | 基础 I/O 接口 | `Reader`, `Writer`, `ReadAll`, `Copy`, `Pipe` |
| `os` | 操作系统功能 | `Open`, `Create`, `Remove`, `MkdirAll`, `Getenv`, `Exit` |
| `bufio` | 缓冲 I/O | `NewReader`, `NewWriter`, `NewScanner` |
| `log` | 标准日志 | `Printf`, `Fatalf`, `SetFlags` |
| `log/slog` | 结构化日志（Go 1.21+） | `Info`, `Error`, `With`, `NewJSONHandler` |
| `path/filepath` | 文件路径操作 | `Join`, `Base`, `Dir`, `Ext`, `Walk` |

```go
// fmt — 格式化
fmt.Printf("user=%s age=%d\n", "Alice", 30)       // user=Alice age=30
s := fmt.Sprintf("%s:%d", "localhost", 8080)       // "localhost:8080"
err := fmt.Errorf("user %s: %w", name, originalErr)

// os — 文件和环境变量
f, err := os.Open("config.yaml")
data, _ := os.ReadFile("config.yaml")
home := os.Getenv("HOME")

// io — 万能读取
data, _ := io.ReadAll(f)           // 读全部
io.Copy(dst, src)                  // 流式拷贝
```

#### 字符串处理

| 包 | 主要用途 |
|----|----------|
| `strings` | 字符串操作 |
| `strconv` | 字符串与数字互转 |
| `unicode` | Unicode 字符分类 |
| `regexp` | 正则表达式 |

```go
import "strings"
strings.Contains("hello", "ll")     // true
strings.Split("a,b,c", ",")         // ["a", "b", "c"]
strings.Join([]string{"a","b"}, "-") // "a-b"
strings.TrimSpace(" hi ")           // "hi"
strings.HasPrefix("file.go", "file") // true

import "strconv"
strconv.Itoa(42)                    // "42"
strconv.Atoi("42")                  // 42, nil
strconv.ParseFloat("3.14", 64)      // 3.14, nil
strconv.FormatBool(true)            // "true"
```

#### 编码与序列化

| 包 | 主要用途 |
|----|----------|
| `encoding/json` | JSON 编解码 |
| `encoding/xml` | XML 编解码 |
| `encoding/csv` | CSV 读写 |
| `encoding/base64` | Base64 编解码 |
| `encoding/hex` | 十六进制编解码 |

```go
import "encoding/json"

// 序列化
type User struct {
    Name string `json:"name"`
    Age  int    `json:"age,omitempty"`  // omitempty: 零值时不输出
}
data, _ := json.Marshal(User{Name: "Alice", Age: 30})
// {"name":"Alice","age":30}

// 反序列化
var u User
json.Unmarshal(data, &u)   // ⚠️ 一定是传 &u（指针）

// 流式编解码（大文件/网络流）
dec := json.NewDecoder(r)   // r 是 io.Reader
enc := json.NewEncoder(w)   // w 是 io.Writer
```

> ⚠️ `Unmarshal` 第二个参数必须传指针，否则修改只对副本生效，Unmarshal 得不到数据。

#### 时间

| 包 | 主要用途 |
|----|----------|
| `time` | 时间处理、定时器、Ticker |

```go
import "time"

now := time.Now()                              // 当前时间
t := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

// ⚠️ Go 的时间格式化不用 strftime，用特定的参考时间
// 参考时间 = Mon Jan 2 15:04:05 MST 2006（1 2 3 4 5 6 7）
now.Format("2006-01-02 15:04:05")              // "2024-01-15 12:00:00"
now.Format(time.RFC3339)                       // "2024-01-15T12:00:00Z"

// 解析
t, _ := time.Parse("2006-01-02", "2024-01-15")

// 计时与定时
time.Sleep(1 * time.Second)                    // 休眠
timer := time.NewTimer(5 * time.Second)        // 一次性定时器
ticker := time.NewTicker(1 * time.Second)      // 周期性定时器
<-ticker.C                                     // 每秒触发

// 超时控制（配合 select）
select {
case <-ch:
case <-time.After(3 * time.Second):
    fmt.Println("timeout")
}

// 时间计算
t.Add(24 * time.Hour)                          // 加一天
t.Sub(otherTime)                               // 时间差
```

> ⚠️ Go 的时间格式化字符串不是 `YYYY-MM-DD`，而是 `2006-01-02`——Mon Jan 2 15:04:05 MST 2006 这个参考时间的各部分数字。记住这个魔法日期：**1 2 3 4 5 6 7**（月日时分秒年）。

#### 数学与随机

| 包 | 主要用途 |
|----|----------|
| `math` | 数学函数 |
| `math/rand` | 伪随机数（Go 1.22+ 不需要手动 seed） |
| `crypto/rand` | 加密安全的随机数 |

#### 集合与排序

| 包 | 主要用途 |
|----|----------|
| `sort` | 排序 |
| `container/list` | 双向链表 |
| `container/heap` | 堆 |

```go
import "sort"

// 基本类型排序
nums := []int{3, 1, 4, 1}
sort.Ints(nums)                    // [1, 1, 3, 4]
sort.Strings(strs)                 // 字符串排序
sort.Slice(items, func(i, j int) bool {   // 自定义排序
    return items[i].Name < items[j].Name
})
```

#### 网络与 HTTP

| 包 | 主要用途 |
|----|----------|
| `net` | 网络基础（TCP/UDP） |
| `net/http` | HTTP 客户端和服务端 |
| `net/url` | URL 解析与构造 |
| `net/mail` | 邮件地址解析 |

> HTTP 的详细用法见第 14 章「原生 net/http」。

#### 并发

| 包 | 主要用途 |
|----|----------|
| `sync` | WaitGroup、Mutex、Once、Map |
| `context` | 取消和超时传递 |
| `sync/atomic` | 原子操作 |

> 已详细展开于第 12 章「并发编程」。

#### 测试

| 包 | 主要用途 |
|----|----------|
| `testing` | 单元测试、基准测试 |
| `net/http/httptest` | HTTP 测试服务器和响应记录器 |

#### 其他常用

| 包 | 主要用途 |
|----|----------|
| `errors` | 错误创建与判定 |
| `flag` | 命令行参数解析 |
| `hash` | 哈希函数 |
| `reflect` | 反射（不常用，但有些库需要） |

---

### 13.2 常用代码片段

```go
// 读取整个文件
data, err := os.ReadFile("config.yaml")

// 写入文件
err := os.WriteFile("output.txt", data, 0644)

// 判断文件是否存在
_, err := os.Stat("config.yaml")
if os.IsNotExist(err) { ... }

// 解析命令行参数
var port int
flag.IntVar(&port, "port", 8080, "server port")
flag.Parse()

// 环境变量
dbHost := os.Getenv("DB_HOST")
if dbHost == "" {
    dbHost = "localhost"
}

// JSON 读写
data, _ := json.MarshalIndent(obj, "", "  ")   // 格式化输出
json.NewDecoder(f).Decode(&obj)                 // 从文件读

// 正则
re := regexp.MustCompile(`\d+`)
matches := re.FindAllString("a1 b2 c3", -1)   // ["1", "2", "3"]

// 时间
elapsed := time.Since(start)
```

---

### 13.3 标准库之外：常用第三方库

| 类别 | 推荐 | 说明 |
|------|------|------|
| Web 框架 | `gin-gonic/gin` | 高性能、生态好 |
| ORM | `gorm.io/gorm` | Go 最流行的 ORM |
| 配置 | `spf13/viper` | YAML/ENV/JSON 统一配置 |
| 日志 | `uber-go/zap` | 高性能结构化日志 |
| 验证 | `go-playground/validator` | struct tag 校验（Gin 内置） |
| CLI | `spf13/cobra` | 命令行框架 |
| 测试断言 | `stretchr/testify` | assert / require / mock |
| HTTP 客户端 | `go-resty/resty` | 比 net/http 更易用的 HTTP 客户端 |
| 速率限制 | `golang.org/x/time/rate` | 令牌桶限流 |
| JWT | `golang-jwt/jwt` | JWT 生成和校验 |

---

本节要点：

- `os`, `io`, `fmt`, `strings`, `strconv`, `encoding/json`, `time` 是最常用的 7 个标准库包
- `json.Unmarshal` 第二个参数必须传指针
- Go 时间格式用 `2006-01-02 15:04:05`（魔法日期 1 2 3 4 5 6 7）
- `net/http` 可以写出完整的 HTTP 服务，见第 14 章

---

[← 上一章：并发编程](12-concurrency.md) | [← 返回 Part II 目录](README.md) | [下一章：原生 net/http →](../part3-web/14-net-http.md)
