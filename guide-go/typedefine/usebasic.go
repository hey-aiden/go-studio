package typedefine

import (
	"fmt"
	"math"
)

func UseBasic() {
	fmt.Println("类型使用")

	var num1 int = 2
	fmt.Println(num1)
	// math.Abs 只接收 float64，Go 没有隐式类型转换，必须显式 float64()
	fmt.Println(math.Abs(float64(num1 - 3)) > 0)
	// 浮点数计算: Go 的设计哲学是类型必须明确，不会偷偷帮你把 int 转成 float64，避免精度丢失这类隐性 bug
	fmt.Println("浮点数计算:", math.Abs(float64(num1) - 3.14) > 0)
	// 整数绝对值其实不需要 math 包，一行 if 就够：
	// n := num1 - 3; if n < 0 { n = -n }
	// Go 标准库没有整数 Abs，因为太简单不值得进标准库

	var str1 string	= "hello"
	fmt.Println(str1)	
	str2 := "world"
	fmt.Println(str2)

	var bool1 bool = true
	fmt.Println(bool1)

	var float1 float64 = 3.14
	fmt.Println(float1)


	
}
