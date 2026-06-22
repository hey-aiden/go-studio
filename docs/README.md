# gin-serve 项目文档

## 目录

### 入门指南
- [快速开始](quick-start.md) - Go 开发环境配置、goenv 版本管理、IDE 设置
- [Gin 框架基础](gin-basics.md) - Gin 路由、请求处理、响应、中间件、实战案例

### 核心概念
- [编译与包管理](build-and-package.md) - Go 编译原理、模块管理、交叉编译、依赖管理
- [项目结构最佳实践](project-structure.md) - 标准项目布局、分层架构、依赖注入
- [错误处理指南](error-handling.md) - Go 错误处理机制、错误包装、Web 应用错误处理

### 学习计划
📖 **完整的学习路径和进阶指南已移至 [plan 目录](../plan/)**

包含：
- [01-一周学习计划](../plan/01-go-learning-plan.md) - Day 1 到 Day 7 系统学习路径
- [02-Interface 与并发编程](../plan/02-interface-and-concurrency.md) - Day 3 深入：Go 核心特性
- [03-测试完整指南](../plan/03-testing-guide.md) - 单元测试、HTTP 测试、Mock、基准测试
- [04-性能优化指南](../plan/04-performance-optimization.md) - pprof、CPU/内存优化、并发优化
- [05-工程化实践](../plan/05-engineering-practices.md) - Wire、Swagger、Viper、CI/CD、Docker

---

## 快速导航

### 🚀 刚开始学 Go？
1. [快速开始](quick-start.md) - 安装配置 Go 环境
2. [一周学习计划](../plan/01-go-learning-plan.md) - 系统学习路径（推荐！）

### 🌐 开始用 Gin 开发？
1. [Gin 框架基础](gin-basics.md) - 路由、请求处理、中间件
2. [项目结构最佳实践](project-structure.md) - 如何组织你的代码
3. [错误处理指南](error-handling.md) - 优雅地处理错误

### 📚 深入学习 Go？
前往 **[plan 目录](../plan/)** 查看完整学习路径：
- 02-Interface 与并发编程（Go 核心特性）
- 03-测试完整指南
- 04-性能优化指南
- 05-工程化实践

### 🛠️ 准备部署？
1. [编译与包管理](build-and-package.md) - 编译优化、交叉编译
2. [工程化实践](../plan/05-engineering-practices.md) - CI/CD、Docker
3. 查看项目 Makefile - 一键编译脚本

---

## 项目信息

- **项目名称**：gin-serve
- **Go 版本**：1.25.0
- **框架**：Gin v1.12.0
- **模块路径**：`gin-serve`

---

## 文档说明

### 文档结构

```
docs/                           # 参考文档（快速查阅）
├── README.md                   # 文档索引
├── quick-start.md              # 快速开始
├── gin-basics.md               # Gin 基础
├── build-and-package.md        # 编译打包
├── project-structure.md        # 项目结构
├── error-handling.md           # 错误处理
└── array-vs-slice.md           # Array vs Slice

plan/                           # 学习计划（系统学习）
├── README.md                   # 学习路径索引
├── 01-go-learning-plan.md      # 一周学习计划
├── 02-interface-and-concurrency.md  # Interface 与并发
├── 03-testing-guide.md         # 测试指南
├── 04-performance-optimization.md   # 性能优化
└── 05-engineering-practices.md      # 工程化实践
```

**使用建议**：
- **快速查阅**：在 `docs/` 目录查找
- **系统学习**：跟随 `plan/` 目录路径

### 学习路径建议

```mermaid
graph TD
    A[快速开始] --> B[一周学习计划 Day 1-2]
    B --> C[Interface 与并发 Day 3]
    C --> D[一周学习计划 Day 4-7]
    D --> E[Gin 框架基础]
    E --> F[项目结构 + 错误处理]
    F --> G[测试指南]
    G --> H[性能优化]
    H --> I[工程化实践]
    
    style B fill:#e1f5fe
    style C fill:#e1f5fe
    style D fill:#e1f5fe
    style G fill:#fff3e0
    style H fill:#fff3e0
    style I fill:#fff3e0
```

📘 蓝色：基础学习（plan 目录）  
📙 橙色：进阶实践（plan 目录）  
📗 绿色：参考文档（docs 目录）

---

## 贡献指南

欢迎补充和完善文档：

1. **发现错误**：直接修改并提交
2. **添加内容**：保持文档风格一致
3. **新增文档**：更新本 README.md 的目录

---

## 外部资源

### 官方文档
- [Go 官方文档](https://go.dev/doc/)
- [Gin 官方文档](https://gin-gonic.com/docs/)
- [GORM 文档](https://gorm.io/)

### 学习资源
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go 语言圣经](https://gopl-zh.github.io/)

### 社区
- [Go Forum](https://forum.golangbridge.org/)
- [Go Reddit](https://www.reddit.com/r/golang/)
- [Gin GitHub](https://github.com/gin-gonic/gin)

---

## 更新日志

- **2026-06-18**：重构文档结构
  - 创建 `plan/` 目录存放学习计划和进阶主题
  - 将系统学习内容移至 `plan/`（一周计划、Interface/并发、测试、性能、工程化）
  - `docs/` 专注于快速参考和实战指南
  - 新增 `plan/README.md` 提供完整学习路径
- **2026-06-18**：新增进阶主题文档
  - Interface 与并发编程完整指南
  - 测试完整指南（单元测试、HTTP 测试、Mock）
  - 性能优化指南（pprof、CPU/内存优化）
  - 工程化实践（Wire、Swagger、Viper、Zap、CI/CD）
- **2026-06-17**：创建完整文档体系
  - 新增 Gin 框架基础教程
  - 新增项目结构最佳实践
  - 新增错误处理完整指南
  - 扩展编译与包管理文档
  - 创建文档索引

---

## 许可

本文档与代码共享相同许可。
