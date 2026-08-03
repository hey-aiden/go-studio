package dataType

import "fmt"

/**
切片： 切片不需要说明长度； 一个切片在未初始化之前默认为 nil，长度为 0

Go 语言切片是对数组的抽象；
Go 数组的长度不可改变，在特定场景中这样的集合就不太适用，Go 中提供了一种灵活，功能强悍的内置类型切片("动态数组")，与数组相比切片的长度是不固定的，可以追加元素，在追加时可能使切片的容量增大

1. 声明一个未指定大小的数组来定义切片：
var identifier []type

2. 使用 make() 函数来创建切片:
var slice1 []type = make([]type, len)
也可以简写为
slice1 := make([]type, len)

3. 也可以指定容量，其中 capacity 为可选参数。
make([]T, length, capacity)
这里 len 是数组的长度并且也是切片的初始长度

切片是可索引的，并且可以由 len() 方法获取长度；同时，切片提供了计算容量的方法 cap() 可以测量切片最长可以达到多少

s :=[] int {1,2,3 }  初始化切片，[] 表示是切片类型，{1,2,3} 初始化值依次是 1,2,3，其 cap=len=3
s := arr[:]   初始化切片 s，是数组 arr 的引用
s := arr[startIndex:endIndex]  将 arr 中从下标 startIndex 到 endIndex-1 下的元素创建为一个新的切片
s := arr[startIndex:]   默认 endIndex 时将表示一直到arr的最后一个元素
s := arr[:endIndex]   默认 startIndex 时将表示从 arr 的第一个元素开始。
s1 := s[startIndex:endIndex]   通过切片 s 初始化切片 s1
s :=make([]int,len,cap)   通过内置函数 make() 初始化切片s，[]int 标识为其元素类型为 int 的切片
*/

func UseSlice() {
	fmt.Print("切片")

	s := []int{1, 2, 3}
	fmt.Printf("查看切片: %x\n", s)

	var numbers = make([]int, 3, 5)

	printSlice(numbers)

	var numbersNil []int

	printSlice(numbersNil)

	if numbersNil == nil {
		fmt.Printf("切片是空的\n")
	}

	sliceCut()
	sliceOperate()
}

func printSlice(x []int) {
	fmt.Printf("len=%d cap=%d slice=%v\n", len(x), cap(x), x)
}

// 切片截取
func sliceCut() {
	numbers := []int{0, 1, 2, 3, 4, 5, 6, 7}
	printSlice(numbers)

	fmt.Println("arr[:] == ", numbers[:])

	fmt.Println("numbers[1:] == ", numbers[1:])

	fmt.Println("numbers[:3] == ", numbers[:3])

	fmt.Println("numbers[1:4] == ", numbers[1:4])
}

// 切片扩容与复制 append()  copy()
func sliceOperate() {
	fmt.Println("切片扩容：")
	numbers := []int{0, 1, 2, 3}

	numbers = append(numbers, 4)

	printSlice(numbers)

	/* 创建切片 numbers1 是之前切片的两倍容量*/
	numbers1 := make([]int, len(numbers), (cap(numbers))*2)
	printSlice(numbers1)
}
