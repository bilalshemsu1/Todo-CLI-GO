package models

import (
	"log"
	"todo/database"
)

type Todo struct {
	ID    int
	Title string
	Done  int
}

func AddTodo(title string) {
	query := `INSERT INTO todos (title) VALUES (?)`

	_, err := database.DB.Exec(query, title)

	if err != nil {
		log.Fatal("error adding todo: ", err)
	}

	log.Println("Todo Addind Successfully:", title)
}
