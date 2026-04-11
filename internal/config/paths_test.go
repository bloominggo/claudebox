package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveProjectDir_EmptyArgs(t *testing.T) {
	dir, err := ResolveProjectDir(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}

	if dir != cwd {
		t.Fatalf("expected %q, got %q", cwd, dir)
	}
}

func TestResolveProjectDir_ValidDir(t *testing.T) {
	tmp := t.TempDir()
	dir, err := ResolveProjectDir([]string{tmp})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !filepath.IsAbs(dir) {
		t.Fatalf("expected absolute path, got %q", dir)
	}
}

func TestResolveProjectDir_NonexistentDir(t *testing.T) {
	_, err := ResolveProjectDir([]string{"/nonexistent/path/that/does/not/exist"})
	if err == nil {
		t.Fatal("expected error for nonexistent directory, got nil")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("unexpected error message: %s", err)
	}
}

func TestResolveProjectDir_FileNotDir(t *testing.T) {
	tmp := t.TempDir()
	fpath := filepath.Join(tmp, "afile.txt")
	if err := os.WriteFile(fpath, []byte("hello"), 0o644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	_, err := ResolveProjectDir([]string{fpath})
	if err == nil {
		t.Fatal("expected error for file path, got nil")
	}
	if !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("unexpected error message: %s", err)
	}
}

func TestClaudeConfigDir(t *testing.T) {
	dir, err := ClaudeConfigDir()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasSuffix(dir, ".claude") {
		t.Fatalf("expected path ending in .claude, got %q", dir)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("config dir does not exist: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("config path is not a directory: %q", dir)
	}
}
