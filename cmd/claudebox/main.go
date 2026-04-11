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

	composePath, err := config.ComposePath()
	if err != nil {
		return err
	}

	return launchContainer(authMode, composePath, projectDir)
}

// launchContainer starts the Docker container with the appropriate auth profile.
func launchContainer(authMode, composePath, projectDir string) error {
	switch authMode {
	case "local":
		return launchWithLocalAuth(composePath, projectDir)
	case "container":
		return docker.Run(composePath, "container", "claudebox-container", projectDir, "")
	default:
		return nil
	}
}

// launchWithLocalAuth resolves the host's Claude config and runs the local-auth container.
func launchWithLocalAuth(composePath, projectDir string) error {
	claudeConfigDir, err := config.ClaudeConfigDir()
	if err != nil {
		return err
	}
	return docker.Run(composePath, "local", "claudebox", projectDir, claudeConfigDir)
}
