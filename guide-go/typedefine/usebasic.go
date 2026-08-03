package typedefine

import (
	"fmt"
	"math"
)

// 全局变量
var BasicNum int

func UseBasic() {
	fmt.Println("类型使用")

	// 基本类型
	// useBasic()

	fmt.Println("全局变量的BasicNum: ", BasicNum)
	BasicNum = 100

	// 数组
	// useArray()

	// 切片
	useSlice()

	// map
	useMap()

	// 泛型
	useGeneric()

}

func useBasic() {
	var num1 int = 2
	fmt.Println(num1)
	// math.Abs 只接收 float64，Go 没有隐式类型转换，必须显式 float64()
	fmt.Println(math.Abs(float64(num1-3)) > 0)
	// 浮点数计算: Go 的设计哲学是类型必须明确，不会偷偷帮你把 int 转成 float64，避免精度丢失这类隐性 bug
	fmt.Println("浮点数计算:", math.Abs(float64(num1)-3.14) > 0)
	// 整数绝对值其实不需要 math 包，一行 if 就够：
	// n := num1 - 3; if n < 0 { n = -n }
	// Go 标准库没有整数 Abs，因为太简单不值得进标准库

	var str1 string = "hello"
	fmt.Println(str1)
	str2 := "world"
	fmt.Println(str2)

	var bool1 bool = true
	fmt.Println(bool1)

	var float1 float64 = 3.14
	fmt.Println(float1)
}

// Go 中 array（数组）是 [N]T — 方括号里有数字，长度固定，值类型
func useArray() {
	list1 := [3]int{1, 2, 3}
	fmt.Println("数组list1: ", list1)
	list1[0] = 0
	fmt.Println("数组list1 - update: ", list1)
	// var i int
	// for i = 0; i < len(list1); i++ {
	// 	fmt.Println(i, list1[i])
	// }
	for k, v := range list1 {
		fmt.Println("list1 loop: ", k, v)
	}

	// 多维数组：[2][2]int 每一行是 [2]int（值类型），range 时 v 是整行副本
	list2 := [2][2]int{{0, 1}, {1, 2}}
	fmt.Println("多维数组list2: ", list2)
	for k, v := range list2 {
		fmt.Println(k, v)
		v[0] = 3          // ❌ 不生效！v 是 [2]int 的副本（值拷贝），改了也不影响原数组
		list2[k][0] = 666 // ✅ 通过索引直接改原数组，生效
		// 注意：如果是 [][]int（二维切片），则 v 是 slice 头，共享底层数组，v[0]=3 会生效
	}
	fmt.Println("多维数组list2: ", list2[0], list2[1])

}

// Go 中 slice（切片）是 []T — 方括号里没数字，长度可变，日常主力； 切片是对数组的抽象
// 数组（array）是真正存数据的容器；切片（slice）是描述一段数组的数据结构
func useSlice() {
	// slice（切片）= 动态数组，对标 Python list / JS Array
	// 底层结构是一个 24 字节的 header：{指针 ptr, 长度 len, 容量 cap}
	// ptr → 指向底层数组，len → 当前元素数，cap → 底层数组总容量

	// 方式一：字面量创建，len=3, cap=3（底层数组正好装满）
	s1 := []int{1, 2, 3}
	fmt.Println(s1, len(s1), cap(s1))

	// 方式二：make 创建 — make 只能创建 slice/map/chan，不能创建数组
	// make([]T, len, cap)：cap 不写时默认等于 len
	s2 := make([]int, 3, 5) // len=3, cap=5，预留 2 个空位给 append
	fmt.Println(s2, len(s2), cap(s2))

	// 数组的 cap 永远等于 len（因为长度编译时就固定了，没有"预留空间"的概念）
	arr := [4]int{1, 2, 3, 4}
	fmt.Println("数组:", arr, "len:", len(arr), "cap:", cap(arr)) // cap 永远是 4

	// slice1 虽然是切片（[]T），但创建方式等价于列举固定元素

	// arr1 := [3]string{"apple", "banana", "cherry"} // 这才是数组，[3] 不是 []3
	slice1 := []string{"apple", "banana", "cherry"} // 这是 slice
	fmt.Println(slice1[0], len(slice1))
	// 遍历的是数字 len(slice1)
	for i := range len(slice1) {
		fmt.Println("看看打印的下标吗：", i)
	}
	// 遍历的是切片 slice1
	for k, v := range slice1 {
		fmt.Println("直接修改v是不生效的", k, v)
		// v = "empty"
		slice1[k] = "empty" // 通过索引修改
	}
	fmt.Println("slice1更新后的值: ", slice1)

	list2 := []int{1, 2, 3, 4}

	// var i int
	// for i = 0; i < len(list2); i++ {
	// 	list2[i] += i
	// }
	// 使用 range 语法糖；不需要提前声明 var i int
	for i := range len(list2) {
		list2[i] += i
	}

	fmt.Println("list2: ", list2)

	// 二维切片（slice of slices）
	// 注意：[][]int 两对方括号都没数字，所以是切片套切片，不是数组
	multiList := [][]int{}
	list3 := []int{1, 2, 3, 4, 5}
	list4 := []int{6, 7, 8, 9, 0}

	// ❌ 直接 append：只拷贝 slice 头（ptr, len, cap），底层数组共享
	//  multiList = append(multiList, list3, list4)
	// 这样 list3[0]=10 会影响 multiList[0][0]，因为 ptr 指向同一个底层数组

	// 要完全独立，必须 copy 每一行
	//  make + copy：创建独立底层数组，再用 append 加入
	//  make([]int, len(list3)) → 分配新的底层数组（底层数组 Y）
	// copy(row1, list3) → 把 list3 底层数组 X 的元素拷到 row1 的底层数组 Y
	// 从此 row1 和 list3 指向不同的底层数组（X ≠ Y）！
	//  -- copy 不拷贝指针，只拷贝元素——这是它跟直接 append 的根本区别。
	row1 := make([]int, len(list3))
	copy(row1, list3)
	row2 := make([]int, len(list4))
	copy(row2, list4)
	multiList = append(multiList, row1, row2)
	list3[0] = 10
	list4[0] = 100

	fmt.Println("list3: ", list3, "list4: ", list4)

	// 切片遍历
	for k, v := range multiList {
		// v 是 []int（slice header）的副本，但 header 里的 ptr 还指向同一底层数组
		// 所以 v[0] = 100 通过指针直接改了底层数组 → 原 multiList[k] 也变了
		v[0] = 100
		fmt.Println("二维切片loop: ", k, v)
	}
	// multiList[0][0] 仍是 1，不受 list3 改动影响
	fmt.Println("二维切片：", multiList, multiList[0], multiList[0][0])

	// 数组转切片：arr[:] 把整个数组转成 slice，零拷贝，共享底层数组
	list5 := [4]int{1, 2, 3, 4}
	fmt.Println("list5（数组）: ", list5)

	// arr[:] 等价于 arr[0:len(arr)]，底层还是同一个数组
	list5Slice := list5[:]
	fmt.Println("list5Slice（切片）: ", list5Slice, "len:", len(list5Slice), "cap:", cap(list5Slice))

	// 共享底层数组：改数组会影响切片，反之亦然
	list5[0] = 999
	fmt.Println("改 list5[0]=999 后 list5Slice:", list5Slice, "← 切片也跟着变了")
	list5Slice[1] = 888
	fmt.Println("改 list5Slice[1]=888 后 list5:", list5, "← 数组也跟着变了")

	// 转换后就能用 slices API 了
	// slices.Sort(list5[:])
	// slices.Contains(list5[:], 3)

}

func useMap() {
	/* 使用 make 函数
	当 Map 中的键值对数量达到容量时，Map 会自动扩容。
	如果不指定 initialCapacity，Go 语言会根据实际情况选择一个合适的值。
	*/
	map1 := make(map[string]any, 10)
	map1["name"] = "aiden"
	fmt.Println("mp1: ", map1["name"])
}

// ========== 泛型（Generics，Go 1.18+）==========

// 没有泛型时，同一种逻辑要为每种类型写一份：
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// 有了泛型：[T int | float64] 表示 T 可以是 int 或 float64
// T 叫「类型参数」，int | float64 叫「类型约束」
func maxValue[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// 更通用：comparable 表示"可以比较"的类型（int/string/float 等）
func findIndex[T comparable](list []T, target T) int {
	for i, v := range list {
		if v == target {
			return i
		}
	}
	return -1
}

func useGeneric() {
	// 泛型函数 — 同一个函数，自动适配不同类型
	fmt.Println("maxValue(3, 5):", maxValue(3, 5))
	fmt.Println("maxValue(3.14, 2.71):", maxValue(3.14, 2.71))
	// 等价于显式写：maxValue[int](3, 5) — Go 能自动推导

	// 查找 — 同一个 findIndex 可以找 []int 也可以找 []string
	nums := []int{10, 20, 30, 40}
	names := []string{"alice", "bob", "charlie"}
	fmt.Println("findIndex(nums, 30):", findIndex(nums, 30))           // 2
	fmt.Println("findIndex(names, \"bob\"):", findIndex(names, "bob")) // 1
	fmt.Println("findIndex(names, \"zoe\"):", findIndex(names, "zoe")) // -1

	// 泛型在标准库中到处在用 — slices.Sort 就是个泛型函数
	// slices.Sort[T cmp.Ordered](s []T) — T 可以是任何可排序的类型
}
