package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Please provide a port number as an argument.")
		return
	}

	//command execution
	portNumber := os.Args[1]
	cmd := exec.Command("lsof", "-i", fmt.Sprintf(":%s", portNumber))
	output, err := cmd.Output()

	// error handling
	if err != nil {
		var exitErr *exec.ExitError

		// lsof returns exit code 1 if no process is using the specified port, which is not an error in this context
		if errors.As(err,&exitErr) && exitErr.ExitCode() == 1{
			fmt.Printf("No process is using port %s.\n", portNumber)
			return
		}

		fmt.Println("Error executing command:", err)
		return
	}

	fmt.Println(string(output))
}
