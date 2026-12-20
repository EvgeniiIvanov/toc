package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "no arguments prints usage",
			args:       nil,
			wantCode:   0,
			wantStdout: usage,
		},
		{
			name:       "help command prints usage",
			args:       []string{"help"},
			wantCode:   0,
			wantStdout: usage,
		},
		{
			name:       "short help flag prints usage",
			args:       []string{"-h"},
			wantCode:   0,
			wantStdout: usage,
		},
		{
			name:       "long help flag prints usage",
			args:       []string{"--help"},
			wantCode:   0,
			wantStdout: usage,
		},
		{
			name:       "help with extra argument fails",
			args:       []string{"help", "extra"},
			wantCode:   2,
			wantStdout: "",
			wantStderr: "toc: help takes no arguments\n",
		},
		{
			name:       "unknown command fails with diagnostic",
			args:       []string{"frobnicate"},
			wantCode:   2,
			wantStdout: "",
			wantStderr: "toc: unknown command \"frobnicate\"\nRun 'toc help' for usage.\n",
		},
		{
			name:       "unknown flag fails with diagnostic",
			args:       []string{"--unknown"},
			wantCode:   2,
			wantStdout: "",
			wantStderr: "toc: unknown command \"--unknown\"\nRun 'toc help' for usage.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}

func TestUsageMentionsHelp(t *testing.T) {
	if !strings.Contains(usage, "help") {
		t.Fatalf("usage does not document the help command: %q", usage)
	}
}
