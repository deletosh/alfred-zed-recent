package zed

import (
	"time"
)

// Project represents a recently opened Zed workspace.
type Project struct {
	ID        int64     // workspace_id from SQLite
	Paths     []string  // one or more root folder paths
	UpdatedAt time.Time // last opened timestamp
}

// Title returns the display name shown as the Alfred result title.
// Uses the basename of the first (primary) path.
func (p Project) Title() string {
	if len(p.Paths) == 0 {
		return "(empty workspace)"
	}
	return baseName(p.Paths[0])
}

// Subtitle returns the path shown beneath the title in Alfred.
// Abbreviates $HOME to ~ and joins multiple roots with " · ".
func (p Project) Subtitle() string {
	if len(p.Paths) == 0 {
		return ""
	}
	parts := make([]string, len(p.Paths))
	for i, path := range p.Paths {
		parts[i] = abbreviateHome(path)
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return joinStrings(parts, " · ")
}

// Arg returns the argument passed to the Alfred Run Script action.
// Always the first (primary) absolute path.
func (p Project) Arg() string {
	if len(p.Paths) == 0 {
		return ""
	}
	return p.Paths[0]
}
