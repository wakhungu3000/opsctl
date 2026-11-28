// Every Go file starts with a package name. All files in the same
// folder must share the same package name.
package command

// Import the standard library packages we use below.
import (
	"fmt"  // formatted printing
	"os"   // access to stdout/stderr, exit codes, etc.
	"sort" // sorting, so help output is stable
)

// An interface defines BEHAVIOR: "anything that has these methods
// counts as a Command". This is the key to scalability, because
// main.go only knows about this interface, never about specific commands.
type Command interface {
	Name() string            // e.g. "health", the word the user types
	Description() string     // one-line help text
	Run(args []string) error // does the work; returns an error if it fails
}

// registry maps a command name to its implementation.
// Lowercase first letter = private to this package.
// map[string]Command means "keys are strings, values are Commands".
var registry = map[string]Command{}

// Register adds a command to the registry.
// Uppercase first letter = exported (usable from other packages).
func Register(c Command) {
	registry[c.Name()] = c
}

// Get looks up a command by name. Go functions can return multiple values:
// here the command itself and a bool saying whether it was found.
func Get(name string) (Command, bool) {
	c, ok := registry[name] // map lookup returns (value, found)
	return c, ok
}

// Usage prints the list of available commands.
func Usage() {
	// Collect the names into a slice (a dynamic array).
	// make([]string, 0, len(registry)) = empty slice with preallocated capacity.
	names := make([]string, 0, len(registry))
	for name := range registry { // range over a map gives keys
		names = append(names, name)
	}
	sort.Strings(names) // Go randomizes map order, so we sort for stable output

	// Fprintln writes to a chosen destination. os.Stderr is the error
	// stream, which is the right place for help/error text in CLI tools.
	fmt.Fprintln(os.Stderr, "Usage: opsctl <command> [arguments]")
	fmt.Fprintln(os.Stderr, "\nAvailable commands:")
	for _, name := range names { // _ ignores the index we don't need
		// %-10s = left-aligned string padded to 10 chars; \n = newline
		fmt.Fprintf(os.Stderr, "  %-10s %s\n", name, registry[name].Description())
	}
}
