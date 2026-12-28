// Command gh-directory-canopy manages a project's directory structure reference.
package main

import (
	"context"
	"io"
	"os"

	"github.com/flarebyte/gh-directory-canopy/internal/canopy"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return canopy.Run(context.Background(), args, stdout, stderr)
}
