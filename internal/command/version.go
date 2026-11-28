package command

import "fmt"

// version is a constant, so it can't change at runtime.
const version = "0.1.0"

// An empty struct: this command needs no data, only methods.
type versionCmd struct{}

// (versionCmd) is the "receiver": it attaches this method to the type.
// Together, these three methods satisfy the Command interface.
// Go checks this automatically; there is no "implements" keyword.
func (versionCmd) Name() string        { return "version" }
func (versionCmd) Description() string { return "Print the opsctl version" }

// args is unused here, but the interface requires it.
func (versionCmd) Run(args []string) error {
	fmt.Println("opsctl v" + version)
	return nil // nil means "no error"
}

// init() runs automatically when the package loads, before main().
// Each command file registers itself here. This is why you never have
// to edit a central list when you add a command.
func init() {
	Register(versionCmd{}) // versionCmd{} creates an instance of the struct
}
