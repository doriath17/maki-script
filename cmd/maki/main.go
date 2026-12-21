// Command maki is a Phase 0 placeholder.
//
// It is intentionally non-functional and is not the CLI contract described in
// specs/cli-contract.md. Later phases replace this stub with the real CLI.
package main

import (
	"fmt"
	"io"
	"os"
)

// run is the process-independent entry point for the placeholder stub. It
// ignores its arguments and environment, reports that the command is not
// implemented on stderr, writes nothing to stdout, and returns exit status 1.
func run(args []string, stdout, stderr io.Writer) int {
	_ = args
	_ = stdout
	fmt.Fprintln(stderr, "maki: not implemented")
	return 1
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
