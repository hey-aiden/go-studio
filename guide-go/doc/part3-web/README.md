# Part III：Web 开发 —— 从原生到框架

本部分从 `net/http` 开始，逐步过渡到 Gin 框架和 GORM，完成一个完整的 Web 后端项目。

---

## 📖 章节列表

| 章节 | 内容 | 链接 |
|------|------|------|
| 14 | 原生 net/http：不依赖框架写 HTTP 服务 | [阅读](14-net-http.md) |
| 15 | Gin 框架入门：路由、中间件、参数绑定 | [阅读](15-gin-intro.md) |
| 16 | Gin 实战：User CRUD 完整实现 | [阅读](16-gin-crud.md) |
| 17 | GORM + 数据库：连接、迁移、查询 | [阅读](17-gorm-database.md) |

---

## 🎯 学习建议

1. **第 14 章**：先用 `net/http` 写原生服务，理解 `Handler` 接口和路由分发
2. **第 15 章**：用 Gin 重写，体会框架的便利——路由、参数绑定、中间件
3. **第 16 章**：完整 CRUD 实战，从路由设计到响应结构
4. **第 17 章**：接上 GORM，用 SQLite 做持久化

---

## 🔑 核心概念

| 概念 | 说明 |
|------|------|
| `http.Handler` | Go HTTP 的基础接口：`ServeHTTP(w, r)` |
| `http.ServeMux` | 标准路由多路复用器 |
| Gin Router | 高性能路由引擎（基于 radix tree） |
| 中间件（Middleware） | 请求/响应处理链 |
| Context | Gin 的请求上下文，携带参数、响应方法 |
| GORM | Go 最流行的 ORM，AutoMigrate + 链式查询 |

---

## 💡 推荐阅读顺序

按顺序读——每章都建立在前一章之上：

1. 14 → 理解原生 HTTP
2. 15 → 过渡到 Gin
3. 16 → CRUD 实战
4. 17 → 数据库持久化

---

[← 返回主页](../README.md) | [下一章：原生 net/http →](14-net-http.md)
