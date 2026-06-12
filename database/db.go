package database

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Connect() {
	var err error

	DB, err = sql.Open("sqlite", "todo.db")

	if err != nil {
		log.Fatal("Error Connecting to database", err)
	}

	createTable()
}

func createTable() {
	query := `CREATE TABLE IF NOT EXISTS todos (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				title TEXT NOT NULL,
				done INTEGER DEFAULT 0 -- 0 = not done, 1 = done
			);`

	_, err := DB.Exec(query)
	
	if err != nil {
		log.Fatal("Error creating table", err)
	}
}
