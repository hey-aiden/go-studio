# Go 速通：写给有其他编程语言经验的工程师

> 以 Python / JavaScript 为对照，帮助你快速迁移到 Go。

---

## 📖 如何阅读这份指南

这份文档面向**已经有至少一门编程语言经验**的工程师。我们不会从"什么是变量"讲起，而是假设你已经熟悉函数、类、模块、包管理等概念，重点解决 **"Go 里怎么做"** 的问题。

### 推荐学习路径

按这个顺序阅读，能最快地上手实际开发：

1. **先建立工作流** → Part I（第 1–5 章）
   - 了解 `goenv` / `go` 命令行工具
   - 学会用 `go mod init` 创建项目、编译运行
   - 理解 `GOPATH` / `GOROOT` / Go Modules 的关系
   - 了解项目目录结构和包导入机制
   - 掌握交叉编译和部署

2. **理解核心语言** → Part II（第 6–13 章）
   - 数据类型、零值、指针
   - 控制流、函数、方法
   - **interface（Go 最重要的抽象机制）**
   - **错误处理（Go 没有 try/catch）**
   - **并发编程（goroutine + channel）**
   - 标准库速览

3. **Web 开发实战** → Part III（第 14–17 章）
   - 原生 `net/http` 写服务
   - Gin 框架路由、中间件、参数绑定
   - 完整 CRUD 实现
   - GORM 数据库操作

4. **查阅速查表** → Part IV（第 18 章）
   - 与 Python / JavaScript 的语法对照
   - 常见坑点汇总

---

## ⚠️ 高频坑点（先看一眼，少踩无数坑）

| # | 坑 | 正确做法 |
|---|----|----------|
| 1 | `import "my-package"` | ❌ Go 不允许包路径中有 `-`，虽然目录名可以有连字符，但包名本身必须是合法标识符 |
| | | ✅ 目录名用连字符 `my-package/` 可以，但 `package mypackage` 声明用无连字符的名字 |
| 2 | 首字母小写 = 私有 | ❌ Go 用首字母大小写控制可见性，不是 `public/private` 关键字 |
| | | ✅ 首字母大写 = 导出（public），首字母小写 = 包内私有 |
| 3 | `nil` 不是 `null` | ❌ Go 只有 `nil`，且不同类型的 nil 不通用——`nil` 是有类型的 |
| | | ✅ 指针、slice、map、channel、interface、function 可以为 nil；string 和 int 不行 |
| 4 | `var s string` 不 panic | ❌ Go 没有 `undefined` / `null` 的零值恐慌——未初始化的变量有零值，不会炸 |
| | | ✅ `var s string` → `""`，`var n int` → `0`，`var b bool` → `false`。大胆声明 |
| 5 | 未使用的变量 = 编译错误 | ❌ 声明了变量但不用，Go 编译器直接拒绝编译 |
| | | ✅ 用 `_` 忽略不需要的返回值：`val, _ := fn()` |
| 6 | `if err != nil` 不是可选项 | ❌ 忽略 error 返回值像 JS 忽略 Promise rejection——迟早要还 |
| | | ✅ 永远检查 error：`if err != nil { return err }` |
| 7 | `defer` 在循环里 | ❌ `for { f, _ := os.Open(...); defer f.Close() }` — defer 在函数结束才执行，不是循环迭代结束 |
| | | ✅ 把循环体抽成单独函数，或在循环内直接 `f.Close()` |
| 8 | slice 底层共享 | ❌ `b := a[0:2]` 后修改 `b` 会影响 `a`——它们共享底层数组 |
| | | ✅ 用 `copy(dst, src)` 或 `append([]T{}, src...)` 创建独立副本 |
| 9 | channel 死锁 | ❌ 无缓冲 channel 上 `ch <- 1` 后没人读 → 永久阻塞 |
| | | ✅ 确保有对应的 goroutine 在读，或用有缓冲 channel + `select` |
| 10 | interface 的 nil 判断 | ❌ `var p *MyType = nil; var i interface{} = p; i == nil` → **false!** |
| | | ✅ interface 的 nil 判断同时看 type 和 value，两者都 nil 才为 nil |

> 详细说明见各章：坑 1-2 → [第 4 章](part1-workflow/04-packages-imports.md) · 坑 3-4 → [第 7 章](part2-language/07-variables.md) · 坑 5-6 → [第 9 章](part2-language/09-functions.md) · 坑 7 → [第 9 章](part2-language/09-functions.md) · 坑 8 → [第 6 章](part2-language/06-data-types.md) · 坑 9-10 → [第 12 章](part2-language/12-concurrency.md)

---

## 📑 目录

### Part I：先跑起来 —— 建立 Go 项目工作流

| 章节 | 内容 | 链接 |
|------|------|------|
| 1 | 完整开发路径：从 0 到运行 | [阅读](part1-workflow/01-quickstart.md) |
| 2 | Go 开发工具链（goenv / go / GOPATH） | [阅读](part1-workflow/02-toolchain.md) |
| 3 | 项目常见目录结构 | [阅读](part1-workflow/03-project-structure.md) |
| 4 | 包与模块：导入、导出、依赖管理 | [阅读](part1-workflow/04-packages-imports.md) |
| 5 | 编译、构建与部署 | [阅读](part1-workflow/05-build-deploy.md) |

### Part II：语言核心 —— 理解 Go 语言本身

| 章节 | 内容 | 链接 |
|------|------|------|
| 6 | 数据类型对照 | [阅读](part2-language/06-data-types.md) |
| 7 | 变量、零值与指针 | [阅读](part2-language/07-variables.md) |
| 8 | 控制流：if / for / switch / select | [阅读](part2-language/08-control-flow.md) |
| 9 | 函数、方法与 defer | [阅读](part2-language/09-functions.md) |
| 10 | Interface：Go 的抽象之道 | [阅读](part2-language/10-interfaces.md) |
| 11 | 错误处理：error、panic、recover | [阅读](part2-language/11-error-handling.md) |
| 12 | 并发编程：goroutine、channel、sync | [阅读](part2-language/12-concurrency.md) |
| 13 | 标准库速览 | [阅读](part2-language/13-standard-library.md) |

### Part III：Web 开发 —— 从原生到框架

| 章节 | 内容 | 链接 |
|------|------|------|
| 14 | 原生 net/http：不依赖框架写 HTTP 服务 | [阅读](part3-web/14-net-http.md) |
| 15 | Gin 框架入门：路由、中间件、参数绑定 | [阅读](part3-web/15-gin-intro.md) |
| 16 | Gin 实战：User CRUD 完整实现 | [阅读](part3-web/16-gin-crud.md) |
| 17 | GORM + 数据库：连接、迁移、查询 | [阅读](part3-web/17-gorm-database.md) |

### Part IV：附录 —— 速查与工具链汇总

| 章节 | 内容 | 链接 |
|------|------|------|
| 18 | 更多差异速查（与 Python / JS 对照） | [阅读](part4-appendix/18-cheatsheet.md) |

---

## 📝 文档约定

- 示例中 `PY:` 表示 Python 写法，`JS:` 表示 JavaScript 写法，`Go:` 表示 Go 写法。
- 章节中带 ⚠️ 的为**常见坑点**，建议重点看。
- 带 ✅ 的为推荐做法。
- 每章末尾有「本节要点」，适合快速复习。

---

## 🔗 快速导航

- [0. 如何阅读这份指南](00-introduction.md)
- [Part I 完整内容](part1-workflow/)
- [Part II 完整内容](part2-language/)
- [Part III 完整内容](part3-web/)
- [Part IV 完整内容](part4-appendix/)
