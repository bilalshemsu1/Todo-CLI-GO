package main

import (
	// "fmt"

	"todo/commands"
	"todo/database"
)

func main() {
	database.Connect()
	commands.Execute()
}
