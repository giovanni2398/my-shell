package main

import (
	"bufio"
	"fmt" // Required for fmt.Print
	"os"
	"os/exec"
	"strings"
)

// define Command signature for builtins functions to avoid repeated writing
type Command func([]string) error 

// define Shell struct with a map of commands names to builtins 
type Shell struct{
	builtins map[string](Command)
}

// define Shell constructor to create the new shell
// initialize the Shell builtins map correctly with make to be ready for builtins calls
// avoid initialize cycle error
func NewShell() *Shell{
	// use make to create new shell s
	var s Shell
	s.builtins = make(map[string]Command) 
	
	// assign builtins
	s.builtins["exit"] = s.handleExit
	s.builtins["echo"] = s.handleEcho
	s.builtins["type"] = s.handleType
	s.builtins["pwd"] = s.handlePwd
	

	// return pointer to the new shell
	return &s
}

// exit buitin
func (s *Shell) handleExit(args []string) error {
	if args != nil {
		os.Exit(0)
	}
	return nil
}

// echo builtin
func (s *Shell) handleEcho(args []string) error{
	if len(args) > 0 {		
		fmt.Fprintln(os.Stdout, strings.Join(args[0:], " "))
	}
	return nil
}

// type builtin
func (s *Shell) handleType(args []string) error {
	// if type is a key value in the map builtins
	//if type alone with no args
	if len(args) < 1 { //nothing after type
		return nil
	} else if _, isBuiltin := s.builtins[args[0]]; isBuiltin { // args is a builtin
		fmt.Println(args[0], "is a shell builtin")
	} else if !isBuiltin { // If the command is not a builtin, search for command and return its full path
		command := args[0]
		path, err := exec.LookPath(command)
		if err != nil {
		fmt.Printf("%s: not found\n", command)
		return nil
		}
		fmt.Printf("%s is %s\n", command, path) 
	}
	return nil
}

// pwd builtin
func (s *Shell) handlePwd(args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	} 
	fmt.Println(dir)
	return nil
}

// REPL initialize
// 1. start reading loop and return new Shell instance
func (s *Shell) Run() (Shell)  {
	// 1.1 start reading input
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("$ ") 
	// 2. read and parse input and store command
		input, err := reader.ReadString('\n')
		if err != nil { 
			fmt.Println("Error reading command")
			os.Exit(1)
		}
		input = strings.TrimSpace(input)
		if input == ""{
			continue
		}
	// 3. handle command
		fields := strings.Fields(input)
		cmdName := fields[0]
		args := fields[1:]
		// if command starts with a builtin
		// use builtins map to hash command to a shell builtin
		if cmd, exists := s.builtins[cmdName]; exists {
		// map to that builtin with cmd args
			cmd(args)
		} else if _, err := exec.LookPath(cmdName); err == nil { // cmd is not an external program
			extProgram := exec.Command(cmdName, args...) //creates program structure
			extProgram.Stderr = os.Stderr //connects os.Std FDs to extProgram.Std FD pipes
			extProgram.Stdin = os.Stdin
			extProgram.Stdout = os.Stdout
			extProgram.Run()
		} else {
				fmt.Println(strings.TrimSpace(cmdName) + ": command not found")
		}	
	}
}


func main() {
	// create a new shell
	shell := NewShell()
	// start running the new shell
	shell.Run()
}