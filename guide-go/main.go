package main

import (
	"fmt"
	// "go-guide/calculate"
	useCalculate "go-guide/calculate" // 别名导入
	"go-guide/typedefine"

	// "go-guide/typedefine"
	"go-guide/errorhandle"

	"go-guide/filehandle"
)

func main() {
	fmt.Println("Hello, World!")
	// fmt.Println(calculate.Sum(1, 2))
	fmt.Println(useCalculate.Sum(1, 2)) // 使用别名导入

	// 同包调用，可以直接用函数名
	todoList := AddTodo("Buy groceries")
	fmt.Println(todoList)

	// 类型使用
	typedefine.BasicNum = 10
	// typedefine.UseBasic()
	fmt.Println("全局变量BasicNum -- end: ", typedefine.BasicNum)

	errorhandle.CatchError()

	// filehandle.FileHandle()
	filehandle.ReadFile()
}
