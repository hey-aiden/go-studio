package main

// 函数名首字母大写，表示public - 支持跨包调用，小写表示private-只允许同一个包内使用，如package main
func AddTodo(todo string) []string {
	todoList := []string{"Buy groceries", "Finish the report", "Call the plumber"}
	todoList = append(todoList, todo)
	return todoList
}
