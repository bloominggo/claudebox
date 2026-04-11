package docker

import (
	"testing"
)

func TestBuildRunArgs_LocalAuth(t *testing.T) {
	cfg := RunConfig{
		Image:        "bloominggo/claudebox:latest",
		ProjectDir:   "/home/user/project",
		ClaudeConfig: "/home/user/.claude",
	}

	args := buildRunArgs(cfg)

	assertContains(t, args, "run")
	assertContains(t, args, "--rm")
	assertContains(t, args, "-it")
	assertContains(t, args, "/home/user/project:/home/claude/workspace:rw")
	assertContains(t, args, "/home/user/.claude:/home/claude/.claude")
	assertContains(t, args, "bloominggo/claudebox:latest")
}

func TestBuildRunArgs_ContainerAuth(t *testing.T) {
	cfg := RunConfig{
		Image:      "bloominggo/claudebox:v1.0.0",
		ProjectDir: "/home/user/project",
		VolumeName: "claudebox-config",
	}

	args := buildRunArgs(cfg)

	assertContains(t, args, "claudebox-config:/home/claude/.claude")
	assertContains(t, args, "bloominggo/claudebox:v1.0.0")
}

func TestBuildRunArgs_ImageIsLast(t *testing.T) {
	cfg := RunConfig{
		Image:      "bloominggo/claudebox:latest",
		ProjectDir: "/tmp",
		VolumeName: "vol",
	}

	args := buildRunArgs(cfg)
	lastArg := args[len(args)-1]

	if lastArg != "bloominggo/claudebox:latest" {
		t.Fatalf("expected image as last arg, got %q", lastArg)
	}
}

func TestExitCode_NilError(t *testing.T) {
	// Non-ExitError should return 1 as fallback.
	code := ExitCode(nil)
	if code != 1 {
		t.Fatalf("expected 1, got %d", code)
	}
}

// assertContains checks that a string slice contains the expected value.
func assertContains(t *testing.T, args []string, expected string) {
	t.Helper()
	for _, arg := range args {
		if arg == expected {
			return
		}
	}
	t.Errorf("expected args to contain %q, got %v", expected, args)
}
