# Go 语言开发环境配置指南

## 当前状态

- Go 环境：✅ 已安装 (go1.25.0 darwin/arm64)
- 版本管理：goenv
- 目标目录：`/Users/aiden/Documents/code/ai-skills/go`

---

## 1. 版本管理工具

### 对比

| 工具 | 安装方式 | 特点 | 推荐度 |
|------|----------|------|--------|
| **goenv** | `brew install goenv` | 类似 pyenv，命令熟悉 | ⭐⭐⭐ 推荐 |
| g | 脚本安装 | 轻量，但已不在 brew 核心库 | ⭐ |
| gvm | 脚本安装 | 功能全，配置复杂 | ⭐ |
| 官方多版本 | `go install golang.org/dl/...` | 官方支持，无第三方依赖 | ⭐⭐ |
| Homebrew | `brew install go` | 单版本，最简单 | ⭐⭐ |

> **推荐 goenv**：与 pyenv 用法一致，通过 Homebrew 安装方便。

---

## 2. 安装 goenv

```bash
# 安装
brew install goenv

# 添加到 ~/.zshrc（只需两行）
export PATH="$HOME/.goenv/bin:$PATH"
eval "$(goenv init -)"

# 生效
source ~/.zshrc
```

---

## 3. goenv 常用命令

### 版本管理

```bash
goenv install -l              # 列出所有可用版本
goenv install -l | grep 1.24  # 筛选特定版本
goenv install 1.24.2          # 安装指定版本
goenv uninstall 1.22.0        # 卸载版本
```

### 版本切换

```bash
goenv global 1.24.2           # 设置全局默认版本
goenv local 1.22.0            # 设置当前目录版本（优先级更高）
goenv shell 1.23.0            # 设置当前 shell 会话版本
```

### 查看版本

```bash
goenv version                 # 当前使用的版本
goenv versions                # 已安装的所有版本
goenv prefix                  # 当前版本的安装路径
```

### 版本优先级

```
shell > local > global
```

### 其他命令

```bash
goenv rehash                  # 重建 shim（安装新工具后执行）
goenv which go                # 查看实际使用的 go 路径
goenv root                    # goenv 根目录
```

---

## 4. 安装 Go

```bash
# 查看可用版本
goenv install -l | grep 1.24

# 安装最新稳定版
goenv install 1.24.2

# 设置全局版本
goenv global 1.24.2

# 验证
go version
```

---

## 5. 环境变量（可选）

Go 1.16+ 默认开启 Go Modules，通常不需要额外配置。

可选配置（添加到 `~/.zshrc`）：

```bash
# Go 环境变量
export GOPATH=$HOME/go           # Go 模块缓存目录
export PATH=$PATH:$GOPATH/bin    # Go 工具二进制目录

# 国内代理（加速模块下载）
export GOPROXY=https://goproxy.cn,direct
```

生效：

```bash
source ~/.zshrc
```

---

## 6. IDE / 编辑器配置

### VS Code（推荐）

安装扩展：

```
Go (Google)              # 官方 Go 扩展
gopls                    # 语言服务器（自动安装）
```

安装开发工具：

```bash
# 安装 Go 语言服务器
go install golang.org/x/tools/gopls@latest

# 调试器
go install github.com/go-delve/delve/cmd/dlv@latest

# 静态分析
go install honnef.co/go/tools/cmd/staticcheck@latest
```

### GoLand（JetBrains）

付费 IDE，开箱即用，功能最全。

### Zed / Cursor

原生支持 Go，配置简单。

---

## 7. 项目结构

推荐的项目结构：

```
go/
├── basics/              # 基础语法
│   ├── variables.go
│   ├── functions.go
│   └── ...
├── concurrency/         # 并发
├── web/                 # Web 开发
├── projects/            # 小项目
└── go.mod               # 模块定义（根目录）
```

初始化模块：

```bash
cd /Users/aiden/Documents/code/ai-skills/go
go mod init ai-skills/go
```

---

## 8. 常用命令

```bash
# 运行
go run main.go

# 编译
go build -o app main.go

# 测试
go test ./...

# 格式化
go fmt ./...

# 静态检查
go vet ./...

# 下载依赖
go mod download

# 整理依赖
go mod tidy
```

---

## 9. 学习路径建议

1. **基础语法** — 变量、函数、控制流
2. **数据结构** — 数组、切片、map、struct
3. **指针** — 理解值传递 vs 引用传递
4. **接口** — Go 的多态核心
5. **并发** — goroutine、channel、select
6. **标准库** — fmt、io、net/http、json
7. **项目实战** — 写个小工具或 API

---

## 快速开始

```bash
# 进入项目目录
cd /Users/aiden/Documents/code/ai-skills/go

# 初始化模块
go mod init ai-skills/go

# 运行
go run index.go
```

---

## 参考资源

- [Go 官方教程](https://go.dev/tour/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go 语言圣经（中文）](https://gopl-zh.github.io/)