package commands

import (
	"fmt"
	"os"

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
		fmt.Println("hello")
	},
}

func Execute() { // This function will be called from the main function to execute the root command

	rootCmd.AddCommand(AddCmd) // register the add command with the root command

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1) // Exit the program with a non-zero status code to indicate an error
	}
}
