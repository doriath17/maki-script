package main

import (
	"bytes"
	"testing"
)

func TestStubReportsNotImplemented(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "no arguments",
			args: nil,
		},
		{
			name: "script invocation with arguments",
			args: []string{"script.maki", "--flag", "value"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			status := run(tt.args, &stdout, &stderr)

			if status != 1 {
				t.Errorf("exit status = %d, want 1", status)
			}
			if got := stdout.String(); got != "" {
				t.Errorf("stdout = %q, want empty", got)
			}
			if got, want := stderr.String(), "maki: not implemented\n"; got != want {
				t.Errorf("stderr = %q, want %q", got, want)
			}
		})
	}
}
