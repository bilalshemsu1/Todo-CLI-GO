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

func UpdateTodo(id int, title string) {
	query := `UPDATE todos SET title = ? WHERE id = ?`

	_, err := database.DB.Exec(query, title, id)

	if err != nil {
		log.Fatal("error updating todo: ", err)
	}

	log.Println("Todo updated successfully:", title)
}

func UpdateTodoStatus(id int, done int) {
	query := `UPDATE todos SET done = ? WHERE id = ?`

	_, err := database.DB.Exec(query, done, id)

	if err != nil {
		log.Fatal("error updating todo status: ", err)
	}

	log.Println("Todo status updated successfully:", id)
}

func DeleteTodo(id int) {
	query := `DELETE FROM todos WHERE id = ?`

	_, err := database.DB.Exec(query, id)

	if err != nil {
		log.Fatal("error delete todo: ", err)
	}

	log.Println("Todo Deleted successfully:", id)
}

func ListTodos() []Todo {
	query := "SELECT * FROM todos"
	rows, err := database.DB.Query(query)

	if err != nil {
		log.Fatal("Error Getting todos:", err)
	}

	defer rows.Close()

	todos := []Todo{}

	for rows.Next() {
		todo := Todo{}

		err := rows.Scan(&todo.ID, &todo.Title, &todo.Done)
		if err != nil {
			log.Fatal("error scanning todo: ", err)
		}

		todos = append(todos, todo)
	}

	return todos
}
