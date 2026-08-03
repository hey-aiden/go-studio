package errorhandle

import (
	"errors"
	"fmt"
)

// 定义一个 DivideError 结构
type DivideError struct {
	Dividend int
	Divisor  int
}

// func (e *DivideError) Error() string — 这是 Go 的「方法」语法
//
// 拆解：
//
//	(e *DivideError) — 接收者（receiver），表示这个方法绑定到 *DivideError 类型
//	      e         — 接收者变量名（类似其他语言的 this / self）
//	      *DivideError — 指针接收者，通过指针操作，改 e 的字段会影响原值
//	Error() string  — 方法名 + 返回值类型
//
// 更深一层：error 是 Go 语言「内置」的接口，不是标准库，不需要 import
// 它定义在 builtin 伪包中（Go 源码 src/builtin/builtin.go）：
//
//	type error interface { Error() string }
//
// builtin 里的东西（error / int / string / make / append / len...）是语言本身
// 任何类型只要实现了 Error() string，就自动实现了 error 接口（隐式实现，不用写 implements）
// 所以 *DivideError 可以直接当作 error 类型返回
func (e *DivideError) Error() string {
	// Sprintf：格式化生成字符串
	return fmt.Sprintf("cannot divide %d by %d", e.Dividend, e.Divisor)
}

func CatchError() {
	fmt.Println("开始捕获错误")

	// errors.New — 创建一个简单的 error
	err := errors.New("this is an error")
	fmt.Println(err) // 输出：this is an error

	// 使用自定义 error 类型
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("error: ", err)
	} else {
		fmt.Println("正常执行: ", result)
	}

	// ========== 值接收者 vs 指针接收者 ==========
	fmt.Println("\n--- 值接收者 vs 指针接收者 ---")
	c := Counter{Value: 1}

	c.addValue(10)                      // 值接收者 — 操作的是 c 的副本，c.Value 不变
	fmt.Println("addValue 后:", c.Value) // 还是 1！

	c.addPtr(10)                      // 指针接收者 — 操作的是 c 本身，c.Value 被改了
	fmt.Println("addPtr 后:", c.Value) // 变成 11

	// Go 会自动取地址/解引用，所以两种 receiver 都能用值或指针调用
	// cPtr := &Counter{Value: 5}
	// cPtr.addValue(3)  // ✅ Go 自动解引用，用值调用也 OK
	// c.addPtr(3)       // ✅ Go 自动取地址，用值调用也 OK
}

// Counter 用于演示值接收者 vs 指针接收者
type Counter struct {
	Value int
}

// 值接收者：c 是 Counter 的副本，改了不影响原值
func (c Counter) addValue(n int) {
	c.Value += n
	// fmt.Println("inside addValue:", c.Value) // 打印了但改不了外部
}

// 指针接收者：c 是指向原 Counter 的指针，改了直接影响原值
func (c *Counter) addPtr(n int) {
	c.Value += n
}

func divide(a, b int) (int, error) {
	if b == 0 {
		// return 0, errors.New("divide by zero")
		// 如果想让错误信息更丰富，改用自定义 error：
		return 0, &DivideError{Dividend: a, Divisor: b}
	}
	return a / b, nil
}
