package main

import (
	"fmt" // Required for fmt.Print
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	for {
		fmt.Print("$ ") // display prompt $, then wait for user input

		// get input from user and check for no input with error handling and print error message
		var input string
		fmt.Scanln(&input)
		if input == "" {
			fmt.Println("No input")
			continue
		}
		// exit the program if the input is "exit"
		if input == "exit" {
			break
		}
		//Read the user's input
		//Print an error message in exactly this format: {command}: command not found
		fmt.Println(input + ": command not found")
	}
}