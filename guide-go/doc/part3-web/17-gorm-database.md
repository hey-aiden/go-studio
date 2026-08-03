# GORM + 数据库：连接、迁移、查询

> 📖 本章把第 16 章的内存存储换成 SQLite 数据库，用 GORM 做 ORM。GORM 是 Go 最流行的 ORM，提供了 AutoMigrate、链式查询、Preload 关联等功能。

### 17.1 安装 GORM + SQLite

```bash
go get gorm.io/gorm
go get gorm.io/driver/sqlite      # SQLite
# 或用 MySQL：
# go get gorm.io/driver/mysql
# 或用 PostgreSQL：
# go get gorm.io/driver/postgres
```

---

### 17.2 定义 Model

```go
// model/user.go
package model

import "time"

type User struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"size:100;not null;index"`
    Email     string    `gorm:"size:255;uniqueIndex;not null"`
    Age       int       `gorm:"default:0"`
    CreatedAt time.Time
    UpdatedAt time.Time
}

// GORM 约定：
// - ID 字段默认是主键
// - CreatedAt / UpdatedAt 自动管理时间
// - 表名默认是 struct 名的 snake_case 复数 → users
// - 列名默认是字段名的 snake_case → created_at
```

#### 常用 GORM Tag

| Tag | 说明 |
|-----|------|
| `primaryKey` | 主键 |
| `uniqueIndex` | 唯一索引 |
| `index` | 普通索引 |
| `not null` | 非空 |
| `default:0` | 默认值 |
| `size:100` | 字段长度 |
| `type:text` | 指定数据库类型 |
| `-` | 忽略此字段（不存到数据库） |
| `foreignKey:UserID` | 外键关联 |

---

### 17.3 连接数据库 + AutoMigrate

```go
// database/database.go
package database

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "github.com/yourname/app/model"
)

var DB *gorm.DB

func Connect(dsn string) error {
    var err error
    DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
        // 可选配置
    })
    if err != nil {
        return err
    }

    // 自动迁移 — 根据 struct 创建/更新表结构
    return DB.AutoMigrate(&model.User{})
}
```

> `AutoMigrate` 会**创建表、添加缺失的列和索引，但不会删除已有列或修改列类型**。生产环境建议用专门的迁移工具（如 `golang-migrate`）而不是 AutoMigrate。

---

### 17.4 CRUD 操作

#### Create

```go
func CreateUser(db *gorm.DB, user *User) error {
    result := db.Create(user)
    return result.Error
}

// 批量创建
users := []User{{Name: "Alice"}, {Name: "Bob"}}
db.Create(&users)

// 只插入指定字段
db.Select("Name", "Age").Create(&user)

// 忽略指定字段
db.Omit("CreatedAt").Create(&user)
```

#### Read

```go
// 主键查询
var user User
db.First(&user, 1)                     // SELECT * FROM users WHERE id = 1
db.First(&user, "email = ?", "a@b.com") // 按条件查第一条

// 查询所有
var users []User
db.Find(&users)                         // SELECT * FROM users

// 条件查询
db.Where("name = ?", "Alice").Find(&users)
db.Where("age > ?", 18).Find(&users)
db.Where("name LIKE ?", "%Ali%").Find(&users)

// IN 查询
db.Where("age IN ?", []int{20, 30, 40}).Find(&users)

// AND / OR
db.Where("name = ? AND age > ?", "Alice", 18).Find(&users)
db.Where("name = ?", "Alice").Or("name = ?", "Bob").Find(&users)

// 分页
db.Limit(10).Offset(20).Find(&users)     // 跳过 20 条，取 10 条

// 排序
db.Order("created_at desc").Find(&users)
db.Order("age desc, name asc").Find(&users)

// 检查是否存在
result := db.First(&user, "email = ?", email)
if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    // 不存在
}

// 计数
var count int64
db.Model(&User{}).Where("age > ?", 18).Count(&count)
```

#### Update

```go
// 更新单个字段
db.Model(&user).Update("age", 31)

// 更新多个字段（struct 方式，零值字段会被忽略）
db.Model(&user).Updates(User{Name: "New Name", Age: 0})   // Age=0 被忽略！

// 更新多个字段（map 方式，零值不会被忽略）
db.Model(&user).Updates(map[string]any{
    "name": "New Name",
    "age": 0,    // 确实更新为 0
})

// 批量更新
db.Model(&User{}).Where("age > ?", 60).Update("status", "senior")
```

> ⚠️ `Updates` 用 struct 时会跳过零值字段。想更新为零值（`""`, `0`, `false`），用 `map` 或 `Select`。

#### Delete

```go
// 软删除（如果 model 有 DeletedAt gorm.DeletedAt 字段）
db.Delete(&user)         // 设置 DeletedAt，不真正删记录

// 硬删除
db.Unscoped().Delete(&user)

// 批量删除
db.Where("age < ?", 18).Delete(&User{})
```

---

### 17.5 改造 UserService — 内存 → GORM

```go
// service/user.go
package service

import (
    "errors"

    "gorm.io/gorm"
    "github.com/yourname/app/model"
)

var (
    ErrNotFound     = errors.New("user not found")
    ErrEmailExists  = errors.New("email already exists")
)

type UserService struct {
    db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
    return &UserService{db: db}
}

func (s *UserService) Create(req model.CreateUserRequest) (*model.User, error) {
    // 检查邮箱唯一性 — GORM uniqueIndex 也会捕获，但可以先做检查给友好报错
    var count int64
    s.db.Model(&model.User{}).Where("email = ?", req.Email).Count(&count)
    if count > 0 {
        return nil, ErrEmailExists
    }

    user := model.User{
        Name:  req.Name,
        Email: req.Email,
        Age:   req.Age,
    }
    if err := s.db.Create(&user).Error; err != nil {
        return nil, err
    }
    return &user, nil
}

func (s *UserService) Get(id uint) (*model.User, error) {
    var user model.User
    if err := s.db.First(&user, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, ErrNotFound
        }
        return nil, err
    }
    return &user, nil
}

func (s *UserService) List(query model.ListUsersQuery) ([]model.User, int64, error) {
    var users []model.User
    var total int64

    q := s.db.Model(&model.User{})

    // 模糊查询
    if query.Name != "" {
        q = q.Where("name LIKE ?", "%"+query.Name+"%")
    }

    // 计数
    q.Count(&total)

    // 排序
    if query.SortBy != "" {
        q = q.Order(query.SortBy)
    } else {
        q = q.Order("id ASC")
    }

    // 分页
    if query.Page == 0 {
        query.Page = 1
    }
    if query.Size == 0 {
        query.Size = 10
    }
    offset := (query.Page - 1) * query.Size
    q = q.Offset(offset).Limit(query.Size)

    if err := q.Find(&users).Error; err != nil {
        return nil, 0, err
    }

    return users, total, nil
}

func (s *UserService) Update(id uint, req model.UpdateUserRequest) (*model.User, error) {
    var user model.User
    if err := s.db.First(&user, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, ErrNotFound
        }
        return nil, err
    }

    // 用 Updates + map 以处理零值更新
    updates := map[string]any{}
    if req.Name != nil {
        updates["name"] = *req.Name
    }
    if req.Email != nil {
        // 检查邮箱唯一性
        var count int64
        s.db.Model(&model.User{}).Where("email = ? AND id != ?", *req.Email, id).Count(&count)
        if count > 0 {
            return nil, ErrEmailExists
        }
        updates["email"] = *req.Email
    }
    if req.Age != nil {
        updates["age"] = *req.Age
    }

    if err := s.db.Model(&user).Updates(updates).Error; err != nil {
        return nil, err
    }
    // 重新查询以获取更新后的数据
    s.db.First(&user, id)
    return &user, nil
}

func (s *UserService) Delete(id uint) error {
    result := s.db.Delete(&model.User{}, id)
    if result.RowsAffected == 0 {
        return ErrNotFound
    }
    return result.Error
}
```

---

### 17.6 组装到 main.go

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/yourname/app/database"
    "github.com/yourname/app/handler"
    "github.com/yourname/app/service"
)

func main() {
    // 连接数据库
    if err := database.Connect("app.db"); err != nil {
        panic("failed to connect database: " + err.Error())
    }

    r := gin.Default()

    // 初始化依赖
    userSvc := service.NewUserService(database.DB)
    userHandler := handler.NewUserHandler(userSvc)

    // 注册路由
    api := r.Group("/api/v1")
    userHandler.Register(api)

    r.Run(":8080")
}
```

---

### 17.7 GORM 进阶提示

#### 关联查询（Preload）

```go
type User struct {
    ID      uint
    Name    string
    Orders  []Order `gorm:"foreignKey:UserID"`
}

type Order struct {
    ID     uint
    UserID uint
    Amount float64
}

// 查询用户时带上所有订单
db.Preload("Orders").Find(&users)

// 带条件的 Preload
db.Preload("Orders", "amount > ?", 100).Find(&users)
```

#### 事务

```go
err := db.Transaction(func(tx *gorm.DB) error {
    if err := tx.Create(&user).Error; err != nil {
        return err   // 回滚
    }
    if err := tx.Create(&order).Error; err != nil {
        return err   // 回滚
    }
    return nil       // 提交
})
```

#### 使用 context（传递超时和取消）

```go
func (s *UserService) Get(ctx context.Context, id uint) (*model.User, error) {
    var user model.User
    if err := s.db.WithContext(ctx).First(&user, id).Error; err != nil {
        // ctx 超时或取消时，查询会中断
    }
}
```

---

本节要点：

- `db.AutoMigrate(&model.User{})` 自动建表
- 查询：`First` / `Find` / `Where` / `Limit` / `Offset` / `Order`
- `Updates` 用 struct 跳过零值，用 map 更新零值
- `db.Transaction` 处理事务
- `db.WithContext(ctx)` 传递 context 以支持超时取消
- Handler 层不需要改——Service 接口不变，只是实现从内存换成了数据库

---

[← 上一章：Gin CRUD 实战](16-gin-crud.md) | [← 返回 Part III 目录](README.md) | [下一章：速查表 →](../part4-appendix/18-cheatsheet.md)
