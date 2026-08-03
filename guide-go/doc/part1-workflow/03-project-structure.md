# 项目常见目录结构

> 📖 本章介绍 Go 项目的目录布局及关键文件说明。

### 3.1 小型项目（单文件或几个文件）

```
my-project/
├── go.mod
├── go.sum
├── .go-version          # goenv 使用，可选
├── main.go              # 入口
├── user.go              # 同属 package main
└── utils.go             # 同属 package main
```

> 所有 `.go` 文件同在一个 `package main` 下（即同一个目录），编译器会把这些文件合并编译。不需要像 Python 那样每个目录放 `__init__.py`，也不需要像 JS 那样一个个 `export`。

### 3.2 中型项目（按功能分包）

```
my-project/
├── go.mod
├── go.sum
├── main.go                  # 入口，package main
├── handler/                 # HTTP handler 层
│   └── user.go              # package handler
├── service/                 # 业务逻辑层
│   └── user.go              # package service
├── repository/              # 数据访问层
│   └── user.go              # package repository
├── model/                   # 数据结构定义
│   └── user.go              # package model
└── middleware/               # 中间件
    └── auth.go              # package middleware
```

> ⚠️ **Go 的包名 = 目录名**。`handler/` 目录下的 `.go` 文件第一行必须是 `package handler`。一个目录下所有 `.go` 文件必须属于同一个 package。

### 3.3 大型项目（标准布局）

Go 社区有一个非官方但广泛使用的 [Standard Go Project Layout](https://github.com/golang-standards/project-layout)：

```
my-project/
├── go.mod
├── go.sum
├── Makefile
├── README.md
│
├── cmd/                     # 可执行程序入口（一个或多个）
│   ├── server/
│   │   └── main.go          # package main — 启动 HTTP 服务
│   └── cli/
│       └── main.go          # package main — 命令行工具
│
├── internal/                # 私有包（编译器强制，外部模块不可 import）
│   ├── handler/
│   │   └── user.go
│   ├── service/
│   │   └── user.go
│   └── repository/
│       └── user.go
│
├── pkg/                     # 可公开的库代码（其他项目可以 import）
│   └── middleware/
│       └── auth.go
│
├── api/                     # API 定义（OpenAPI / Swagger / proto）
│   └── openapi.yaml
│
├── configs/                 # 配置文件
│   └── config.yaml
│
├── scripts/                 # 构建/部署脚本
│   └── build.sh
│
└── deployments/             # Docker / K8s 部署配置
    └── Dockerfile
```

#### 关键目录说明

| 目录 | 用途 | 是否必需 |
|------|------|----------|
| `cmd/` | 每个子目录是一个可执行程序，只放 `main.go` | 推荐 |
| `internal/` | 私有代码，Go 编译器阻止外部模块 `import` 它 | 推荐 |
| `pkg/` | 可被外部引用的公共库 | 可选 |
| `vendor/` | 依赖副本（`go mod vendor` 生成） | 可选 |
| `api/` | API 协议定义文件 | 可选 |

---

### 3.4 关键文件说明

| 文件 | 作用 |
|------|------|
| `go.mod` | 模块定义：模块路径、Go 版本、依赖声明 |
| `go.sum` | 依赖哈希，确保构建可复现。**必须提交到 Git** |
| `.go-version` | goenv 使用的版本声明（可选） |
| `main.go` | 程序入口，必须 `package main` 且有 `func main()` |
| `Makefile` | 构建命令封装，常见 target：`build`、`test`、`run` |

#### `go.mod` 示例

```
module github.com/myorg/my-project

go 1.23.0

require (
    github.com/gin-gonic/gin v1.10.0
    github.com/go-sql-driver/mysql v1.8.1
    github.com/golang-jwt/jwt/v5 v5.2.1
)

require (
    // ... 间接依赖
)
```

---

### 3.5 Package 命名约定

| 约定 | 示例 | 说明 |
|------|------|------|
| 包名 = 目录名（最后一段） | `handler/user.go` → `package handler` | 必须一致 |
| 短且小写，无下划线 | `userservice` 而非 `user_service` | Go 风格 |
| 避免 `util` / `common` / `base` | ❌ `package utils` | 无意义的包名，用具体名字 |
| `main` 包只在根目录或 `cmd/` 下 | ✅ `package main` | 可执行入口 |

---

### 3.6 对比表

| | Go | Python | JavaScript |
|------|----|--------|-------------|
| 项目根标记 | `go.mod` | `pyproject.toml` | `package.json` |
| 包/模块声明 | `package <name>`（文件第一行） | `__init__.py`（目录标记） | `export` / `module.exports` |
| 可见性控制 | 首字母大小写 | `_` 前缀约定 | `export` 关键字 |
| 入口文件 | `main.go`（`package main`） | 任意 `.py` 文件 | `index.js` |
| 依赖文件 | `go.mod` + `go.sum` | `pyproject.toml` + `uv.lock` | `package.json` + `lock` |
| 一层一个包 | ✅ 同名目录下所有文件必须同一包 | ❌ 不强制 | ❌ 不强制 |

---

[← 上一章：Go 开发工具链](02-toolchain.md) | [下一章：包与模块导入 →](04-packages-imports.md)
