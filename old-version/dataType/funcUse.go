package dataType

/**
Go 语言函数

func function_name( [parameter list] ) [return_types] {
   函数体
}

在 Go 中，函数参数必须指定类型，有两种写法：

1. 分别指定类型 func MaxNum(num1 int, num2 int) int { }

2. 共享类型 func MaxNum(num1, num2 int) int { }

*/

func MaxNum(num1, num2 int) int {
	var result int
	if num1 > num2 {
		result = num1
	} else {
		result = num2
	}
	return result
}

func TwoNum(num1, num2, num3 int) (int, int) {
	return num1, num3
}

// 闭包函数：返回一个匿名函数，匿名函数引用了外部变量 innerCount
func ClosureFn() func(int) int {
	innerCount := 2

	return func(num int) int {
		return innerCount + num
	}
}
