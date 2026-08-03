# Go 中 Array 和 Slice 的区别与设计动机

初始值有长度的是Array，初始值无长度的是Slice

## 核心区别对比

| 维度 | Array（数组） | Slice（切片） |
|------|--------------|--------------|
| **长度** | 固定，编译期确定 | 动态，运行时可变 |
| **类型组成** | `[n]T` 长度是类型的一部分 | `[]T` 长度不是类型的一部分 |
| **值语义** | 值类型，赋值/传参会完整拷贝 | 引用类型（底层是结构体指针） |
| **零值** | 所有元素为元素类型的零值 | `nil`（未初始化） |
| **内存分配** | 栈上分配（小数组） | 底层数组在堆上，slice header 在栈 |
| **能否扩容** | 不能 | 可以通过 `append` 自动扩容 |
| **使用场景** | 固定大小的集合（如坐标、RGB） | 绝大多数场景的动态列表 |

---

## 详细说明

### 1. Array：编译期固定长度的值类型

```go
// 声明
var arr1 [5]int              // [0 0 0 0 0]
arr2 := [3]string{"a", "b"}  // ["a" "b" ""]
arr3 := [...]int{1, 2, 3}    // 编译器推导长度为 3

// 长度是类型的一部分
var a [3]int
var b [4]int
// a = b  // 编译错误：cannot use b (type [4]int) as type [3]int

// 值拷贝
arr4 := arr3  // 完整拷贝 3 个元素
arr4[0] = 999
fmt.Println(arr3[0])  // 仍是 1，arr3 不受影响
```

**特点**：
- 长度固定后不能改变
- 赋值或传参会触发完整拷贝（大数组性能差）
- 很少直接使用，更多作为 slice 的底层存储

---

### 2. Slice：动态长度的引用类型

```go
// 声明
var s1 []int             // nil slice，len=0 cap=0
s2 := []int{}            // 空 slice，len=0 cap=0，但不是 nil
s3 := []int{1, 2, 3}     // len=3 cap=3
s4 := make([]int, 5, 10) // len=5 cap=10，前 5 个元素初始化为 0

// 基于数组创建 slice
arr := [5]int{1, 2, 3, 4, 5}
s5 := arr[1:4]  // [2 3 4]，底层共享 arr 的内存

// 引用语义
s6 := s5
s6[0] = 999
fmt.Println(s5[0])  // 999，s5 也被修改了
```

**底层结构**（runtime/slice.go）：
```go
type slice struct {
    array unsafe.Pointer  // 指向底层数组的指针
    len   int             // 当前长度
    cap   int             // 容量（底层数组长度）
}
```

---

## 为什么需要两种数据类型？

### Array 的存在理由

1. **性能敏感场景**：小数组在栈上分配，访问速度快于堆上的 slice
   ```go
   // 坐标点用 array 更高效
   type Point struct {
       coords [3]float64  // x, y, z
   }
   ```

2. **固定大小的语义约束**：编译期保证长度，防止运行时越界
   ```go
   var colorRGB [3]uint8  // RGB 必须是 3 个分量
   var matrix [4][4]float64  // 4x4 矩阵
   ```

3. **值语义的安全性**：需要完整拷贝、避免共享状态
   ```go
   func resetBuffer(buf [1024]byte) {
       // buf 是拷贝，不会影响外部
   }
   ```

4. **作为 slice 的底层存储**：slice 必须基于某个数组，array 提供了这个基础设施

---

### Slice 的存在理由

1. **动态扩容**：绝大多数业务场景下集合长度不固定
   ```go
   users := []User{}
   for row := range db.Query() {
       users = append(users, row)  // 自动扩容
   }
   ```

2. **避免大数组拷贝**：传参时只拷贝 24 字节的 slice header，而非整个数组
   ```go
   // 假设有百万级数组
   func process(data []int) {  // 只拷贝指针+len+cap
       // 高效访问 data
   }
   ```

3. **灵活的切片操作**：零拷贝地创建子序列
   ```go
   data := []int{1, 2, 3, 4, 5}
   head := data[:3]   // [1 2 3]
   tail := data[3:]   // [4 5]
   mid := data[1:4]   // [2 3 4]
   ```

4. **统一的容器接口**：所有 `[]T` 共享相同的操作（range、len、append），而 `[3]T` 和 `[4]T` 是不同类型

---

## 常见误区与陷阱

### 误区 1：slice 是"轻量"的，可以随意传递

**真相**：slice 共享底层数组，修改会影响其他引用者。

```go
func modifySlice(s []int) {
    s[0] = 999  // 修改了底层数组
}

data := []int{1, 2, 3}
modifySlice(data)
fmt.Println(data[0])  // 999（被改了！）
```

**解决**：需要隔离时显式拷贝
```go
func safeModify(s []int) {
    copied := make([]int, len(s))
    copy(copied, s)
    copied[0] = 999
}
```

---

### 误区 2：append 总是在原地扩容

**真相**：容量不足时会分配新数组，原引用失效。

```go
s1 := []int{1, 2, 3}
s2 := s1
s1 = append(s1, 4, 5, 6, 7)  // 触发扩容，s1 指向新数组
s2[0] = 999
fmt.Println(s1[0])  // 1（s1 和 s2 已经不共享底层数组）
```

---

### 误区 3：`var s []int` 和 `s := []int{}` 一样

**不完全一样**：前者是 `nil`，后者是空但非 `nil`。

```go
var s1 []int
s2 := []int{}

fmt.Println(s1 == nil)  // true
fmt.Println(s2 == nil)  // false

json.Marshal(s1)  // "null"
json.Marshal(s2)  // "[]"
```

**建议**：判断 slice 是否为空用 `len(s) == 0`，而非 `s == nil`。

---

## 设计哲学

Go 的设计目标是"简单但不简陋"：

- **Array** 对应 C 的数组，提供底层的性能和安全性
- **Slice** 对应其他语言的动态数组（Python list、Java ArrayList），但开销更低（24 字节 header + 共享底层数组）

两者分工明确：
- 99% 的场景用 **slice**（动态、方便）
- 1% 的场景用 **array**（固定大小、值语义、性能极致）

这种设计避免了其他语言的问题：
- Java：基本类型数组 `int[]` 和对象数组 `Object[]` 割裂
- Python：list 内部是动态数组 + 指针数组，开销大
- C++：`std::vector` 封装过度，array 和 vector 不兼容

Go 的方案更接近"零成本抽象"：slice 只是在 array 上包了一层薄薄的元数据。

---

## 实践建议

1. **默认用 slice**：除非有明确理由（固定大小的值语义），否则总是用 `[]T`
2. **预分配容量**：已知大小时用 `make([]T, 0, n)` 避免多次扩容
3. **小心共享**：传递 slice 后修改元素会影响所有引用者，需要隔离时用 `copy`
4. **避免 slice 泄漏**：切片保留了对整个底层数组的引用，小心内存泄漏
   ```go
   // 错误：保留了整个 1GB 数组
   func getHeader(data []byte) []byte {
       return data[:100]
   }
   
   // 正确：只保留需要的部分
   func getHeader(data []byte) []byte {
       header := make([]byte, 100)
       copy(header, data[:100])
       return header
   }
   ```

---

## 扩展阅读

- [Go Slices: usage and internals](https://go.dev/blog/slices-intro)
- [Arrays, slices (and strings): The mechanics of 'append'](https://go.dev/blog/slices)
- [runtime/slice.go](https://github.com/golang/go/blob/master/src/runtime/slice.go) 源码
