package main

import (
	"bytes"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
)

const wantUsage = `toc - Theory of Computation mini-language pipeline and automata CLI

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

const wantLiteralDot = `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=circle];
  q1 [shape=doublecircle];
  start -> q0;
  q0 -> q1 [label="a"];
}
`

const wantEmptyRegexDot = `digraph nfa {
  rankdir=LR;
  node [shape=circle];
  start [shape=point];
  q0 [shape=doublecircle];
  start -> q0;
}
`

type runCase struct {
	name       string
	args       []string
	wantCode   exitCode
	wantStdout string
	wantStderr string
}

func runCases() []runCase {
	return []runCase{
		{
			name:       "no arguments prints usage",
			args:       nil,
			wantCode:   exitSuccess,
			wantStdout: wantUsage,
		},
		{
			name:       "help command prints usage",
			args:       []string{"help"},
			wantCode:   exitSuccess,
			wantStdout: wantUsage,
		},
		{
			name:       "short help flag prints usage",
			args:       []string{"-h"},
			wantCode:   exitSuccess,
			wantStdout: wantUsage,
		},
		{
			name:       "long help flag prints usage",
			args:       []string{"--help"},
			wantCode:   exitSuccess,
			wantStdout: wantUsage,
		},
		{
			name:       "help command with extra argument is usage error",
			args:       []string{"help", "extra"},
			wantCode:   exitUsage,
			wantStderr: "toc: help takes no arguments\nRun 'toc help' for usage.\n",
		},
		{
			name:       "short help flag with extra argument is usage error",
			args:       []string{"-h", "extra"},
			wantCode:   exitUsage,
			wantStderr: "toc: help takes no arguments\nRun 'toc help' for usage.\n",
		},
		{
			name:       "long help flag with extra argument is usage error",
			args:       []string{"--help", "extra"},
			wantCode:   exitUsage,
			wantStderr: "toc: help takes no arguments\nRun 'toc help' for usage.\n",
		},
		{
			name:       "unknown command fails with diagnostic",
			args:       []string{"frobnicate"},
			wantCode:   exitUsage,
			wantStderr: "toc: unknown command \"frobnicate\"\nRun 'toc help' for usage.\n",
		},
		{
			name:       "unknown flag fails with diagnostic",
			args:       []string{"--unknown"},
			wantCode:   exitUsage,
			wantStderr: "toc: unknown command \"--unknown\"\nRun 'toc help' for usage.\n",
		},
		{
			name:       "unknown command with arguments reports the command",
			args:       []string{"frobnicate", "one", "two"},
			wantCode:   exitUsage,
			wantStderr: "toc: unknown command \"frobnicate\"\nRun 'toc help' for usage.\n",
		},
		{
			name:       "empty command is a usage error",
			args:       []string{""},
			wantCode:   exitUsage,
			wantStderr: "toc: unknown command \"\"\nRun 'toc help' for usage.\n",
		},
		{
			name:       "unknown command with newline and quotes stays single-line",
			args:       []string{"bad\ncommand\t\"quoted\"'"},
			wantCode:   exitUsage,
			wantStderr: "toc: unknown command \"bad\\ncommand\\t\\\"quoted\\\"'\"\nRun 'toc help' for usage.\n",
		},
		{
			name:       "dot compiles literal regex to DOT",
			args:       []string{"dot", "a"},
			wantCode:   exitSuccess,
			wantStdout: wantLiteralDot,
		},
		{
			name:       "dot compiles empty regex to epsilon NFA DOT",
			args:       []string{"dot", ""},
			wantCode:   exitSuccess,
			wantStdout: wantEmptyRegexDot,
		},
		{
			name:       "dot without regex is usage error",
			args:       []string{"dot"},
			wantCode:   exitUsage,
			wantStderr: "toc: dot takes exactly one regular expression argument\nRun 'toc help' for usage.\n",
		},
		{
			name:       "dot with extra argument is usage error",
			args:       []string{"dot", "a", "b"},
			wantCode:   exitUsage,
			wantStderr: "toc: dot takes exactly one regular expression argument\nRun 'toc help' for usage.\n",
		},
		{
			name:       "dot reports malformed regex on stderr",
			args:       []string{"dot", "*"},
			wantCode:   exitUsage,
			wantStderr: "toc: regex: unexpected repetition operator '*' at position 1\n",
		},
		{
			name:       "dot reports unclosed group on stderr",
			args:       []string{"dot", "("},
			wantCode:   exitUsage,
			wantStderr: "toc: regex: missing closing ')' at end of pattern\n",
		},
	}
}

func checkRunResult(t *testing.T, tt runCase, code exitCode, stdout, stderr string) {
	t.Helper()

	if code != tt.wantCode {
		t.Errorf("exit code = %d, want %d", code, tt.wantCode)
	}
	if stdout != tt.wantStdout {
		t.Errorf("stdout = %q, want %q", stdout, tt.wantStdout)
	}
	if stderr != tt.wantStderr {
		t.Errorf("stderr = %q, want %q", stderr, tt.wantStderr)
	}
}

func TestRun(t *testing.T) {
	for _, tt := range runCases() {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			checkRunResult(t, tt, code, stdout.String(), stderr.String())
		})
	}
}

func TestCLIProcess(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "toc")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	for _, tt := range runCases() {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(bin, tt.args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			code := exitSuccess
			if err := cmd.Run(); err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("run toc: %v", err)
				}
				code = exitCode(exitErr.ExitCode())
			}

			checkRunResult(t, tt, code, stdout.String(), stderr.String())
		})
	}
}
