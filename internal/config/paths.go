package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultVolumeName is the Docker volume used for container-managed auth.
const DefaultVolumeName = "claudebox-config"

// ClaudeConfigDir returns the path to ~/.claude, creating it if necessary.
func ClaudeConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".claude")
	if err := ensureDirectoryExists(configDir); err != nil {
		return "", err
	}
	return configDir, nil
}

// ResolveProjectDir returns the absolute path to the project directory from CLI args.
func ResolveProjectDir(args []string) (string, error) {
	rawDir := extractDirFromArgs(args)

	absoluteDir, err := filepath.Abs(rawDir)
	if err != nil {
		return "", fmt.Errorf("failed to resolve path %s: %w", rawDir, err)
	}

	if err := validateIsDirectory(absoluteDir); err != nil {
		return "", err
	}
	return absoluteDir, nil
}

// ensureDirectoryExists creates a directory with owner-only permissions if it doesn't exist.
func ensureDirectoryExists(dirPath string) error {
	if err := os.MkdirAll(dirPath, 0o700); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dirPath, err)
	}
	return nil
}

// extractDirFromArgs returns the first CLI argument or the current working directory.
func extractDirFromArgs(args []string) string {
	if len(args) > 0 {
		return args[0]
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}

// validateIsDirectory checks that a path exists and is a directory.
func validateIsDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("project directory does not exist (%s): %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("path is not a directory: %s", path)
	}
	return nil
}
