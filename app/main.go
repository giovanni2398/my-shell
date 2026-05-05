package main

import (
	"fmt" // Required for fmt.Print
	"bufio"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	for {
		fmt.Print("$ ") // display prompt $, then wait for user input

		// get input until newline from user
		// check for no valid input with error handling and print error message
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input")
			continue
		}
		input = strings.TrimSpace(input) // trim whitespace from input
		// analise o bufio para verificar se foi enviado o comando exit
		if strings.TrimSpace(input) == "exit" {
			break
		}
		//Read the user's input
		//Print an error message in exactly this format: {command}: command not found
		fmt.Println(input + ": command not found")
	}
}