# Go 开发工具链

> 📖 本章详细介绍 goenv / go / GOPATH 的关系和用法。建议先读第 1 章建立全局观，再回来看本章的细节。

### 2.1 三大概念的层级关系

Go 的工具体系围绕三个概念展开：

| 层级 | 概念 | 作用 | 对标 Python |
|------|------|------|-------------|
| 版本管理 | `goenv` | 安装/切换不同 Go 版本 | `pyenv` |
| 项目管理 | Go Modules（`go.mod`） | 声明模块名、Go 版本、依赖 | `pyproject.toml` |
| 构建运行 | `go` 命令 | 编译、测试、格式化、依赖管理 | `uv` + `python` |

---

### 2.2 `goenv` —— 管理 Go 版本

```bash
# 安装 goenv
brew install goenv

# 查看可安装的版本
goenv install --list | head -20

# 安装一个 Go 版本
goenv install 1.23.0

# 设置全局默认版本
goenv global 1.23.0

# 设置当前项目使用的版本（生成 .go-version 文件）
cd my-project
goenv local 1.23.0

# 查看已安装的版本
goenv versions
```

- `goenv` 的核心任务只有一个：**让不同的项目使用不同的 Go 版本**。
- 它不管理第三方包；它只负责让 `go` 命令指向正确的 Go 安装。
- `goenv local` 会在项目根目录创建 `.go-version` 文件，类似 `.python-version` 或 `.nvmrc`。

> ⚠️ **Go 的向后兼容性极好**：Go 1.x 承诺兼容，1.21 写的代码大概率能在 1.23 上编译运行。不像 Python 2→3 那样需要大改。所以生产环境多数情况下系统自带的 Go 版本就够了，`goenv` 不是必需品。

---

### 2.3 `GOROOT` vs `GOPATH` vs Go Modules

这是 Go 新人最容易搞混的三大路径：

| 变量 | 是什么 | 现在还需要关心吗？ |
|------|--------|---------------------|
| `GOROOT` | Go 的安装目录（编译器、标准库源码在这里） | ❌ 不需要。`go` 命令自己知道 |
| `GOPATH` | 老式的工作区，`$GOPATH/src/` 下放所有 Go 代码 | ❌ Go 1.11+ 用 Modules 替代了它 |
| Go Modules | 当前项目的根目录，`go.mod` 所在位置 | ✅ 这就是你的项目目录 |

```bash
# 查看这些路径
go env GOROOT     # 类似 /Users/you/.goenv/versions/1.23.0
go env GOPATH     # 类似 /Users/you/go  （Go Modules 出现后，主要用来存放缓存和 go install 的二进制）
go env GOMODCACHE # 类似 /Users/you/go/pkg/mod  （下载的依赖包放这里）
```

#### 历史包袱说明

Go 1.11 以前的年代（2018 前），所有 Go 代码必须放在 `$GOPATH/src/` 下：

```bash
# 老式做法（现在不这样做！）
mkdir -p $GOPATH/src/github.com/yourname/my-project
cd $GOPATH/src/github.com/yourname/my-project
# 所有代码都在 $GOPATH/src/ 下...
```

如果你看到 `could not import ...` 并且跟 `GOPATH` 有关，就是老式项目。解决方法：

```bash
# 在项目根目录初始化 module
go mod init github.com/yourname/my-project
```

**现在只需要记住：任何目录，只要 `go mod init` 过，就是一个 Go 项目。跟 `GOPATH` 没关系。**

---

### 2.4 Go Modules —— 包管理

```bash
# 初始化一个 module
go mod init github.com/yourname/my-project

# 加依赖
go get github.com/gin-gonic/gin
go get github.com/gin-gonic/gin@v1.9.0   # 指定版本

# 只更新到最新小版本
go get -u github.com/gin-gonic/gin

# 清理不用的依赖，补齐缺失的
go mod tidy

# 查看依赖树
go mod graph

# 把依赖下载到本地 vendor/ 目录（可选，用于离线构建）
go mod vendor
```

#### `go.mod` 文件解读

```
module github.com/yourname/my-project  ← 模块路径（也是 import 的前缀）

go 1.23.0  ← 最低 Go 版本

require (
    github.com/gin-gonic/gin v1.10.0     ← 直接依赖
    github.com/bytedance/sonic v1.11.0   ← indirect 表示间接依赖
)

require github.com/gin-gonic/gin v1.10.0  ← 单依赖可简写
```

- 模块路径 = `go mod init` 时指定的名字，通常是 `github.com/用户名/项目名`
- `indirect` 标记的依赖不是你直接 `go get` 的，是你的依赖的依赖
- `go mod tidy` 会自动管理 `indirect` 标记

#### `go.sum` 是什么？

```
github.com/gin-gonic/gin v1.10.0 h1:nTuyha1TYDUoKU38938Xd1...
github.com/gin-gonic/gin v1.10.0/go.mod h1:U18H6X5cTknDJQ0hCnnQE1NRSAit+FF2D...
```

- 每一行是 `模块 版本 哈希`
- 用于验证下载的代码没有被篡改
- **必须提交到 Git**，不能加 `.gitignore`
- 功能等同于 `uv.lock` / `package-lock.json`

#### 依赖去哪儿了？

```
GOMODCACHE/
└── github.com/
    └── gin-gonic/
        └── gin@v1.10.0/   ← 下载的源码放这里
```

`go get` 不会在当前项目创建 `node_modules/` 那样的目录，而是放在全局缓存中。查看缓存位置：`go env GOMODCACHE`。

---

### 2.5 推荐的开发工作流

```bash
# 1. 进入项目目录
cd my-project

# 2. 如果用到特定版本，固定它
goenv local 1.23.0            # 可选，生成 .go-version

# 3. 初始化 module（如果还没有 go.mod）
go mod init github.com/yourname/my-project

# 4. 编写代码...

# 5. 添加依赖
go get github.com/gin-gonic/gin

# 6. 运行
go run main.go

# 7. 提交前确保依赖整洁
go mod tidy

# 8. 编译
go build -o myapp
```

---

### 2.6 常用工具推荐

| 工具 | 安装 | 作用 |
|------|------|------|
| `goimports` | `go install golang.org/x/tools/cmd/goimports@latest` | 自动格式化 + 添加/删除 import |
| `golangci-lint` | `brew install golangci-lint` | 聚合 linter，Go 社区的 Ruff/ESLint |
| `air` | `go install github.com/air-verse/air@latest` | 热重载（文件变更自动重新编译运行） |
| `gotests` | `go install github.com/cweill/gotests/...@latest` | 自动生成测试代码骨架 |

#### 编辑器配置（VS Code / Cursor）

安装 Go 扩展：`golang.go`

```json
// settings.json
{
  "[go]": {
    "editor.defaultFormatter": "golang.go",
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": "explicit"
    }
  },
  "go.lintOnSave": "package",
  "go.lintTool": "golangci-lint"
}
```

保存时自动：格式化 → 整理 import → lint。

---

[← 上一章：完整开发路径](01-quickstart.md) | [下一章：项目目录结构 →](03-project-structure.md)
