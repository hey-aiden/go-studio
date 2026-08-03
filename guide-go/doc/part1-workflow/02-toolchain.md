# Go 开发工具链

> 📖 本章详细介绍 goenv / go / GOPATH 的关系和用法。建议先读第 1 章建立全局观，再回来看本章的细节。

### 2.1 三大概念的层级关系

Go 的工具体系围绕三个概念展开：
****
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

#### 什么时候需要 `goenv rehash`？

`goenv` 通过 **shim（垫片）** 机制工作：`goenv` 在 `PATH` 中插入一个 shims 目录，所有 Go 相关的命令（`go`、`gofmt`、`goimports` 等）都经过这个 shim 转发到正确版本的可执行文件。

**当你安装了新的可执行文件后，需要运行 `goenv rehash` 来生成对应的 shim**，否则 shell 找不到这个命令：

```bash
# 需要 rehash 的场景：
goenv rehash
```

| 场景 | 为什么需要 rehash |
|------|-------------------|
| `goenv install 1.xx.x` 之后 | 新版本的 Go 自带了 `go`、`gofmt` 等二进制，需要为新版本创建 shim |
| `go install <tool>@latest` 之后 | 工具安装到了 `$GOPATH/bin`（或 `$GOBIN`），需要为新工具创建 shim |
| 手动往 `$GOPATH/bin` 放了可执行文件 | 同上 |

> 💡 **经验法则**：如果你 `go install` 了一个工具（如 `goimports`、`air`、`golangci-lint`），执行时报 `command not found`，十有八九是忘了 `goenv rehash`。这与 `pyenv rehash`、`rbenv rehash` 是同一个原理。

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

# 添加依赖（新依赖默认拿最新版本，等同于 @latest）
go get github.com/gin-gonic/gin
go get github.com/gin-gonic/gin@latest    # 显式要求最新版本
go get github.com/gin-gonic/gin@v1.9.0    # 指定版本

# 升级已有依赖
go get -u github.com/gin-gonic/gin        # 升级到最新的 minor 版本
go get github.com/gin-gonic/gin@latest    # 强制升级到最新（无视兼容约束）

# 清理不用的依赖，补齐缺失的
go mod tidy

# 查看依赖树
go mod graph

# 把依赖下载到本地 vendor/ 目录（可选，用于离线构建）
go mod vendor
```

#### 模块路径是什么？

`go mod init` 后面的参数叫做**模块路径（module path）**。它类似于 npm 的 package name，只是一个名字，**不要求对应真实存在的仓库或域名**：

```bash
go mod init hello                     # ✅ 最简单的，本地学习完全够用
go mod init github.com/you/myproject   # ✅ 社区约定俗成的写法
go mod init mycompany.io/myapp         # ✅ 自定义域名也行
go mod init example                    # ✅ 随便写
```

**为什么大家都写 `github.com/xxx/xxx`？**

1. **唯一性**：`github.com/yourname/project` 全球唯一，不会和别人重名
2. **可发现性**：如果把代码推到 GitHub，别人直接 `go get github.com/yourname/project` 就能下载——Go 会根据模块路径去对应 URL 拉源码

> 💡 **结论**：本地学习、临时项目写 `go mod init hello` 完全没问题。准备推 GitHub 时再按 `github.com/用户名/项目名` 格式来。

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

##### 怎么生成的？

**自动生成，不需要手动创建。** 任何会解析依赖的命令都会自动更新 `go.sum`：

| 触发命令 | 场景 |
|----------|------|
| `go get <pkg>` | 添加/升级依赖时 |
| `go mod tidy` | 整理依赖时 |
| `go build` / `go run` / `go test` | 编译/运行/测试时，如果需要下载新依赖 |

只要运行这些命令，Go 就会自动下载依赖源码，计算哈希，写入 `go.sum`。

##### 文件内容

每一行是 `模块 版本 哈希`。每个模块版本有**两条记录**：

- `/go.mod` 结尾的行 → 该模块自己的 `go.mod` 文件的哈希
- 没有 `/go.mod` 的行 → 该模块完整源码包的哈希

##### 为什么要两条哈希？

防止两种攻击：
1. **源码被篡改**：源码哈希对不上 → 你下载的代码和原作者发布的不一样
2. **go.mod 被篡改**：假如攻击者替换了依赖的 `go.mod`，可以悄悄引入恶意间接依赖

##### 和 `package-lock.json` / `uv.lock` 的区别

| | `go.sum` | `package-lock.json` |
|------|----------|-----|
| 本质 | **校验和数据库**（只记录哈希） | 锁定文件（记录完整的依赖树和版本） |
| 谁记录版本 | `go.mod` + `go.sum` 一起锁定 | `package-lock.json` 单独锁定 |
| 可否手动编辑 | 可以，但通常不需要 | 不推荐 |

##### 必须注意

- **必须提交到 Git**，不能加 `.gitignore`
- 不要手动编辑——让 Go 命令自动维护
- 如果 `go.sum` 丢了，运行 `go mod tidy` 就会重新生成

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

> ⚠️ 安装完以上工具后，如果 shell 提示 `command not found`，执行一次 `goenv rehash` 即可（见 [2.2 节](#22-goenv--管理-go-版本)）。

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

### 2.7 代码格式化 —— `gofmt` / `goimports`

Go 的格式化工具是官方统一、零配置的——不像 JS 社区那样 Prettier / ESLint / Standard 几十种风格打架。所有 Go 代码最终都是一个样子。

#### 三个工具的关系

| 工具 | 格式化 | 管理 import | 用法 |
|------|--------|------------|------|
| `gofmt -w .` | ✅ | ❌ | Go 安装自带的官方格式化器 |
| `goimports -w .` | ✅ | ✅ | gofmt 的超集，自动加减 import |
| `go fmt ./...` | ✅ | ❌ | go 命令的内置入口，底层调 gofmt |

```bash
# gofmt — 标准格式化，Go 安装自带，无需额外安装
gofmt -w .                  # 格式化当前目录所有 .go 文件
gofmt -w main.go            # 格式化单个文件
gofmt -d .                  # 只显示差异，不写入（dry-run）

# gofmt 配合 find — 格式化整个项目
find . -name "*.go" -exec gofmt -w {} \;

# goimports — 格式化 + 管理 import 行（推荐）
go install golang.org/x/tools/cmd/goimports@latest
goimports -w .              # 格式化 + 缺的 import 自动加，多的自动删

# go fmt — go 命令内置，按包遍历
go fmt ./...                # 等价于 gofmt -l -w
```

#### `gofmt` vs `goimports` 选择

```
日常开发 → goimports（省心，不用手动管 import）
CI/脚本  → gofmt    （只格式化，不影响逻辑）
快速检查 → gofmt -d （看差异但不改文件）
```

`goimports` 本质上就是 `gofmt` 包装了一层 import 管理——格式化结果完全一致。所以如果已经装了 `goimports`，不需要再单独用 `gofmt`。

#### 为什么 Go 能统一格式化？

1. **内置到语言工具链**：`gofmt` 随 Go 一起安装，不是社区选型的结果
2. **没有配置项**：不像 Prettier 有一百个选项，`gofmt` 根本没有配置——Go 团队替你做好了所有风格决策
3. **整个生态一致**：标准库、开源项目、公司代码——全是一个格式
4. **争议终结者**：代码风格问题（tab vs space、大括号换行）不再有讨论空间

> 💡 如果你用 VS Code + Go 扩展，保存时自动 `goimports` 已经配好了（见上一节的 settings.json），写完代码 ⌘+S 就行，不用手动跑命令。

---

[← 上一章：完整开发路径](01-quickstart.md) | [下一章：项目目录结构 →](03-project-structure.md)
