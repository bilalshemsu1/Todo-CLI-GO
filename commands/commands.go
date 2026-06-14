package commands

import (
	"fmt"
	"os"
	"strconv"
	"todo/models"

	"github.com/spf13/cobra" // This is the cobra package that we will use to create our CLI application
)

var rootCmd = &cobra.Command{ // This is the root command that will be executed when the user runs "todo"
	Use:   "todo",          // This is the root command that will be executed when the user runs "todo"
	Short: "A simple Todo", // This is a short description of the command
}

var AddCmd = &cobra.Command{
	Use:   "add",            // This is the command that will be executed when the user runs "todo add"
	Short: "Add a new todo", // This is a short description of the command

	Run: func(cmd *cobra.Command, args []string) { // This function will be executed when the "add" command is called
		if len(args) == 0 {
			fmt.Println("Please provide a title")
		}
		models.AddTodo(args[0]) // This function will be called to add a new todo
	},
}

var ListCmd = &cobra.Command{
	Use:   "list",      // This is the command that will be executed when the user runs "list todo"
	Short: "List todo", // This is a short description of the command

	Run: func(cmd *cobra.Command, args []string) { // This function will be executed when the "list" command is called
		todos := models.ListTodos() // This function will be called to add a new todo

		for _, todo := range todos {
			fmt.Printf("%d - %s (done: %d)\n", todo.ID, todo.Title, todo.Done)
		}

	},
}

var DeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete Todo",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := strconv.Atoi(args[0])
		models.DeleteTodo(id)
	},
}

var UpdateStatudCmd = &cobra.Command{
	Use:   "upstatus",
	Short: "Update Status",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := strconv.Atoi(args[0])
		status, _ := strconv.Atoi(args[1])
		models.UpdateTodoStatus(id, status)
	},
}

var UpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update Todo",
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := strconv.Atoi(args[0])
		title := args[1]
		models.UpdateTodo(id, title)
	},
}

func Execute() { // This function will be called from the main function to execute the root command

	rootCmd.AddCommand(AddCmd)          // register the add command with the root command
	rootCmd.AddCommand(DeleteCmd)       // register the delete command with the root command
	rootCmd.AddCommand(ListCmd)         // register the List command with the root command
	rootCmd.AddCommand(UpdateStatudCmd) // register the update status command with the root command
	rootCmd.AddCommand(UpdateCmd)       // register the update command with the root command

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1) // Exit the program with a non-zero status code to indicate an error
	}
}
