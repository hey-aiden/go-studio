package main // 定义这是main包 （单行注释）

import (
	"fmt"
	"github.com/go-lab/test/dataType"
)

/*
在 Go 程序中，一行代表一个语句结束。每个语句不需要像 C 家族中的其它语言一样以分号 ; 结尾，因为这些工作都将由 Go 编译器自动完成。
如果你打算将多个语句写在同一行，它们则必须使用 ;
（多行注释）
*/

func main() {
	fmt.Println("Hello, World!" + "  世界，你好。")
	// dataType.PrintVariables() // 调用 dataType 包中的函数
	// dataType.ExecStatement()  // 调用 dataType 包中的函数
	// dataType.PrintConstants()

	// var maxNum int = dataType.MaxNum(1, 2)
	// fmt.Println(maxNum)

	// var num1, num2 int = dataType.TwoNum(1, 2, 44)
	// fmt.Println(num1, num2)

	// // 闭包调用 闭包特点：每次调用 ClosureFn() 都会创建新的闭包实例
	// var sumFn = dataType.ClosureFn()  // 获取闭包函数
	// fmt.Println(sumFn(10))            // 输出: 12 (innerCount=2 + 10)
	// fmt.Println(sumFn(20))            // 输出: 22 (innerCount=2 + 20)
	// anotherFn := dataType.ClosureFn() // 函数短变量声明
	// fmt.Println(anotherFn(5))         // 输出: 7 (新的闭包，独立的 innerCount)

	// // 数组调用
	// dataType.UseArray()

	// // 指针
	// dataType.UseFg()

	// // 切片
	// dataType.UseSlice()

	// // Go 语言结构体
	// dataType.DefineStructure()

	// // Go 语言范围
	// dataType.UseRange()

	// // Map集合
	// dataType.UseMap()

	// // 接口类型
	// dataType.UseInterface()

	// // 类型转换
	// dataType.ChangeType()

	// // 泛型
	// dataType.UseGenerics()

	// 错误处理
	dataType.ErrorCatch()
}
