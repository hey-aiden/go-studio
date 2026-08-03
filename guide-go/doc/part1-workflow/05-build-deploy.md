# 编译、构建与部署

> 📖 本章讲 Go 的编译机制、交叉编译、编译优化和 Docker 部署。Go 的最大卖点之一：编译出一个独立二进制文件，扔到服务器就能跑。

### 5.1 `go build` 深入

```bash
# 基本编译
go build                     # 输出：当前目录名（或 go.mod module 名最后一段）
go build -o myserver         # 指定输出文件名
go build ./cmd/server        # 编译指定包

# 查看编译过程
go build -v                  # 显示正在编译的包名
go build -x                  # 显示执行的每条编译命令（调试用）

# 减小二进制体积
go build -ldflags="-s -w"    # 去掉符号表和调试信息
# -s: 去掉符号表（symbol table）
# -w: 去掉 DWARF 调试信息
```

#### `go build` 做了什么？

```
go build
  │
  ├─ 1. 读取 go.mod，确定依赖
  ├─ 2. 解析 import，构建依赖图
  ├─ 3. 编译所有用到的包（标准库 + 第三方 + 你自己的代码）
  ├─ 4. 静态链接 → 单个二进制文件
  └─ 5. 输出到当前目录
```

> Go 默认**静态链接**，编译出的二进制包含了 Go 运行时和所有依赖。不需要在服务器上装 Go、不需要 pip install、不需要 npm install。直接 `./myserver` 即可。

---

### 5.2 交叉编译

Go 的交叉编译极其简单——不需要交叉编译工具链：

```bash
# 在 Mac 上编译 Linux 程序
GOOS=linux GOARCH=amd64 go build -o myserver-linux

# 在 Mac 上编译 Windows 程序
GOOS=windows GOARCH=amd64 go build -o myserver.exe

# 编译 ARM（Apple Silicon / 树莓派 / 云服务器）
GOOS=linux GOARCH=arm64 go build -o myserver-arm64

# 查看当前平台
go env GOOS GOARCH
```

#### 常用平台组合

| 目标 | GOOS | GOARCH |
|------|------|--------|
| Linux x86_64（最常用） | `linux` | `amd64` |
| Linux ARM（云厂商主流） | `linux` | `arm64` |
| macOS Intel | `darwin` | `amd64` |
| macOS Apple Silicon | `darwin` | `arm64` |
| Windows x86_64 | `windows` | `amd64` |

#### CGO 的坑

如果代码依赖了 C 库（通过 `import "C"`），交叉编译会很麻烦——需要目标平台的 C 编译器。解决方案：

```bash
# 禁用 CGO（纯 Go 代码用这个）
CGO_ENABLED=0 go build

# 交叉编译时默认也建议关掉
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o myserver
```

> ✅ 大部分 Go 项目不需要 CGO，关掉后编译出的才是真正静态的二进制。

---

### 5.3 编译优化

```bash
# 减小体积（生产环境推荐）
go build -ldflags="-s -w" -trimpath -o myserver

# -s -w:      去掉符号表和调试信息
# -trimpath:  去掉编译时的本地路径（如 /Users/xxx/projects/...），保持构建可复现

# 查看二进制大小
ls -lh myserver
```

#### 用 `upx` 进一步压缩

```bash
brew install upx
upx --best myserver
# 通常能压缩到原来的 30%-50%
```

> ⚠️ `upx` 压缩后启动时会解压到内存，启动稍慢一些。对于 CLI 工具很值得，对常驻服务不一定要压缩。

---

### 5.4 Makefile 封装

Makefile 不是 Go 生态的一部分——**没有类似 `go mod init` 的命令来生成它，只能手动创建**一个叫 `Makefile`（注意大写 M，没有后缀）的文本文件。

实际上很多 Go 项目根本不需要 Makefile，因为 `go build` / `go test` / `go run` 本身已经够简洁。Makefile 的价值在于：
- 统一团队的构建命令（新人不用记 `-ldflags` 那一串）
- 封装多平台构建（`make build-linux` 比手敲交叉编译命令方便）
- CI/CD 中确保每次构建参数一致

```makefile
# Makefile
.PHONY: build run test clean

APP_NAME = myserver
BUILD_DIR = build

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o $(BUILD_DIR)/$(APP_NAME) .

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -trimpath -o $(BUILD_DIR)/$(APP_NAME)-linux .

build-all: build build-linux
	@echo "Build complete:"
	@ls -lh $(BUILD_DIR)/

run:
	go run .

test:
	go test ./...

clean:
	rm -rf $(BUILD_DIR)/
```

```bash
make build        # 当前平台编译
make build-linux  # Linux 编译
make build-all    # 全平台编译
make test         # 运行测试
```

---

### 5.5 Docker 多阶段构建

Go 的典型 Dockerfile，利用多阶段构建出极小镜像：

```dockerfile
# 阶段一：编译
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -trimpath -o /app/server .

# 阶段二：运行（最小的镜像）
FROM alpine:3.20
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/server .
COPY configs/ ./configs/
EXPOSE 8080
ENTRYPOINT ["./server"]
```

最终镜像大小通常只有 **10-20MB**（加上 Alpine 基础镜像）。

> 还可以用 `FROM scratch`（空镜像，~0MB 基础），但需要处理时区、CA 证书等问题。Alpine 是安全和便利之间的好平衡。

---

### 5.6 编译参数速查

| 参数 | 作用 |
|------|------|
| `-o <name>` | 指定输出文件名 |
| `-v` | 显示正在编译的包 |
| `-x` | 显示执行的每条命令 |
| `-race` | 启用竞态检测（race detector），开发/测试时必须开 |
| `-ldflags="-s -w"` | 减小二进制体积 |
| `-trimpath` | 去掉本地文件路径 |
| `-tags` | 条件编译（build tags） |
| `-gcflags="-m"` | 查看编译器优化决策（逸出分析等） |

---

[← 上一章：包与模块导入](04-packages-imports.md) | [← 返回 Part I 目录](README.md) | [下一章：数据类型 →](../part2-language/06-data-types.md)
