package main;

import (
	"fmt"
	"os"
	"os/exec"
)

func execInput(args []string) error {
	// check for built in commands
	switch args[0] {
	case "cd":
		// no cd with empty path
		if len(args) < 2 {
			// get home dir of user
			userHomeDir, err := os.UserHomeDir()

			if err != nil {
				return err
			}

			// change directory
			os.Chdir(userHomeDir)
		} else {
			// change directory
			os.Chdir(args[1])
		}

	case "exit":
		os.Exit(0)

	// up arrow
	case "\x1b[A":
		fmt.Println("UP!")

	// down arrow
	case "\x1b[B":
		fmt.Println("DOWN!")
	}

	// prepare command with all args after command
	cmd := exec.Command(args[0], args[1:]...)

	// set outputs for command
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	// execute command and return error (if applicable)
	return cmd.Run()
}
