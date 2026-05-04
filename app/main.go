package main

import (
	"fmt" // Required for fmt.Print
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	fmt.Print("$ ") // This is required to pass the first stage

	// get input from user
	var input string
	fmt.Scanln(&input)
	
	//Read the user's input
	//Print an error message in exactly this format: {command}: command not found
	fmt.Println(input + ": command not found")
}