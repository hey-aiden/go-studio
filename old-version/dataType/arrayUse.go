package dataType

import "fmt"

/**
Go 语言数组声明需要指定元素类型及元素个数:
var arrayName [size]dataType

初始化数组中 {} 中的元素个数不能大于 [] 中的数字
如果忽略 [] 中的数字不设置数组大小，Go 语言会根据元素的个数来设置数组的大小

通过len(Array)来获取长度

多维数组的性能考虑：
1. 内存连续：多维数组在内存中是连续存储的，访问速度快；
2. 固定大小：数组长度在编译时确定，无法动态改变；
3. 适合场景：当数据大小已知且固定时，数组是最佳选择。

*/

var numList [5]int                      // 数组声明
var numInitList = [5]int{1, 2, 3, 4, 5} // 数组初始化
var numSelfList = [...]int{1, 2, 3}     // 数组长度不确定，用...代替

// 多维数组
var multiList = [][]int{}

func UseArray() {
	fmt.Println("数组start······")
	fmt.Println(numInitList, numList, numSelfList)

	// 使用 := 简短声明语法来声明和初始化数组, 当定义的数组长度超过初始化赋值时，不够的长度为会用数组的零值代替，也就是0
	useNum := [5]int{11, 12, 13, 14}
	useNum[2] = 100
	fmt.Println("useNum: ", useNum, useNum[0])

	row1 := []int{1, 2, 3}
	row2 := []int{4, 5, 6}
	multiList = append(multiList, row1)
	multiList = append(multiList, row2)
	fmt.Println("多维数组: ", multiList, multiList[1][1])
	fmt.Println("多维数组行数: ", len(multiList))
	fmt.Println("多维数组列数: ", len(multiList[0]))

	fmt.Println("数组end······")
}
