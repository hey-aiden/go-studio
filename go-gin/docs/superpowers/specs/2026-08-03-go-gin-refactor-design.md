# Go-Gin 规范化重构设计

## 目标

将当前实验性的 Gin 项目重构为结构清晰、可直接复用的 Go Web 服务模板。

## 变更范围

### main.go — 只做入口

- 删除内联的 Gin router 创建和路由注册
- 只调用 `router.SetupRouter()` 获取配置好的 router，然后 `Run()`
- import 列表中移除不再直接使用的 `github.com/gin-gonic/gin`

### router/router.go — 关注路由定义

- 函数重命名：`UseHttp()` → `SetupRouter()`，返回 `*gin.Engine`
- 不调用 `Run()`，只负责配置路由和中间件
- 路由加版本化前缀 `/api/v1/`
- 使用 `gin.New()` + 手动加 Logger/Recovery 中间件（更显式，便于学习）

### go.mod — 依赖整理

- `go mod tidy`：将 gin 等直接使用的依赖标记为 direct，清掉未使用的 mongo-driver 等

### 新增文件

- `Makefile`：`run`、`build`、`fmt`、`tidy` 命令
- `.gitignore` 仅当确定项目根目录没有时才加（用户提到上层已有一个）

## 不做

- 配置系统（环境变量/配置文件）
- 自定义 Logger/中间件
- Graceful shutdown
- 测试文件（后续需要时再加）
