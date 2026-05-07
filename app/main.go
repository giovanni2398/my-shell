package main

import (
	"fmt" // Required for fmt.Print
	"bufio"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("$ ") 

		command, err := reader.ReadString('\n') // read command until newline
		if err != nil {
			fmt.Println("Error reading command")
			continue
		}
		command = strings.TrimSpace(command) // trim whitespace from input
		// analise o bufio para verificar se foi enviado o comando exit
		if strings.TrimSpace(input) == "exit" {
			break
		}
		//Read the user's input
		//Print an error message in exactly this format: {command}: command not found
		fmt.Println(input + ": command not found")
	}
}