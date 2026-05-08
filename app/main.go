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
		argv := strings.Fields(command)
		switch argv[0] {
		case "exit":
			return
		case "echo": //print command arguments after echo
			if len(argv) > 1 {
				fmt.Fprintln(os.Stdout, strings.Join(argv[1:], " "))
			} else {
				fmt.Fprintln(os.Stdout)
			}
		default:
			// Print an error message in exactly this format: {command}: command not found
			fmt.Println(strings.TrimSpace(command) + ": command not found")
		}
	}
}