package main

func AddTodo(todo string) []string {
	todoList := []string{"Buy groceries", "Finish the report", "Call the plumber"}
	todoList = append(todoList, todo)
	return todoList
}
