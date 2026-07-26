// TODO:
// up/down input history browsing

package main

import (
	"bufio"
	"container/list"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// create command history for browsing
var commandHistory = list.New()

func main() {
	// Reader for std input (keyboard)
	reader := bufio.NewReader(os.Stdin)

	// read loop
	for {
		prompt, err := createPrompt()

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

		fmt.Print(prompt)

		// read string until EOL char '\n'
		input, err := reader.ReadString('\n')

		// remove terminating EOL char '\n'
		input = strings.TrimSuffix(input, "\n")

		// split args away from command
		args := strings.Split(input, " ")

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

		// try to execute the input as a command
		err = execInput(args)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

		// add command ran into the input
		commandHistory.PushFront(input)
	}
}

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

func createPrompt() (string, error) {
	// get machine hostname
	hostname, err := os.Hostname()

	if err != nil {
		return "", err
	}

	// get working directory
	workingDir, err := os.Getwd()

	if err != nil {
		return "", err
	}

	// create prompt
	prompt := hostname + " @ " + workingDir + " > "

	return prompt, nil
}
