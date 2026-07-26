package shell;

import "bufio"
import "os"
import "fmt"
import "strings"

func main() {
	// Reader for std input (keyboard)
	reader := bufio.NewReader(os.Stdin);

	// read loop
	for {
		// read string until EOL char '\n'
		input, err := reader.ReadString('\n');

		// print reader error (if applicable)
		if err != nil {
			fmt.Println(os.Stderr, err);
		}
	}
}

func execInput(input string) error {
	// remove terminating EOL char '\n'
	input = strings.TrimSuffix(input, "\n");
}
