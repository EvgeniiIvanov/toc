// Command toc is the entrypoint for the Theory of Computation
// mini-language pipeline and automata CLI.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/EvgeniiIvanov/toc/internal/regex"
)

const usage = `toc - Theory of Computation mini-language pipeline and automata CLI

Usage:
  toc
  toc help
  toc -h
  toc --help
  toc dot <regex>

Commands:
  help         Show this help message.
  dot <regex>  Compile a regular expression to an epsilon-NFA and print its Graphviz DOT graph.

With no arguments, toc prints this help message.
Help forms accept no extra arguments; any other command is a usage error.
`

type exitCode int

const (
	exitSuccess exitCode = 0
	exitUsage   exitCode = 2
)

func main() {
	os.Exit(int(run(os.Args[1:], os.Stdout, os.Stderr)))
}

// run executes the CLI with the given arguments, writing normal output to
// stdout and diagnostics to stderr. It returns the process exit code.
func run(args []string, stdout, stderr io.Writer) exitCode {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return exitSuccess
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) > 1 {
			return usageError(stderr, "help takes no arguments")
		}
		fmt.Fprint(stdout, usage)
		return exitSuccess
	case "dot":
		return runDot(args[1:], stdout, stderr)
	default:
		return usageError(stderr, fmt.Sprintf("unknown command %q", args[0]))
	}
}

func runDot(args []string, stdout, stderr io.Writer) exitCode {
	if len(args) != 1 {
		return usageError(stderr, "dot takes exactly one regular expression argument")
	}

	nfa, err := regex.Compile(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "toc: %s\n", err)
		return exitUsage
	}
	dot, err := nfa.DOT()
	if err != nil {
		fmt.Fprintf(stderr, "toc: %s\n", err)
		return exitUsage
	}

	fmt.Fprint(stdout, dot)
	return exitSuccess
}

func usageError(stderr io.Writer, message string) exitCode {
	fmt.Fprintf(stderr, "toc: %s\nRun 'toc help' for usage.\n", message)
	return exitUsage
}
