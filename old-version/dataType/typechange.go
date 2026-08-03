package dataType

import (
	"fmt"
	"strconv"
)

/*
类型转化
*/

func ChangeType() {
	fmt.Print("类型转换")

	// 数值类型转换
	var a int = 10
	var b float64 = float64(a)
	var c float32 = float32(a)
	fmt.Printf("数值类型转换: %f\n %f\n", b, c)

	//  字符串 - 整数 转换
	var str1 string = "123"
	num1, _ := strconv.Atoi(str1) // 字符串转整数
	str2 := strconv.Itoa(num1)    // 整数转字符串
	fmt.Printf("字符串 - 整数 转换: %d\n %s\n", num1, str2)

	// 字符串 - 浮点数 转换
	var str4 string = "3.14"
	num3, _ := strconv.ParseFloat(str4, 64) // 字符串转浮点数
	fmt.Printf("字符串 - 浮点数 转换: %f\n", num3)

	/**
	接口类型转换
	1. 类型断言，用于将接口类型转换为指定类型，其语法为：
	value.(type) 或者 value.(T)；
	其中 value 是接口类型的变量，type 或 T 是要转换成的类型， 如果类型断言成功，它将返回转换后的值和一个布尔值，表示转换是否成功

	2. 类型转换,用于将一个接口类型的值转换为另一个接口类型：
	T(value)
	T 是目标接口类型，value 是要转换的值；
	在类型转换中，我们必须保证要转换的值和目标接口类型之间是兼容的，否则编译器会报错
	*/

	var i interface{} = "hello"
	str, ok := i.(string) // 类型断言
	if ok {
		fmt.Printf("转换成功: %s\n", str)
	} else {
		fmt.Printf("转换失败: %s\n", str)
	}

	// 类型转换
	changeInterface()
}

// 定义Write接口
type Writer interface {
	Write([]byte) (int, error)
}

// 实现Write接口的结构体
type StringWriter struct {
	str string
}

// 实现Write接口的方法, sw是新创建的StringWriter结构体实例的地址,形参data是[]byte类型,返回值是int和error类型
func (sw *StringWriter) Write(data []byte) (int, error) {
	sw.str += string(data)
	return len(data), nil
}

func changeInterface() {

	// 创建一个 StringWriter 结构体实例,并赋值给 Writer 接口类型变量
	var w Writer = &StringWriter{}

	// 将 Writer 接口类型转换为 StringWriter 类型
	sw := w.(*StringWriter)

	// 修改 StringWriter 的字段
	sw.str = "hello string writer"

	fmt.Println(sw.str)

}
