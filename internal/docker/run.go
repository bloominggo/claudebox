package docker

import (
	"fmt"
	"os"
	"os/exec"
)

// DefaultImage is the Docker Hub image used when no override is provided.
const DefaultImage = "bloominggo/claudebox:latest"

// RunConfig holds all the settings needed to launch a claudebox container.
type RunConfig struct {
	Image          string // Docker image to run (e.g. "bloominggo/claudebox:latest")
	ProjectDir     string // Host directory to mount as the workspace
	ClaudeConfig   string // Host path to ~/.claude (empty for container-managed auth)
	VolumeName     string // Named volume for container-managed auth (e.g. "claudebox-config")
}

// Run starts the claudebox Docker container with the given configuration.
func Run(cfg RunConfig) error {
	args := buildRunArgs(cfg)
	cmd := createInteractiveCommand("docker", args)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker run failed: %w", err)
	}
	return nil
}

// ExitCode extracts the process exit code from an error returned by Run.
// Returns 1 as a fallback if the error is not an *exec.ExitError.
func ExitCode(err error) int {
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return 1
}

// buildRunArgs constructs the argument list for `docker run`.
func buildRunArgs(cfg RunConfig) []string {
	args := []string{
		"run", "--rm", "-it",
	}

	args = appendWorkspaceMount(args, cfg.ProjectDir)
	args = appendAuthMount(args, cfg.ClaudeConfig, cfg.VolumeName)
	args = append(args, cfg.Image)

	return args
}

// appendWorkspaceMount adds the project directory bind-mount to the args.
func appendWorkspaceMount(args []string, projectDir string) []string {
	return append(args, "-v", projectDir+":/home/claude/workspace:rw")
}

// appendAuthMount adds the auth volume or bind-mount depending on the auth mode.
// Local auth: bind-mounts the host's ~/.claude directory.
// Container auth: uses a named Docker volume that persists across sessions.
func appendAuthMount(args []string, claudeConfig, volumeName string) []string {
	if claudeConfig != "" {
		return append(args, "-v", claudeConfig+":/home/claude/.claude")
	}
	return append(args, "-v", volumeName+":/home/claude/.claude")
}

// createInteractiveCommand creates an exec.Cmd with stdin/stdout/stderr
// attached for TTY passthrough.
func createInteractiveCommand(name string, args []string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd
}
