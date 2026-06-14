# Todo CLI

A simple command-line Todo application built with Go, SQLite, and Cobra.

## Features

- Add new todos
- List all todos
- Update a todo's title
- Mark a todo as done / not done
- Delete a todo

## Tech Stack

- **Go** – core language
- **SQLite** (via `modernc.org/sqlite`) – pure Go database driver, no CGO required
- **Cobra** – CLI framework for commands and help generation

## Project Structure

```
.
├── main.go
├── database/
│   └── db.go        # database connection + table setup
├── models/
│   └── todo.go       # Todo struct + database queries
└── commands/
    └── commands.go   # CLI commands (add, list, update, delete, etc.)
```

## Setup

```bash
go mod init todo
go get modernc.org/sqlite
go get github.com/spf13/cobra
```

## Usage

```bash
# Add a new todo
go run . add "Learn Go"

# List all todos
go run . list

# Update a todo's title
go run . update <id> "New title"

# Mark a todo as done (1) or not done (0)
go run . upstatus <id> <0|1>

# Delete a todo
go run . delete <id>

# Show help
go run . --help
```

## Example

```bash
$ go run . add "Learn Go"
Todo added successfully: Learn Go

$ go run . list
1 - Learn Go (done: 0)

$ go run . upstatus 1 1
Todo status updated successfully: 1

$ go run . list
1 - Learn Go (done: 1)
```

## Database

On first run, the app creates a `todo.db` SQLite file with a `todos` table:

```sql
CREATE TABLE IF NOT EXISTS todos (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    title   TEXT    NOT NULL,
    done    INTEGER DEFAULT 0
);
```

## Roadmap / Possible Improvements

- Input validation (missing arguments)
- Better error messages when an ID doesn't exist (`RowsAffected`)
- Formatted output with checkmarks (`✓` / `✗`)
- Switch to MySQL/PostgreSQL
- Convert to a REST API