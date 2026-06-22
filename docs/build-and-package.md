# Go 编译与包管理完整指南

## 目录
- [1. Go Build 工作原理](#1-go-build-工作原理)
- [2. Package 包管理](#2-package-包管理)
- [3. 子目录与包组织](#3-子目录与包组织)
- [4. go.mod 模块路径](#4-gomod-模块路径)
- [5. 编译输出](#5-编译输出)
- [6. 交叉编译](#6-交叉编译)
- [7. 编译优化](#7-编译优化)
- [8. 依赖管理](#8-依赖管理)

---

## 1. Go Build 工作原理

### 编译过程

```bash
go build          # 编译当前目录（当前包）
go build .        # 同上
go build ./...    # 编译当前目录及所有子目录
go build main.go  # 编译指定文件
go build ./cmd    # 编译 cmd 目录
```

### 编译流程

1. **扫描当前目录所有 `.go` 文件**
2. **检查 `package` 声明是否一致**（同一目录必须同名包）
3. **编译整个包**（所有文件一起）
4. **如果是 `package main` 且有 `main()` 函数** → 生成可执行文件

### 关键点

| 情况 | 结果 |
|------|------|
| `package main` + `func main()` | 生成可执行文件 |
| `package main` + 无 `main()` | 编译失败 |
| `package xxx`（非 main） | 编译为库，不生成可执行文件 |
| 多个文件有 `main()` 函数 | 报错：`multiple main functions` |

### 注意

- 不是"找 main 包的文件"，而是"编译目录下所有 Go 文件"
- 如果目录下有 3 个 `.go` 文件，它们**都**会被编译
- 所有文件必须是同一个包（`package` 声明一致）

### 文件名要求

- **不要求文件名必须是 `main.go`**
- 只要 `package main` + `func main()` 即可
- 惯例使用 `main.go` 作为入口文件

---

## 2. Package 包管理

### 包的定义

```go
package <包名>
```

在 `.go` 文件的第一行声明。

| 包名 | 说明 |
|------|------|
| `main` | 可执行程序入口，必须有 `main()` 函数 |
| 其他名字 | 库包，可被导入 |

### 同目录规则

**同一目录下的所有 `.go` 文件的 `package` 声明必须一致。**

```
myapp/
├── main.go       // package main
├── helper.go     // package main ← 必须也是 main
└── utils.go      // package main ← 必须也是 main
```

**错误示例：**
```
myapp/
├── main.go       // package main
└── utils.go      // package utils  ← 编译错误！
```

### 导出规则

Go 通过**首字母大小写**控制可见性：

```go
package myutils

// 导出：可被其他包访问
func PublicFunc() {}
type PublicType struct {
    PublicField string  // 导出字段
    privateField int    // 私有字段
}

// 私有：仅包内可见
func privateFunc() {}
```

---

## 3. 子目录与包组织

### 规则

| 概念 | 说明 |
|------|------|
| 目录 | 一个目录 = 一个包 |
| 包名 | 目录内的 `.go` 文件 `package` 声明一致 |
| 包名自定义 | 可以，不一定要和目录名相同 |

### 示例结构

```
gin-serve/
├── main.go           // package main
├── go.mod
├── handler/
│   ├── user.go       // package handler
│   └── product.go    // package handler
├── service/
│   └── auth.go       // package service
├── model/
│   └── user.go       // package model
└── middleware/
    └── logger.go     // package middleware
```

### 导入子包

```go
// main.go
import (
    "gin-serve/handler"
    "gin-serve/service"
    "gin-serve/model"
)

func main() {
    handler.RegisterRoutes()
    service.InitAuth()
}
```

### 包名 vs 目录名

```go
// 文件位置: utils/helper.go
package myutils  // 包名可以不同于目录名

// 导入时用目录路径，调用时用包名
import "gin-serve/utils"
myutils.Hello()  // 用包名调用
```

**惯例：包名和目录名保持一致，避免混淆。**

---

## 4. go.mod 模块路径

### module 作用

```
module gin-serve

go 1.25.0

require (
    github.com/gin-gonic/gin v1.12.0
)
```

| 作用 | 说明 |
|------|------|
| 模块标识符 | 唯一标识这个模块 |
| 导入路径前缀 | 模块内包的导入路径 = 模块路径 + 包路径 |
| 被其他项目引用 | 其他项目通过这个路径 import |

### 命名规范

| 场景 | 模块路径 |
|------|----------|
| 本地练习 | `myapp` / `gin-serve` |
| GitHub 项目 | `github.com/username/repo` |
| 企业内部 | `company.com/team/project` |

### 内部包导入路径

```
模块路径: gin-serve

目录结构:
gin-serve/
├── handler/
│   └── user.go
└── main.go

# 在 main.go 中导入 handler 包
import "gin-serve/handler"
```

### go.mod 常用命令

```bash
go mod init <module-name>  # 初始化模块
go mod tidy                # 整理依赖（添加缺失，删除未用）
go mod download            # 下载依赖到本地缓存
go mod verify              # 验证依赖完整性
go mod graph               # 打印依赖图
go mod why <package>       # 解释为什么需要某个依赖
```

---

## 5. 编译输出

### 指定输出目录

```bash
go build -o bin/app main.go    # 指定路径
go build -o ./bin/myapp        # 当前目录下的 bin
go build -o /tmp/app           # 绝对路径
```

### 命令对比

| 命令 | 输出位置 |
|------|----------|
| `go build` | 当前目录，生成同名可执行文件 |
| `go build -o bin/app` | 指定路径 |
| `go install` | `$GOBIN` 或 `$GOPATH/bin` |
| `go run` | 临时编译运行，不生成文件 |

---

## 6. 交叉编译

### 跨平台编译

Go 支持零依赖交叉编译：

```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o bin/app-linux main.go

# Windows AMD64
GOOS=windows GOARCH=amd64 go build -o bin/app.exe main.go

# macOS ARM64 (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o bin/app-mac-arm main.go

# macOS AMD64 (Intel)
GOOS=darwin GOARCH=amd64 go build -o bin/app-mac-intel main.go
```

### 常用平台组合

| GOOS | GOARCH | 平台 |
|------|--------|------|
| linux | amd64 | Linux x86-64 |
| linux | arm64 | Linux ARM64 (服务器) |
| darwin | amd64 | macOS Intel |
| darwin | arm64 | macOS Apple Silicon |
| windows | amd64 | Windows x86-64 |

### 查看支持的平台

```bash
go tool dist list
```

---

## 7. 编译优化

### 减小二进制体积

```bash
# 去除调试信息和符号表
go build -ldflags="-s -w" -o bin/app main.go

# 效果对比
# 默认编译: 10MB
# -s -w:    6MB (减少 40%)
```

参数说明：
- `-s`：去除符号表（symbol table）
- `-w`：去除调试信息（DWARF debug info）

### 注入版本信息

```bash
# 在编译时注入变量
go build -ldflags="-X main.Version=1.0.0 -X main.BuildTime=$(date +%Y%m%d-%H%M%S)" -o bin/app
```

```go
// main.go
package main

var (
    Version   = "dev"
    BuildTime = "unknown"
)

func main() {
    fmt.Printf("Version: %s, Built: %s\n", Version, BuildTime)
}
```

### 编译缓存

```bash
go clean -cache      # 清除编译缓存
go env GOCACHE       # 查看缓存目录
```

---

## 8. 依赖管理

### 添加依赖

```bash
# 方式 1：代码中 import 后运行
go mod tidy

# 方式 2：手动添加
go get github.com/gin-gonic/gin@v1.12.0

# 方式 3：安装最新版
go get github.com/gin-gonic/gin@latest
```

### 升级依赖

```bash
# 升级所有依赖到最新
go get -u ./...

# 升级指定依赖
go get -u github.com/gin-gonic/gin

# 升级到指定版本
go get github.com/gin-gonic/gin@v1.10.0
```

### 查看依赖

```bash
# 列出所有依赖
go list -m all

# 查看可用版本
go list -m -versions github.com/gin-gonic/gin

# 查看依赖树
go mod graph
```

### vendor 模式

```bash
# 将依赖拷贝到 vendor 目录
go mod vendor

# 使用 vendor 编译
go build -mod=vendor
```

---

## 9. 实战示例

### gin-serve 项目编译脚本

```bash
#!/bin/bash
# build.sh

VERSION=$(git describe --tags --always --dirty)
BUILD_TIME=$(date +%Y%m%d-%H%M%S)
LDFLAGS="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# 编译当前平台
go build -ldflags="${LDFLAGS}" -o bin/gin-serve main.go

# 跨平台编译
GOOS=linux GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o bin/gin-serve-linux main.go
GOOS=windows GOARCH=amd64 go build -ldflags="${LDFLAGS}" -o bin/gin-serve.exe main.go
```

### Makefile 示例

```makefile
# Makefile
.PHONY: build clean run test

# 变量
APP_NAME = gin-serve
VERSION = $(shell git describe --tags --always --dirty)
BUILD_TIME = $(shell date +%Y%m%d-%H%M%S)
LDFLAGS = -s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)

# 编译
build:
	go build -ldflags="$(LDFLAGS)" -o bin/$(APP_NAME) main.go

# 清理
clean:
	rm -rf bin/
	go clean -cache

# 运行
run:
	go run main.go

# 测试
test:
	go test -v ./...

# 跨平台编译
build-all:
	GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(APP_NAME)-linux main.go
	GOOS=darwin GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(APP_NAME)-mac-intel main.go
	GOOS=darwin GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o bin/$(APP_NAME)-mac-arm main.go
	GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o bin/$(APP_NAME).exe main.go
```

使用：
```bash
make build      # 编译
make run        # 运行
make test       # 测试
make build-all  # 跨平台编译
make clean      # 清理
```

---

## 10. 常见问题

### Q: 为什么编译后的二进制文件很大？

A: Go 静态链接所有依赖，包括运行时。使用 `-ldflags="-s -w"` 可减小 30-40%。

### Q: 如何验证交叉编译的二进制？

A: 使用 `file` 命令：
```bash
file bin/app-linux
# bin/app-linux: ELF 64-bit LSB executable, x86-64
```

### Q: go.mod 的 indirect 是什么意思？

A: 间接依赖（你的直接依赖所依赖的包）。`go mod tidy` 会自动标记。

### Q: 如何锁定依赖版本？

A: go.mod + go.sum 一起使用。go.sum 记录依赖的哈希值，保证一致性。

---

## 参考资源

- [Go Modules Reference](https://go.dev/ref/mod)
- [Go Build Constraints](https://pkg.go.dev/cmd/go#hdr-Build_constraints)
- [Go Command Documentation](https://pkg.go.dev/cmd/go)

