// TODO:
// up/down input history browsing
// will require manual line editing via a buffer of runes

package main

import (
	"bufio"
	"container/list"
	"fmt"
	"os"
	"strings"
)

// create command history for browsing
var commandHistory = list.New()

func main() {
	// Reader for std input (keyboard)
	reader := bufio.NewReader(os.Stdin)

	// read loop
	for {
		prompt, err := createPrompt("")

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

func createPrompt(cmd string) (string, error) {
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
	prompt := hostname + " @ " + workingDir + " > " + cmd

	return prompt, nil
}
