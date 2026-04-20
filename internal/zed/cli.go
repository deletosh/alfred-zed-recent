package zed

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// CLIResult holds the resolved Zed CLI binary and whether it supports
// the direct CLI flags or needs a LaunchServices fallback.
type CLIResult struct {
	Path        string
	UseFallback bool // true → use `open -a "Zed"` instead
}

// ResolveCLI finds the best available way to launch Zed on this machine.
// Search order (stops at first hit):
//  1. /Applications/Zed.app/Contents/MacOS/cli   (canonical, avoids translocation)
//  2. /usr/local/bin/zed                          (symlink installed by Zed)
//  3. zed on $PATH
//  4. LaunchServices fallback via `open -a "Zed"` (always available if Zed is installed)
func ResolveCLI() CLIResult {
	candidates := []string{
		"/Applications/Zed.app/Contents/MacOS/cli",
		"/usr/local/bin/zed",
	}

	for _, path := range candidates {
		if isExecutable(path) {
			return CLIResult{Path: path}
		}
	}

	// Check $PATH
	if path, err := exec.LookPath("zed"); err == nil {
		return CLIResult{Path: path}
	}

	// LaunchServices fallback — works even if CLI symlink is broken
	return CLIResult{UseFallback: true}
}

// OpenProject opens the given path in Zed, reusing an existing window.
func OpenProject(path string) error {
	cli := ResolveCLI()
	if cli.UseFallback {
		return exec.Command("open", "-a", "Zed", path).Run()
	}
	return exec.Command(cli.Path, path).Run()
}

// OpenProjectNewWindow opens the path in a new Zed window.
func OpenProjectNewWindow(path string) error {
	cli := ResolveCLI()
	if cli.UseFallback {
		return exec.Command("open", "-n", "-a", "Zed", path).Run()
	}
	return exec.Command(cli.Path, "--new", path).Run()
}

// isExecutable reports whether the file at path exists and is executable.
func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	if err != nil {
		return false
	}
	return !info.IsDir() && info.Mode()&0o111 != 0
}

// --- path helpers used by project.go ---

func baseName(path string) string {
	return filepath.Base(path)
}

func abbreviateHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if len(path) >= len(home) && path[:len(home)] == home {
		return "~" + path[len(home):]
	}
	return path
}

func joinStrings(parts []string, sep string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += sep
		}
		result += p
	}
	return result
}
