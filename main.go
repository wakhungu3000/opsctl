// "package main" tells Go this builds an executable, not a library.
package main

import (
	"fmt"
	"os"

	// Import path = module name (from go.mod) + folder path.
	"opsctl/internal/command"
)

// main() is where every Go program starts.
func main() {
	// os.Args is the raw command line: ["opsctl", "health", "https://..."].
	// Index 0 is the program name, so we need at least 2 items.
	if len(os.Args) < 2 {
		command.Usage()
		os.Exit(1) // non-zero exit code = failure (important for scripts/CI)
	}

	// Look up the command the user typed (os.Args[1]).
	cmd, ok := command.Get(os.Args[1])
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		command.Usage()
		os.Exit(1)
	}

	// os.Args[2:] is a slice of everything after the command name.
	// We hand those to the command to deal with.
	if err := cmd.Run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
