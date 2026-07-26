package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	// Reader for std input (keyboard)
	reader := bufio.NewReader(os.Stdin)

	// read loop
	for {
		// get prompt
		prompt, err := createPrompt()

		// print prompt error (if applicable)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

		// prompt user to give a command
		fmt.Print(prompt)

		// read string until EOL char '\n'
		input, err := reader.ReadString('\n')

		// print reader error (if applicable)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

		// try to execute the input as a command
		err = execInput(input)

		// handle command error (if applicable)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func execInput(input string) error {
	// remove terminating EOL char '\n'
	input = strings.TrimSuffix(input, "\n")

	// split args away from command
	args := strings.Split(input, " ")

	// check for built in commands
	switch args[0] {
	case "cd":
		// no cd with empty path
		if len(args) < 2 {
			// get home dir of user
			userHomeDir, err := os.UserHomeDir()

			// return home dir error for handling (if applicable)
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

	// return hostname error (if applicable)
	if err != nil {
		return "", err
	}

	// get working directory
	workingDir, err := os.Getwd()

	// return working directory error (if applicable)
	if err != nil {
		return "", err
	}

	// create prompt
	prompt := hostname + " @ " + workingDir + " > "

	return prompt, nil
}
