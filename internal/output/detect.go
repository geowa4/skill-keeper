package output

import (
	"os"

	"github.com/mattn/go-isatty"
)

// IsInteractive returns true if both stdout and stdin are connected to a terminal.
func IsInteractive() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) &&
		isatty.IsTerminal(os.Stdin.Fd())
}
