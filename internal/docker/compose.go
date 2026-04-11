package docker

import (
	"fmt"
	"os"
	"os/exec"
)

// Run executes docker compose with the given profile and service.
func Run(composePath, profile, service, projectDir, claudeConfigDir string) error {
	composeArgs := buildComposeArgs(composePath, profile, service)
	composeEnv := buildComposeEnv(projectDir, claudeConfigDir)

	cmd := createInteractiveCommand("docker", composeArgs, composeEnv)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker compose failed: %w", err)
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

// buildComposeArgs constructs the argument list for docker compose.
func buildComposeArgs(composePath, profile, service string) []string {
	return []string{
		"compose",
		"-f", composePath,
		"--profile", profile,
		"run", "--rm",
		service,
	}
}

// buildComposeEnv creates the environment variables needed by docker-compose.yml.
func buildComposeEnv(projectDir, claudeConfigDir string) []string {
	env := append(os.Environ(), "PROJECT_DIR="+projectDir)
	if claudeConfigDir != "" {
		env = append(env, "CLAUDE_CONFIG="+claudeConfigDir)
	}
	return env
}

// createInteractiveCommand creates an exec.Cmd with stdin/stdout/stderr
// attached for TTY passthrough.
func createInteractiveCommand(name string, args []string, env []string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd
}
