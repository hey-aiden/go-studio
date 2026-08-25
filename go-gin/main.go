package main

import "gin-serve/router"

func main() {
	r := router.SetupRouter()
	r.Run(":8080")
}
