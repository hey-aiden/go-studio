package dataType

import "fmt"

/**
指针: 一个指针变量指向了一个值的内存地址

在 Go 语言中：
- 使用 & 符号获取变量的内存地址（取地址符）
- 使用 * 符号通过指针访问变量的值（解引用）
*/

// UseFg - 指针基础使用示例
func UseFg() {
	fmt.Println("--- 指针基础演示 ---")

	// 1. 定义普通变量
	var a int = 10
	fmt.Println("变量 a 的值：", a)

	// 2. &a 表示获取变量 a 的内存地址
	// %x 用于格式化输出十六进制
	fmt.Printf("变量 a 的地址：%x\n", &a)

	// 3. 定义指针变量，指向 a 的地址
	var p *int = &a
	fmt.Printf("指针 p 的值（存储的地址）：%x\n", p)

	// 4. *p 表示通过指针访问变量的值（解引用）
	fmt.Println("通过指针 p 访问的值：", *p)

	// 5. 通过指针修改原变量的值
	*p = 20
	fmt.Println("通过 *p 修改后，a 的值：", a)

	// 空指针：当一个指针被定义后没有分配到任何变量时，它的值为 nil； nil在概念上和其它语言的null、None、nil、NULL一样，都指代零值或空值
	var ptr *int
	fmt.Printf("ptf的值为: %x\n", ptr) // 0

}
