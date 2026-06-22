# Go 学习计划文档索引

本目录包含 Go 学习的完整计划和进阶指南，从一周入门到深入实践。

---

## 📚 学习路径

### 阶段 1：一周快速入门（Day 1-7）
**文档**：[01-go-learning-plan.md](01-go-learning-plan.md)

涵盖内容：
- Day 1-2：语法基础、类型系统、流程控制
- Day 3：**Interface、并发、Context** ⭐ 进阶主题
- Day 4：标准库 + 模块管理
- Day 5：Gin 框架入门
- Day 6：GORM + 配置 + 日志
- Day 7：JWT 鉴权 + 部署

**产出**：完整的 Gin + GORM + JWT 项目

---

### 阶段 2：核心特性深入（Day 3 扩展）
**文档**：[02-interface-and-concurrency.md](02-interface-and-concurrency.md)

详细讲解 Go 最有特色的三大核心：
1. **Interface 接口**
   - 隐式实现与 duck typing
   - 类型断言与 Type Switch
   - 接口组合
   - 标准库常用接口

2. **Goroutine 协程**
   - 轻量级并发模型
   - 循环变量捕获陷阱
   - Goroutine 泄漏预防

3. **Channel 通道**
   - 有缓冲 vs 无缓冲
   - Select 多路复用
   - 关闭语义

4. **并发控制**
   - sync.WaitGroup
   - sync.Mutex / RWMutex
   - sync.Once

5. **Context 上下文**
   - 超时控制
   - 取消信号传递
   - 请求范围数据

**实战案例**：
- 并发抓取 URL（限制并发数）
- 生产者-消费者模式
- 超时控制的 HTTP 请求

---

### 阶段 3：质量保证（测试）
**文档**：[03-testing-guide.md](03-testing-guide.md)

1. **测试基础**
   - 测试文件命名与结构
   - 表驱动测试模式
   - 运行与调试

2. **HTTP 测试**
   - httptest 包使用
   - Gin 路由测试
   - 完整 Handler 测试

3. **数据库测试**
   - 内存数据库（SQLite）
   - 事务测试
   - 测试隔离

4. **Mock 与桩**
   - Interface 实现 Mock
   - testify/mock 库
   - 依赖注入测试

5. **基准测试**
   - Benchmark 编写
   - 性能对比
   - 内存分配分析

6. **测试覆盖率**
   - 生成覆盖率报告
   - HTML 可视化
   - 设定覆盖率目标

---

### 阶段 4：性能优化
**文档**：[04-performance-optimization.md](04-performance-optimization.md)

1. **pprof 性能分析**
   - 集成与使用
   - CPU Profile 分析
   - 内存 Profile 分析
   - 可视化工具

2. **CPU 优化**
   - 减少计算
   - 避免反射
   - 字符串拼接优化

3. **内存优化**
   - 预分配 Slice
   - sync.Pool 对象复用
   - 避免内存拷贝
   - 减少 GC 压力

4. **并发优化**
   - Worker Pool 模式
   - errgroup 使用
   - 减少锁竞争
   - 分片锁

5. **I/O 优化**
   - 缓冲 I/O
   - 批量数据库操作
   - HTTP 连接复用

6. **常见陷阱**
   - defer 在循环中
   - 类型转换
   - Map 并发安全
   - 时间操作

---

### 阶段 5：工程化实践
**文档**：[05-engineering-practices.md](05-engineering-practices.md)

1. **依赖注入 Wire**
   - 解决依赖链过长
   - Provider Sets
   - 自动生成代码

2. **API 文档 Swagger**
   - 注解编写
   - 文档生成
   - Gin 集成

3. **配置管理 Viper**
   - YAML 配置文件
   - 环境变量覆盖
   - 结构体映射

4. **日志 Zap**
   - 结构化日志
   - 性能优化
   - Gin 中间件

5. **CI/CD**
   - GitHub Actions
   - GitLab CI
   - 自动化测试与部署

6. **Docker 化**
   - 多阶段构建
   - docker-compose
   - Makefile 自动化

---

### 附录：面试准备
**文档**：[06-interview-questions.md](06-interview-questions.md)

涵盖 Go 高频面试题：
1. **基础语法**：数据类型、defer、new vs make
2. **数据结构**：Slice/Map 底层、扩容机制
3. **并发编程**：Goroutine、Channel、WaitGroup
4. **内存管理**：GC 机制、逃逸分析、栈 vs 堆
5. **接口与反射**：Interface 底层、类型断言
6. **性能优化**：字符串拼接、pprof 使用
7. **Web 开发**：Gin 中间件、GORM N+1 问题
8. **实战编码题**：并发缓存、Worker Pool、交替打印

---

## 🎯 学习建议

### 按顺序学习

```
1. 01-go-learning-plan.md (Day 1-2)
   ↓
2. 02-interface-and-concurrency.md (Day 3 深入)
   ↓
3. 01-go-learning-plan.md (Day 4-7)
   ↓
4. 03-testing-guide.md
   ↓
5. 04-performance-optimization.md
   ↓
6. 05-engineering-practices.md
   ↓
附录. 06-interview-questions.md（面试准备）
```

### 配合 docs 目录使用

plan 目录侧重**学习路径和进阶主题**，docs 目录侧重**参考手册**：

| Plan 目录 | Docs 目录 |
|-----------|----------|
| 学习计划、进阶专题 | 快速参考、实战指南 |
| 适合系统学习 | 适合快速查阅 |
| 01-go-learning-plan.md | quick-start.md |
| 02-interface-and-concurrency.md | gin-basics.md |
| 03-testing-guide.md | error-handling.md |
| 04-performance-optimization.md | project-structure.md |
| 05-engineering-practices.md | build-and-package.md |

### 实战驱动

每个阶段都有配套练习和案例：
- ✅ **边学边练**：每个概念都有代码示例
- ✅ **完整案例**：可运行的实战项目
- ✅ **循序渐进**：从简单到复杂

---

## 📊 文档统计

```
plan/
├── README.md                           # 本文档（索引）
├── 01-go-learning-plan.md              # 一周学习计划（5.2K）
├── 02-interface-and-concurrency.md     # Interface 与并发（13K）
├── 03-testing-guide.md                 # 测试指南（12K）
├── 04-performance-optimization.md      # 性能优化（11K）
├── 05-engineering-practices.md         # 工程化实践（12K）
└── 06-interview-questions.md           # 高频面试题（18K）
```

**总计**：7 个文档，71K 内容

---

## 🔗 相关资源

### 项目文档
- [../docs/](../docs/) - Go/Gin 参考文档
- [../test/](../test/) - 示例代码与练习

### 外部资源
- [Go 官方教程](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Gin 文档](https://gin-gonic.com/docs/)

---

## 💡 使用建议

### 初学者（0-1 周）
1. 先看 `01-go-learning-plan.md` Day 1-2
2. 配合 `../docs/quick-start.md` 搭建环境
3. 完成每日练习

### 入门者（1-4 周）
1. 完成 `01-go-learning-plan.md` 全部内容
2. 深入学习 `02-interface-and-concurrency.md`
3. 阅读 `../docs/gin-basics.md` 和 `error-handling.md`

### 进阶者（1-3 月）
1. 系统学习 `03-testing-guide.md`
2. 优化项目性能 `04-performance-optimization.md`
3. 掌握工程化 `05-engineering-practices.md`
4. 参考 `../docs/project-structure.md` 重构项目

### 求职者（准备面试）
1. 完成前 5 个阶段的学习
2. 精读 `06-interview-questions.md`
3. 刷 LeetCode Go 题目
4. 准备项目经历（突出 Go 特性）

---

## ✅ 学习检查清单

### 基础（1 周）
- [ ] 完成 Day 1-7 所有练习
- [ ] 实现一个完整的 CRUD API
- [ ] 理解 interface、goroutine、channel

### 进阶（1 月）
- [ ] 编写单元测试覆盖率 > 80%
- [ ] 使用 pprof 优化项目性能
- [ ] 集成 Swagger 文档

### 工程化（3 月）
- [ ] 项目使用 Wire 依赖注入
- [ ] 配置 CI/CD 自动化测试
- [ ] Docker 容器化部署
- [ ] 实现一个微服务组件

### 面试准备
- [ ] 掌握 25+ 高频面试题
- [ ] 理解 Slice/Map/Channel 底层
- [ ] 能手写并发缓存、Worker Pool
- [ ] 熟悉 GC 机制和性能优化

---

最后更新：2026-06-18
