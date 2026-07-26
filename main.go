package shell;

import "bufio"
import "os"
import "fmt"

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
