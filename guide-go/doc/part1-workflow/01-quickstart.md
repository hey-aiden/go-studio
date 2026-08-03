# 完整开发路径：从 0 到运行

> 📖 本章是全文的总览图，建议快速通读建立全局印象。文中出现的工具（`go`、`goenv`）会在第 2 章详解，项目结构见第 3 章，包导入见第 4 章——先看整体，再读细节。

从一个空目录到一个可发布的 Go 项目，以下是完整的开发路径：

```bash
# 1. 安装 Go（推荐用 goenv 管理版本）
brew install goenv
goenv install 1.23.0
goenv local 1.23.0

# 2. 创建项目目录
mkdir my-project && cd my-project

# 3. 初始化 Go module（类似 npm init / uv init）
go mod init github.com/yourname/my-project
# 生成 go.mod 文件

# 4. 编写源码
#    main.go — 入口文件（package main + func main()）
#    更多包放在子目录中

# 5. 添加依赖
go get github.com/gin-gonic/gin
# 自动更新 go.mod 和 go.sum（锁定版本）

# 6. 运行
go run main.go            # 开发模式：编译 + 运行
go run .                  # 运行当前目录的 main 包

# 7. 编译
go build                  # 生成可执行文件（项目目录名）
go build -o myapp         # 指定输出文件名

# 8. 测试
go test ./...             # 运行所有测试

# 9. 交叉编译（在 Mac 上编译 Linux 版本）
GOOS=linux GOARCH=amd64 go build -o myapp-linux
```

---

### 1.1 如何运行 Go 代码

Go 有多种运行方式，按场景选择：

#### ① `go run` —— 开发时快速运行

```bash
# 运行单个文件
go run main.go

# 运行整个包（package main）
go run .

# 运行指定包
go run ./cmd/server
```

`go run` 在临时目录编译后执行，不会在当前目录留下二进制文件。

> ⚠️ **常见坑：`go run main.go` vs `go run .`**
> 
> ```bash
> go run main.go   # ❌ 只编译 main.go 这一个文件！
> go run .         # ✅ 编译当前目录下整个 main 包（所有 .go 文件一起）
> ```
> 
> Go 的编译单位是**包**（同目录的所有 `.go` 文件），不是单个文件。如果你的 `main` 包拆成了多个文件（如 `main.go` + `todo.go`），用 `go run main.go` 会报 `undefined`，因为其他文件被忽略了。**记住：几乎永远用 `go run .`**。

#### ② `go build` —— 编译成可执行文件

```bash
# 编译当前目录，生成与目录同名的二进制
go build

# 指定输出名称
go build -o myserver

# 运行
./myserver
```

#### ③ `go install` —— 编译并安装到 $GOPATH/bin

```bash
go install ./cmd/myapp      # 安装本地项目
go install golang.org/x/tools/cmd/goimports@latest  # 安装远程工具
```

#### 场景速查

| 场景 | 命令 |
|------|------|
| 临时运行一段代码 | `go run main.go` |
| 编译出可执行文件 | `go build -o myapp` |
| 开发调试 | `go run .` |
| 安装全局工具 | `go install ...@latest` |
| 运行测试 | `go test ./...` |
| 格式化代码 | `gofmt -w .` 或 `goimports -w .` |

---

### 1.2 最小的 Go 项目

```go
// main.go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

```bash
# 初始化 + 运行
go mod init hello
go run main.go
# 输出：Hello, Go!
```

> **核心约束**：
> - 可执行程序的入口必须是 `package main`
> - `package main` 中必须有一个 `func main()`（无参数，无返回值）
> - 文件名没有强制要求，但通常入口文件叫 `main.go`

---

### 1.3 Go 项目的最小骨架

多文件项目的最简结构：

```
my-project/
├── go.mod                  # 模块定义 + 依赖声明
├── go.sum                  # 依赖哈希（锁定版本，类似 uv.lock / package-lock.json）
├── main.go                 # 入口
└── internal/
    └── user/
        └── user.go         # package user — 用户相关逻辑
```

```go
// go.mod
module github.com/yourname/my-project

go 1.23.0

require (
    github.com/gin-gonic/gin v1.10.0
)
```

> Go 的 `go.mod` 既声明模块名（相当于 npm 的 package name），又声明 Go 版本和依赖。一个项目只有一个 `go.mod`，放在根目录。

---

### 1.4 Go 命令行速查

| 命令 | 作用 | 对标 |
|------|------|------|
| `go mod init <path>` | 初始化模块 | `npm init` / `uv init` |
| `go mod tidy` | 清理/补全依赖 | `npm install` / `uv sync` |
| `go get <pkg>@<ver>` | 添加/升级依赖 | `npm add` / `uv add` |
| `go run .` | 编译并运行 | `python main.py` / `node main.js` |
| `go build` | 编译成二进制 | N/A（脚本语言无此步骤） |
| `go test ./...` | 运行所有测试 | `pytest` / `npm test` |
| `go fmt ./...` | 格式化代码 | `ruff format` / `prettier` |
| `go vet ./...` | 静态分析 | `ruff check` / `eslint` |
| `gofmt -w .` | 标准格式化工具 | `black` / `prettier` |

---

### 1.5 简言之

> **`goenv` 管版本 → `go mod init` 创建项目 → `go get` 加依赖 → `go run` 开发 → `go build` 编译出单文件二进制 → 扔到服务器直接跑（不需运行时）。**

不用装 Python、Node.js、JVM，也不用 pip install / npm install——Go 编译出的二进制自带一切。

---

[← 返回 Part I 目录](README.md) | [下一章：Go 开发工具链 →](02-toolchain.md)
