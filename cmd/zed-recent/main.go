package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	aw "github.com/deanishe/awgo"
	"github.com/deletosh/alfred-zed-recent/internal/zed"
)

var wf *aw.Workflow

func init() {
	wf = aw.New()
}

func main() {
	wf.Run(run)
}

func run() {
	// --- parse args ---
	args := wf.Args()
	query := ""
	if len(args) > 0 {
		query = strings.TrimSpace(strings.Join(args, " "))
	}

	// If the arg starts with a dispatch prefix, handle the action and exit.
	// This is called from the downstream Run Script via the same binary.
	if len(args) == 1 {
		switch {
		case args[0] == "newwindow":
			if err := zed.OpenEmptyWindow(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case strings.HasPrefix(args[0], "new:"):
			path := strings.TrimPrefix(args[0], "new:")
			if err := zed.OpenProjectNewWindow(path); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		case strings.HasPrefix(args[0], "finder:"):
			path := strings.TrimPrefix(args[0], "finder:")
			cmd := exec.Command("open", "-R", path)
			if err := cmd.Start(); err == nil {
				_ = cmd.Process.Release()
			}
			return
		}
	}

	// --- mode: new empty window (zn keyword) ---
	// The `zn` Script Filter passes "--mode=new" as arg[0].
	if len(args) >= 1 && args[0] == "--mode=new" {
		wf.NewItem("New Zed window").
			Subtitle("Open an empty Zed window").
			Arg("newwindow").
			UID("new-window").
			Valid(true).
			Icon(&aw.Icon{Value: "icon.png"})
		wf.SendFeedback()
		return
	}

	// --- resolve DB ---
	db := dbPath()
	if _, err := os.Stat(db); os.IsNotExist(err) {
		wf.NewItem("Zed database not found").
			Subtitle("Open at least one project in Zed first · " + db).
			Valid(false).
			Icon(aw.IconError)
		wf.SendFeedback()
		return
	}

	// --- fetch projects ---
	limit := envInt("ZED_LIMIT", 50)
	projects, err := zed.RecentProjects(db, limit)
	if err != nil {
		wf.FatalError(fmt.Errorf("reading Zed database: %w", err))
		return
	}

	if len(projects) == 0 {
		wf.NewItem("No recent projects found").
			Subtitle("Open a project in Zed to populate this list").
			Valid(false)
		wf.SendFeedback()
		return
	}

	// --- build Alfred items ---
	for _, p := range projects {
		item := wf.NewItem(p.Title()).
			Subtitle(p.Subtitle()).
			Arg(p.Arg()).
			UID(fmt.Sprintf("%d", p.ID)).
			Valid(true).
			Icon(&aw.Icon{Value: "icon.png"})

		// ⌘↵ — open in a new window
		item.NewModifier(aw.ModCmd).
			Subtitle("Open in new window").
			Arg("new:" + p.Arg()).
			Valid(true)

		// ⌥↵ — reveal in Finder
		item.NewModifier(aw.ModAlt).
			Subtitle("Reveal in Finder").
			Arg("finder:" + p.Arg()).
			Valid(true)
	}

	// --- fuzzy filter if user typed something ---
	if query != "" {
		wf.Filter(query)
	}

	// --- path fallback ---
	// If the filter consumed every recent item and the user's query looks like
	// a path, offer to open that path directly even though it isn't a recent.
	if query != "" && wf.IsEmpty() && zed.LooksLikePath(query) {
		if expanded, ok := zed.ExpandPath(query); ok {
			if info, err := os.Stat(expanded); err == nil {
				kind := "folder"
				if !info.IsDir() {
					kind = "file"
				}
				wf.NewItem("Open " + zed.Abbreviate(expanded) + " in Zed").
					Subtitle(fmt.Sprintf("Not in recents · opens this %s", kind)).
					Arg(expanded).
					UID("fallback:" + expanded).
					Valid(true).
					Icon(&aw.Icon{Value: "icon.png"})

				wf.SendFeedback()
				return
			}
		}
	}

	wf.SendFeedback()
}

// dbPath returns the Zed SQLite database path for the configured channel.
// Respects the ZED_CHANNEL workflow variable (default: 0-stable).
func dbPath() string {
	home, _ := os.UserHomeDir()
	channel := os.Getenv("ZED_CHANNEL")
	if channel == "" {
		channel = "0-stable"
	}
	return filepath.Join(home, "Library", "Application Support", "Zed", "db", channel, "db.sqlite")
}

// envInt reads an environment variable as int, returning fallback on error.
func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

