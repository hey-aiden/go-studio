package dataType

import (
	"errors"
	"fmt"
)

/**
Go 语言通过内置的错误接口提供了非常简单的错误处理机制,Go 语言的错误处理采用显式返回错误的方式，而非传统的异常处理机制

Go 的错误处理主要围绕以下机制展开：
1. error 接口：标准的错误表示。
2. 显式返回值：通过函数的返回值返回错误。
3. 自定义错误：可以通过标准库或自定义的方式创建错误。
4. panic 和 recover：处理不可恢复的严重错误。

error 类型是一个接口类型，这是它的定义：
type error interface {
    Error() string
}
*/

func ErrorCatch() {
	fmt.Println("异常处理")

	// 使用errors包创建错误

	err := errors.New("输出异常")
	fmt.Println(err)
}
