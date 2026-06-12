package main

import (
	// "fmt"
	"todo/database"
	"todo/models"
)

func main() {
	database.Connect()

	models.AddTodo("text")
	models.AddTodo("test 2")
	models.AddTodo("test 3")
	models.AddTodo("test 4")

	models.UpdateTodo(1, "updated text")
	models.DeleteTodo(1)
	models.UpdateTodoStatus(33, 1)
}
