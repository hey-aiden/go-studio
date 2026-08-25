# 包与模块：导入、导出、依赖管理

> 📖 本章讲解 Go 的包系统和模块导入机制——Go 的可见性由首字母大小写决定，这是与其他语言最大的区别之一。

### 4.1 包（Package）基础

Go 的每一个 `.go` 文件开头必须声明所属的包：

```go
// user.go
package handler    // 这个文件属于 handler 包

// main.go
package main       // 这个文件是程序入口
```

**关键规则：**

| 规则 | 说明 |
|------|------|
| 同目录同包 | 同一个目录下的所有 `.go` 文件必须声明为同一个 package |
| 包名 = 目录名 | `handler/user.go` 的第一行必须是 `package handler` |
| 一个 `main` 包 | 可执行程序必须有一个 `package main`，其中包含 `func main()` |
| 测试文件例外 | `*_test.go` 可以使用 `package xxx_test`（外部测试包） |

> ⚠️ **常见坑：不要把 `.go` 文件名起得和子包目录名一样**
> 
> ```
> // ❌ 危险——gopls 容易混淆
> myproject/
> ├── main.go           ← package main
> ├── calculate.go      ← package main（文件名和下面的目录重名！）
> └── calculate/
>     └── calculate.go  ← package calculate
> ```
> 
> 虽然 `go build` 能通过（因为 Go 按 `package` 声明而不是文件名来分组），但 IDE（gopls）在处理符号解析时容易把 `calculate.go`（文件）和 `calculate/`（目录/包）搞混，产生误报。**如果需要一个叫 `calculate` 的子包，就不要在根目录放一个叫 `calculate.go` 的文件。**

#### 包名 vs 目录名：一定要一样吗？

Go 编译器**不强制**包名与文件夹名相同——import 路径由文件夹名决定，代码中使用的是 package 名。但**强烈建议保持一致**，否则会让调用方困惑：

```go
// 假设目录叫 helper/，但 package 名叫 utils
import "my-project/helper"   // import 路径跟着目录走

func main() {
    utils.DoSomething()      // 调用时却用 package 名——两套名字，谁看了都懵
}
```

编译器不会报错，但 `go vet` 会提示，Go 风格指南也建议保持一致。

**什么情况下才会不一致？** 只有少量合理场景：

| 场景 | 目录名 | package 名 | 原因 |
|------|--------|-----------|------|
| 测试包 | `user/` | `user_test` | 外部测试包，不污染被测包的 namespace |
| import 路径含版本号 | `v2/` | `mypkg` | 避免调用时写成 `v2.Func()`，用别名 `import v2 "pkg/v2"` |
| 命令入口 | `cmd/server/` | `main` | `main` 包只能叫 `main`，不能叫 `server` |

**结论：除非有明确的理由，否则让 package 名 = 目录名。**

---

### 4.2 Import 导入

```go
// main.go
package main

import (
    "fmt"                                    // 标准库
    "net/http"                               // 标准库子包

    "github.com/gin-gonic/gin"               // 第三方包
    "github.com/yourname/my-project/handler"  // 本地包
)
```

#### Import 路径规则

```go
import "fmt"                               // → GOROOT/src/fmt
import "github.com/gin-gonic/gin"          // → GOMODCACHE/github.com/gin-gonic/gin@v1.10.0/
import "github.com/yourname/proj/handler"  // → 当前 go.mod 的 module 名 + /handler
```

**核心：`go.mod` 中的 `module` 行决定了本地 import 的前缀。**

```
// go.mod
module github.com/yourname/my-project     ← 这是 import 的根路径

// 导入本地包
import "github.com/yourname/my-project/handler"    // 指向 ./handler/
```

**举个具体例子：**

```
go-guide/                  ← 项目根目录（go.mod 声明 module go-guide）
├── go.mod                 ← module go-guide
├── main.go                ← package main，入口
└── calculate/
    └── calculate.go       ← package calculate，提供 Sum() 函数
```

```go
// go.mod
module go-guide              // ← 模块名不一定是 github.com/...，简单项目随便起

go 1.25.0
```

```go
// main.go
package main

import (
    "fmt"
    "go-guide/calculate"     // ← 本地包：<模块名>/<子包路径>
)

func main() {
    fmt.Println(calculate.Sum(1, 2))   // 输出：3
}
```

```go
// calculate/calculate.go
package calculate

func Sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

这个例子里：
- **模块名** 是 `go-guide`（`go mod init go-guide` 生成的）
- **目录** 是 `calculate/`
- **import 路径** 拼起来就是 `go-guide/calculate`
- **调用时** 用包名 `calculate.Sum()`，不是目录名也不是模块名

> ⚠️ **本地包的 import 路径由 module 名决定，不是文件系统的相对路径**。不能写 `import "./handler"`——Go 不允许相对 import。

---

### 4.3 可见性：首字母大小写

Go 没有 `public` / `private` / `protected` 关键字。**首字母大小写就是可见性控制。**

```go
package user

// 首字母大写 = 导出（public），包外可见
var DefaultName = "Alice"
func GetUser(id int) *User { ... }
type User struct {
    Name string  // 导出字段
    age  int     // 私有字段
}

// 首字母小写 = 私有（package-private），只能在当前包内使用
var internalCounter = 0
func validateEmail(email string) bool { ... }
```

```go
// 在另一个包中
package main

import "github.com/yourname/proj/user"

func main() {
    fmt.Println(user.DefaultName)    // ✅ 大写，可以访问
    u := user.GetUser(1)             // ✅ 大写，可以访问
    fmt.Println(u.Name)              // ✅ 大写字段
    
    // fmt.Println(u.age)            // ❌ 编译错误！小写字段不可访问
    // user.validateEmail("a@b")     // ❌ 编译错误！小写函数不可访问
}
```

> 跟 Python 的 `_` 前缀、JS 的 `#` 私有字段不同，Go 的大小写可见性是**编译器强制**的，不是约定。

---

### 4.4 Import 的各种写法

```go
import (
    // ① 普通导入 — 用包名调用
    "fmt"
    // 使用: fmt.Println(...)

    // ② 别名导入 — 包名冲突或太长时使用
    pb "github.com/myorg/my-project/api/v1/proto/user"
    myfmt "github.com/myorg/custom-fmt"
    // 使用: pb.User{}, myfmt.Println(...)

    // ③ 导入到当前命名空间 — 谨慎使用，容易搞混
    . "github.com/something/utils"
    // 使用: 直接用 utils 里的函数，不需要 utils.Fn()

    // ④ 副作用导入 — 只执行 init()，不调用任何函数
    _ "github.com/go-sql-driver/mysql"
    // mysql 包的 init() 会注册数据库驱动，但我们不直接调用它
)
```

> ⚠️ Go 不允许 `import` 了但不用——编译器直接报错。这是故意的，保持代码干净。所以 `goimports` 工具很实用：自动添加你需要的 import，删除你没用的。

---

### 4.5 `init()` 函数

每个包可以有一个或多个 `init()` 函数，在 `main()` 之前自动执行：

```go
package config

import "fmt"

func init() {
    fmt.Println("config 包初始化")
    // 加载配置文件...
}
```

执行顺序：被导入包的 `init()` → 当前包的 `init()` → `main()`。

> `init()` 的执行顺序由 import 依赖图决定。尽量不要依赖 init 的顺序——如果两个包相互依赖，编译不过。

---

### 4.6 模块版本管理

```bash
# 查看所有依赖和可用更新
go list -m -u all

# 升级依赖到最新小版本
go get -u github.com/gin-gonic/gin

# 升级所有直接依赖
go get -u ./...

# 降级/指定版本
go get github.com/gin-gonic/gin@v1.9.0

# 移除不用和补齐缺失的依赖
go mod tidy
```

#### 语义版本与 `+incompatible`

```
github.com/foo/bar v2.0.0+incompatible
                              ↑
                     这个包用了 v2 但 module 路径没改，Go 标记为 incompatible
```

Go Modules 要求：主版本 ≥2 时，module 路径必须带 `/v2`：

```
github.com/foo/bar          → v1.x.x
github.com/foo/bar/v2       → v2.x.x
github.com/foo/bar/v3       → v3.x.x
```

如果作者没遵循这个规则（路径没加 `/vN`），`go get` 会加 `+incompatible` 标记。

---

### 4.7 vs Python / JS 对照

| | Go | Python | JavaScript |
|------|----|--------|-------------|
| 导入语法 | `import "pkg"` | `import pkg` | `import pkg from "pkg"` |
| 本地导入 | `import "module/path/pkg"` | `from .module import pkg` | `import "./pkg"` |
| 可见性 | 首字母大小写（编译器强制） | `_` 约定 | `export` 关键字 |
| 导入不用 | ❌ 编译错误 | ⚠️ Lint 警告 | ⚠️ Lint 警告 |
| 副作用导入 | `import _ "pkg"` | `import pkg`（自动执行顶层代码） | `import "pkg"`（自动执行模块顶层代码） |
| 别名 | `import alias "pkg"` | `import pkg as alias` | `import * as alias from "pkg"` |
| 循环导入 | ❌ 编译错误 | ⚠️ 可能运行时出错 | ⚠️ 可能返回不完整对象 |

---

[← 上一章：项目目录结构](03-project-structure.md) | [下一章：编译、构建与部署 →](05-build-deploy.md)
