package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
	}{
		{name: "no arguments"},
		{name: "help", args: []string{"--help"}},
		{name: "short help", args: []string{"-h"}},
		{name: "unknown command", args: []string{"unknown"}, code: 2},
		{name: "extra argument", args: []string{"--help", "extra"}, code: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.code {
				t.Fatalf("exit code = %d, want %d", code, tt.code)
			}
			if tt.code == 0 {
				if !strings.Contains(stdout.String(), "Usage: gh directory-canopy") || stderr.Len() > 0 {
					t.Fatalf("stdout = %q, stderr = %q", &stdout, &stderr)
				}
			} else if stdout.Len() > 0 || !strings.Contains(stderr.String(), "Unexpected argument") {
				t.Fatalf("stdout = %q, stderr = %q", &stdout, &stderr)
			}
		})
	}
}
