package auth

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
)

func openBrowser(targetURL string) error {
	commandName, args, err := browserOpenCommand(runtime.GOOS, targetURL)
	if err != nil {
		return err
	}
	return exec.Command(commandName, args...).Start() //nolint:gosec // Command is selected from a fixed platform allowlist and URL scheme is validated.
}

func browserOpenCommand(goos, targetURL string) (string, []string, error) {
	parsedURL, err := url.Parse(targetURL)
	if err != nil || !parsedURL.IsAbs() {
		return "", nil, fmt.Errorf("invalid browser URL %q", targetURL)
	}
	if parsedURL.Scheme != "https" && parsedURL.Scheme != "http" {
		return "", nil, fmt.Errorf("unsupported browser URL scheme %q", parsedURL.Scheme)
	}
	if parsedURL.Host == "" {
		return "", nil, fmt.Errorf("invalid browser URL %q", targetURL)
	}

	switch goos {
	case "darwin":
		return "open", []string{targetURL}, nil
	default: // "linux", "freebsd", "openbsd", "netbsd"
		return "xdg-open", []string{targetURL}, nil
	}
}
