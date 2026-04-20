package zed

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
// The child process is detached so the caller returns immediately — important
// for Alfred, which keeps its HUD on screen until the script action exits.
func OpenProject(path string) error {
	cli := ResolveCLI()
	if cli.UseFallback {
		return launchDetached("open", "-a", "Zed", path)
	}
	return launchDetached(cli.Path, path)
}

// OpenProjectNewWindow opens the path in a new Zed window.
func OpenProjectNewWindow(path string) error {
	cli := ResolveCLI()
	if cli.UseFallback {
		return launchDetached("open", "-n", "-a", "Zed", path)
	}
	return launchDetached(cli.Path, "--new", path)
}

// OpenEmptyWindow launches a new, empty Zed window (no folder attached).
func OpenEmptyWindow() error {
	cli := ResolveCLI()
	if cli.UseFallback {
		return launchDetached("open", "-n", "-a", "Zed")
	}
	return launchDetached(cli.Path, "--new")
}

// launchDetached starts a process without waiting for it to finish, so Alfred
// can dismiss its HUD immediately even if Zed is still booting up.
func launchDetached(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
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

// LooksLikePath reports whether a query should be treated as a filesystem
// path rather than a project-name search.
func LooksLikePath(q string) bool {
	return strings.HasPrefix(q, "/") ||
		strings.HasPrefix(q, "~") ||
		strings.HasPrefix(q, "./") ||
		strings.HasPrefix(q, "../")
}

// ExpandPath resolves ~ and relative prefixes to an absolute path. Returns
// (path, true) on success, ("", false) if the home directory can't be found.
func ExpandPath(p string) (string, bool) {
	if strings.HasPrefix(p, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		p = filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", false
	}
	return abs, true
}

// Abbreviate replaces $HOME with ~ in an absolute path for display.
func Abbreviate(p string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	if strings.HasPrefix(p, home) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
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
