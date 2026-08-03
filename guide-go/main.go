package main

import (
	"fmt"
	// "go-guide/calculate"
	useCalculate "go-guide/calculate" // 别名导入
	"go-guide/typedefine"
)

func main() {
	fmt.Println("Hello, World!")
	// fmt.Println(calculate.Sum(1, 2))
	fmt.Println(useCalculate.Sum(1, 2)) // 使用别名导入

	todoList := AddTodo("Buy groceries")
	fmt.Println(todoList)

	// 类型使用
	typedefine.UseBasic()
}
