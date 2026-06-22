# Go 一周学习计划（含 Gin 框架上手）

目标：7 天内掌握 Go 核心语法 + 用 Gin 写出一个带数据库、鉴权、中间件的可运行小项目。

适合人群：有其他语言（Java/Python/JS 等）基础，能独立查文档调试。

---

## Day 1：语法基础与类型系统

**目标**：能读懂 Go 代码，理解与其他语言的差异点。

- 安装 Go（`brew install go`）、配置 `GOPROXY=https://goproxy.cn,direct`
- 包结构：`package main`、`import`、首字母大小写控制可见性
- 变量与常量：`var`、`:=`、`const`、零值（zero value）
- 基本类型：int / float / string / bool / rune / byte
- 复合类型：array、slice、map、struct
- 指针（只有 `&` 和 `*`，没有指针运算）
- 类型转换必须显式：`int(floatVar)`、`string(byteSlice)` 等（仅限兼容类型之间，string→int 需用 `strconv`）

**练习**：把当前 `dataType.go` 扩展一遍，写完 slice 的 append/copy、map 的增删查、struct 的方法接收者（值 vs 指针）。

---

## Day 2：流程控制与函数

**目标**：写出符合 Go 风格的函数。

- `if` 可带初始化语句、`switch` 不需要 break、`for` 是唯一循环关键字
- 多返回值、命名返回值、`defer` 执行时机
- 错误处理惯例：`if err != nil { return err }`，不要用 panic 当异常
- 闭包、可变参数 `...`
- `iota` 枚举写法

**练习**：写一个文件读取函数，返回 `([]string, error)`，用 `defer file.Close()`。

---

## Day 3：interface、并发、context

**目标**：搞懂 Go 最有特色的三块。

- interface 是隐式实现的（duck typing），空接口 `interface{}` / `any`
- 类型断言 `v, ok := x.(T)`、type switch
- goroutine：`go func()`，启动成本极低
- channel：无缓冲 vs 有缓冲、`select`、关闭 channel 的语义
- `sync.WaitGroup`、`sync.Mutex`
- `context.Context`：传递取消信号和超时，几乎所有库都用它

**练习**：写一个并发抓取多个 URL 的程序，限制并发数为 3，使用 context 设置 5 秒超时。

---

## Day 4：标准库 + 模块管理

**目标**：能用 Go 写一个原生 HTTP 服务，理解依赖管理。

- `go mod init`、`go mod tidy`、`go.sum` 的作用
- `fmt`、`strings`、`strconv`、`encoding/json`
- `net/http`：原生写一个 HTTP server 和 client
- `os`、`io`、`bufio` 文件读写
- `time` 时间处理与定时器
- 测试：`testing` 包、`go test ./...`、表驱动测试

**练习**：用 `net/http` 写一个 `/users` 接口，返回 JSON。先不用框架，理解原生 handler 的样子。

---

## Day 5：Gin 框架入门

**目标**：把 Day 4 的接口用 Gin 重写，体会框架的价值。

- `go get github.com/gin-gonic/gin`
- 路由：`r.GET/POST/PUT/DELETE`、路由组 `r.Group("/api/v1")`
- 参数绑定：`c.Param`（路径）、`c.Query`（URL）、`c.ShouldBindJSON`（body）
- 校验标签：`binding:"required,email"`
- 响应：`c.JSON`、`c.AbortWithStatusJSON`
- 中间件机制：自定义 logger、recover、CORS

**练习**：实现一个 User 资源的完整 CRUD，先用内存 map 存数据。

---

## Day 6：GORM + 配置 + 日志

**目标**：把项目接到真实数据库，结构化项目目录。

- GORM v2：连接 MySQL/SQLite、AutoMigrate、CRUD、Preload 关联查询
- 项目分层：`handler` → `service` → `repository` → `model`
- 配置管理：viper 读 yaml/env
- 日志：zap 或 slog（Go 1.21+ 标准库）
- 优雅关闭：`signal.Notify` + `server.Shutdown(ctx)`

**练习**：把 Day 5 的 CRUD 接到 SQLite（最省事），加上分页和模糊查询。

---

## Day 7：JWT 鉴权 + 部署

**目标**：完成一个能上线的最小项目。

- 用户注册/登录接口，密码 bcrypt 加密
- JWT 生成与校验中间件，保护需要登录的路由
- 错误统一处理：自定义 error 类型 + 全局中间件
- 用 Postman / curl 跑通完整流程
- 写 Dockerfile，多阶段构建出小镜像
- `go build` 交叉编译（GOOS=linux GOARCH=amd64）

**产出**：一个完整的 Gin + GORM + JWT 项目，README 写清楚运行方式。

---

## 一周后要继续投入的方向

- **测试**：单元测试 + httptest 做接口测试 + testify 断言
- **性能**：pprof 分析 CPU/内存，benchmark 写法
- **工程化**：wire 依赖注入、swagger 自动生成 API 文档、CI/CD
- **进阶并发**：errgroup、singleflight、限流（rate）、熔断
- **微服务**：gRPC、Kratos 或 go-zero 框架

---

## 推荐资源

- 官方教程：https://go.dev/tour/ （强烈建议第一天过一遍）
- Effective Go：https://go.dev/doc/effective_go
- Go by Example：https://gobyexample.com/ （查语法最快）
- Gin 文档：https://gin-gonic.com/docs/
- GORM 文档：https://gorm.io/zh_CN/docs/
- 《Go 程序设计语言》（The Go Programming Language）—— 想深入再读

---

## 学习心法

1. **少看教程多写代码**：Go 语法简单，看两小时不如写一小时。
2. **遇到错误先看 error 信息**：Go 的报错通常很直白，别急着搜。
3. **读标准库源码**：`net/http` 和 `io` 写得非常清晰，是最好的范本。
4. **不要早优化**：先用 `for + map` 跑通，再考虑 channel 和 goroutine。
5. **错误处理别偷懒**：`_ = err` 在生产代码里是炸弹。
