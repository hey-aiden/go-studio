package dataType

import "fmt"

/*
泛型: 允许我们编写不依赖特定数据类型的代码

类型参数声明：
泛型函数和类型通过类型参数列表来声明，语法为 [类型参数 约束]
基本语法结构：
func 函数名[T 约束](参数 T) 返回值类型 {
    // 函数体
}

type 类型名[T 约束] struct {
    // 结构体字段
}

类型参数命名约定：
通常使用大写字母：T、K、V、E 等
T：表示 Type（类型）
K：表示 Key（键）
V：表示 Value（值）
E：表示 Element（元素）

内置约束：
any: 是空接口 interface{} 的别名，表示任何类型都可以
comparable: 表示类型支持 == 和 != 操作符
*/

func UseGenerics() {
	fmt.Println("泛型")
	Func()

	numList := []int{0, 1, 2, 3, 4, 5}
	fmt.Println("comparable: ", FindIndex(numList, 3))
}

// 非泛型版本：需要为每种类型写一个函数
func MaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func MaxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// 泛型版本：一个函数支持多种类型
func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Func() {
	// 非泛型调用
	fmt.Println("非泛型版本:")
	fmt.Println(MaxInt(1, 2))
	fmt.Println(MaxFloat(1.2, 1.4))

	// 泛型调用
	fmt.Println("泛型版本:")
	fmt.Println(Max(1, 2))      // 自动推断类型
	fmt.Println(Max(1.2, 1.4))  // 自动推断类型
	fmt.Println(Max[int](3, 5)) // 显式指定类型
}

func FindIndex[T comparable](slice []T, target T) int {
	for i, v := range slice {
		if v == target {
			return i
		}
	}
	return -1
}
