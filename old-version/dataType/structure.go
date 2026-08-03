package dataType

import "fmt"

/**
Go 语言结构体

格式：
type struct_variable_type struct {
   member definition
   member definition
   ...
   member definition
}

一旦定义了结构体类型，它就能用于变量的声明，语法格式如下：
variable_name := structure_variable_type {value1, value2...valueN}
或
variable_name := structure_variable_type { key1: value1, key2: value2..., keyn: valuen}
*/

type Books struct {
	title   string
	author  string
	subject string
	book_id int
}

func DefineStructure() {
	str := "start"
	fmt.Printf("Go 语言结构体 %x\n", str)

	var bookGo = Books{"title：Go语言", "author：go", "subject: Go 语言学习", 123}

	var bookJava = Books{title: "title: Java", author: "author: java", subject: "subject: hello java", book_id: 456}

	fmt.Println("看看结构体：", bookGo, bookGo.title, bookJava)

	// 结构体指针
	printBook(&bookGo)
	printBook(&bookJava)

}

func printBook(book *Books) {
	fmt.Printf("Book title : %s\n", book.title)
	fmt.Printf("Book author : %s\n", book.author)
	fmt.Printf("Book subject : %s\n", book.subject)
	fmt.Printf("Book book_id : %d\n", book.book_id)
}
