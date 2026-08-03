package dataType

import "fmt"

/*
数据类型的出现是为了把数据分成所需内存大小不同的数据，编程的时候需要用大数据的时候才需要申请大内存，就可以充分利用内存。

- 指定变量类型，如果没有初始化，则变量默认为零值
- 没有指定变量类型，则根据值自动推断变量类型

值类型：int, float, bool, string； 值类型变量通常存储在栈中，栈是线程私有的，不会被其他线程访问。

number支持的类型包括：
number类型的变量，零值为0
int：32位整数,int8：8位整数, int16：16位整数, int32：32位整数, int64：64位整数
uint：32位无符号整数, uint8：8位无符号整数, uint16：16位无符号整数, uint32：32位无符号整数, uint64：64位无符号整数
float32：32位浮点数, float64：64位浮点数

bool：布尔值, 零值为false

string：字符串, 零值为""

引用类型：slice, map, channel
*/

var intNumber int8 = 100
var floatNumber float32 = 3.14
var booleanValue bool = true
var stringValue string = "Hello, World!"
var isZero int8

/**
语言常量：const声明，常量是编译时被创建的，不能被修改。 常量中的数据类型只可以是布尔型、数字型（整数型、浮点型和复数）和字符串型

const identifier [type] = value  可以省略类型说明符 [type]，因为编译器可以根据变量的值来推断其类型
const a = "abc"
const a, b, c = 1, false, "str" // 多重赋值

特殊常量：

- iota,可以认为是一个可以被编译器修改的常量, 通常用于枚举
- iota 在 const 关键字出现时将被重置为 0(const 内部的第一行之前)，然后再下一个 const 出现之前，每出现一次 iota，其所代表的数字会自动增加 1
- iota 可以被用于常量表达式中，如：iota + 100
- iota 可以被用于枚举中，如：iota + 100
- iota 可以被用于枚举中，如：iota + 100
*/

// intVal2 := 100 // syntax error: non-declaration statement outside function body,  := 短变量声明只能在函数内部使用
func PrintVariables() {
	fmt.Println(intNumber)
	fmt.Println(floatNumber)
	fmt.Println(booleanValue)
	fmt.Println(stringValue)
	fmt.Println(isZero)

	/**
	intVal 变量声明并赋值,等价于：
	    var intVal int
	  	intVal = 100

	:= 短变量声明只能在函数内部使用，只能被用在函数体内，而不可以用于全局变量的声明与赋值
	*/
	intVal := 100
	fmt.Println(intVal)
}

/*
常量还可以用于枚举
*/
const (
	Unknown = 0
	Female  = 1
	Male    = 2
)

// PrintConstants 打印常量值 Go 不允许在包级别直接执行语句，只能声明（变量、常量、函数等）
func PrintConstants() {
	fmt.Println("打印常量：", Unknown, Female, Male)
}
