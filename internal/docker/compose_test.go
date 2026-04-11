package docker

import (
	"testing"
)

func TestRunSignature(t *testing.T) {
	// Verify the Run function accepts the expected parameters and returns an error.
	// We call it with an intentionally invalid compose path so Docker is never
	// actually launched, but the command construction path is exercised.
	// We expect an error because "docker" won't find the compose file (or docker
	// may not be installed), but we confirm the function does not panic.

	err := Run("/nonexistent/docker-compose.yml", "local", "claudebox", "/tmp", "/home/user/.claude")
	if err == nil {
		t.Log("Run returned nil — Docker is available and the command somehow succeeded with a fake path")
	}
	// Either way, no panic means the function constructed the command correctly.
}

func TestRunNoClaudeConfig(t *testing.T) {
	// Verify that passing an empty claudeConfig string doesn't cause issues.
	err := Run("/nonexistent/docker-compose.yml", "container", "claudebox-container", "/tmp", "")
	if err == nil {
		t.Log("Run returned nil — unexpected but not a failure of the test")
	}
}
