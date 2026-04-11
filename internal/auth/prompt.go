package auth

import (
	"fmt"
	"os"
	"strings"
)

// ResolveAuthMode determines the authentication mode based on CLI flags or an interactive prompt.
func ResolveAuthMode(useLocalAuth, useContainerAuth bool) (string, error) {
	if useLocalAuth && useContainerAuth {
		return "", fmt.Errorf("cannot use both --local-auth and --container-auth")
	}

	if useLocalAuth {
		return "local", nil
	}
	if useContainerAuth {
		return "container", nil
	}

	return promptUserForAuthMode()
}

// promptUserForAuthMode displays an interactive menu and reads the user's choice from stdin.
func promptUserForAuthMode() (string, error) {
	displayAuthMenu()

	userChoice, err := readLineFromStdin()
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}

	return parseAuthChoice(userChoice)
}

// displayAuthMenu prints the authentication options to stderr.
func displayAuthMenu() {
	fmt.Fprintln(os.Stderr, "How do you want to authenticate Claude?")
	fmt.Fprintln(os.Stderr, "  1) Use local ~/.claude config (reuse host auth)")
	fmt.Fprintln(os.Stderr, "  2) Login inside the container (persists via Docker volume)")
	fmt.Fprint(os.Stderr, "Choose [1/2]: ")
}

// readLineFromStdin reads a single line from stdin one byte at a time.
// This avoids buffered readers that consume extra bytes needed by Docker's TTY.
func readLineFromStdin() (string, error) {
	singleByte := make([]byte, 1)
	var line string

	for {
		bytesRead, err := os.Stdin.Read(singleByte)
		if err != nil {
			return "", err
		}
		if bytesRead > 0 && singleByte[0] == '\n' {
			break
		}
		line += string(singleByte[:bytesRead])
	}

	return strings.TrimSpace(line), nil
}

// parseAuthChoice maps a user's menu selection to an auth mode string.
func parseAuthChoice(choice string) (string, error) {
	switch choice {
	case "1":
		return "local", nil
	case "2":
		return "container", nil
	default:
		return "", fmt.Errorf("invalid choice: %s", choice)
	}
}
