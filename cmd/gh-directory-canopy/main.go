// Command gh-directory-canopy manages a project's directory structure reference.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "--help" || args[0] == "-h")) {
		fmt.Fprintln(stdout, "Usage: gh directory-canopy [--help]")
		fmt.Fprintln(stdout, "Manage a reference for a project's directory structure.")
		return 0
	}

	fmt.Fprintf(stderr, "Unexpected argument %q. Run 'gh directory-canopy --help' for usage.\n", args[0])
	return 2
}
