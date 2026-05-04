package main

import (
	"fmt" // Required for fmt.Print
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	fmt.Print("$ ") // This is required to pass the first stage
}