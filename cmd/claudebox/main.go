package main

import (
	"os"

	"github.com/bloominggo/claudebox/internal/auth"
	"github.com/bloominggo/claudebox/internal/config"
	"github.com/bloominggo/claudebox/internal/docker"
	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags "-X main.version=v1.0.0".
// Defaults to "dev" for local development builds.
var version = "dev"

var (
	useLocalAuth     bool
	useContainerAuth bool
)

func main() {
	rootCmd := buildRootCommand()
	registerFlags(rootCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(docker.ExitCode(err))
	}
}

// buildRootCommand creates the Cobra root command for claudebox.
func buildRootCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "claudebox [flags] [project-dir]",
		Short:   "Launch Claude Code CLI in a sandboxed Docker container",
		Version: version,
		Args:    cobra.MaximumNArgs(1),
		RunE:    runClaudebox,
	}
}

// registerFlags adds CLI flags and constraints to the root command.
func registerFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&useLocalAuth, "local-auth", false, "Use local ~/.claude config (reuse host auth)")
	cmd.Flags().BoolVar(&useContainerAuth, "container-auth", false, "Login inside the container (persists via Docker volume)")
	cmd.MarkFlagsMutuallyExclusive("local-auth", "container-auth")
}

// runClaudebox is the main execution flow for the CLI.
func runClaudebox(cmd *cobra.Command, args []string) error {
	authMode, err := auth.ResolveAuthMode(useLocalAuth, useContainerAuth)
	if err != nil {
		return err
	}

	projectDir, err := config.ResolveProjectDir(args)
	if err != nil {
		return err
	}

	return launchContainer(authMode, projectDir)
}

// launchContainer starts the Docker container with the appropriate auth mode.
func launchContainer(authMode, projectDir string) error {
	switch authMode {
	case "local":
		return launchWithLocalAuth(projectDir)
	case "container":
		return launchWithContainerAuth(projectDir)
	default:
		return nil
	}
}

// launchWithLocalAuth bind-mounts the host's ~/.claude directory into the container.
func launchWithLocalAuth(projectDir string) error {
	claudeConfigDir, err := config.ClaudeConfigDir()
	if err != nil {
		return err
	}

	return docker.Run(docker.RunConfig{
		Image:        docker.DefaultImage,
		ProjectDir:   projectDir,
		ClaudeConfig: claudeConfigDir,
	})
}

// launchWithContainerAuth uses a named Docker volume for auth that persists across sessions.
func launchWithContainerAuth(projectDir string) error {
	return docker.Run(docker.RunConfig{
		Image:      docker.DefaultImage,
		ProjectDir: projectDir,
		VolumeName: config.DefaultVolumeName,
	})
}
