package main

import (
	"fmt"
	"todo-sqlite/database"
)

func main() {
	database.Connect()
	fmt.Println("connection done")
}
