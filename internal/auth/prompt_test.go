package auth

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestResolveAuthMode_BothFlags(t *testing.T) {
	_, err := ResolveAuthMode(true, true)
	if err == nil {
		t.Fatal("expected error when both flags are set, got nil")
	}
	if !strings.Contains(err.Error(), "cannot use both") {
		t.Fatalf("unexpected error message: %s", err)
	}
}

func TestResolveAuthMode_LocalFlag(t *testing.T) {
	mode, err := ResolveAuthMode(true, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mode != "local" {
		t.Fatalf("expected 'local', got %q", mode)
	}
}

func TestResolveAuthMode_ContainerFlag(t *testing.T) {
	mode, err := ResolveAuthMode(false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mode != "container" {
		t.Fatalf("expected 'container', got %q", mode)
	}
}

func TestResolveAuthMode_Interactive(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"choose local", "1\n", "local", false},
		{"choose container", "2\n", "container", false},
		{"invalid choice", "3\n", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Replace stdin with a pipe containing the test input.
			origStdin := os.Stdin
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("failed to create pipe: %v", err)
			}
			os.Stdin = r

			// Discard stderr to suppress prompts.
			origStderr := os.Stderr
			devNull, _ := os.Open(os.DevNull)
			defer devNull.Close()
			os.Stderr = devNull

			// Write test input and close the writer.
			_, _ = io.WriteString(w, tt.input)
			w.Close()

			mode, err := ResolveAuthMode(false, false)

			os.Stdin = origStdin
			os.Stderr = origStderr

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if mode != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, mode)
			}
		})
	}
}
