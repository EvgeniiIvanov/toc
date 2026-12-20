// Command toc is the entrypoint for the Theory of Computation
// mini-language pipeline and automata CLI.
package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `toc - Theory of Computation mini-language pipeline and automata CLI

Usage:
  toc <command> [arguments]

Commands:
  help    Show this help message.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI with the given arguments, writing normal output to
// stdout and diagnostics to stderr. It returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "toc: help takes no arguments")
			return 2
		}
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "toc: unknown command %q\nRun 'toc help' for usage.\n", args[0])
		return 2
	}
}
