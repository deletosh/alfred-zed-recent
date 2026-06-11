package zed

import (
	"database/sql"
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	// Pure-Go SQLite driver — no cgo, supports universal binary builds.
	_ "modernc.org/sqlite"
)

// RecentProjects reads the Zed SQLite database at dbPath and returns up to
// limit workspaces ordered by most recently opened.
func RecentProjects(dbPath string, limit int) ([]Project, error) {
	// Open read-only WITHOUT immutable=1: immutable mode skips WAL replay,
	// and Zed keeps most data (including the schema) in an un-checkpointed
	// -wal file, which made the DB look empty ("no such table: workspaces").
	// WAL-mode readers don't block Zed's writer, so mode=ro is safe.
	dsn := fmt.Sprintf("file:%s?mode=ro", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	// Schema has evolved across Zed versions:
	//   - Newest:  `paths`              TEXT (newline-separated)
	//   - Newer:   `local_paths_array`  TEXT (newline-separated)
	//   - Older:   `local_paths`        BLOB (bincode Vec<PathBuf>)
	// Probe in that order and use the first column present.
	hasPaths, err := hasColumn(db, "workspaces", "paths")
	if err != nil {
		return nil, fmt.Errorf("schema detection: %w", err)
	}
	if hasPaths {
		return queryWithTextColumn(db, "paths", limit)
	}

	hasArray, err := hasColumn(db, "workspaces", "local_paths_array")
	if err != nil {
		return nil, fmt.Errorf("schema detection: %w", err)
	}
	if hasArray {
		return queryWithTextColumn(db, "local_paths_array", limit)
	}

	return queryWithBlob(db, limit)
}

// hasColumn returns true if the given table has the named column.
func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// queryWithTextColumn handles Zed versions that store paths as plain text in
// a single column (newline-separated absolute paths). Column name is validated
// by the caller via hasColumn — safe to interpolate.
func queryWithTextColumn(db *sql.DB, column string, limit int) ([]Project, error) {
	q := fmt.Sprintf(`
		SELECT workspace_id, %[1]s, timestamp
		FROM   workspaces
		WHERE  %[1]s IS NOT NULL
		  AND  %[1]s != ''
		ORDER  BY timestamp DESC
		LIMIT  ?`, column)

	rows, err := db.Query(q, limit)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var id int64
		var pathsRaw string
		var ts string

		if err := rows.Scan(&id, &pathsRaw, &ts); err != nil {
			return nil, err
		}

		paths := splitPaths(pathsRaw)
		if len(paths) == 0 {
			continue
		}

		projects = append(projects, Project{
			ID:        id,
			Paths:     paths,
			UpdatedAt: parseTimestamp(ts),
		})
	}

	return projects, rows.Err()
}

// queryWithBlob handles older Zed versions that store paths as a bincode BLOB.
// Bincode format: u64-LE count, then for each path: u64-LE byte-length + UTF-8 bytes.
func queryWithBlob(db *sql.DB, limit int) ([]Project, error) {
	const q = `
		SELECT workspace_id, local_paths, timestamp
		FROM   workspaces
		WHERE  local_paths IS NOT NULL
		ORDER  BY timestamp DESC
		LIMIT  ?`

	rows, err := db.Query(q, limit)
	if err != nil {
		return nil, fmt.Errorf("query (blob): %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var id int64
		var blob []byte
		var ts string

		if err := rows.Scan(&id, &blob, &ts); err != nil {
			return nil, err
		}

		paths, err := decodeBlobPaths(blob)
		if err != nil || len(paths) == 0 {
			continue
		}

		projects = append(projects, Project{
			ID:        id,
			Paths:     paths,
			UpdatedAt: parseTimestamp(ts),
		})
	}

	return projects, rows.Err()
}

// decodeBlobPaths decodes a bincode-serialised Vec<PathBuf>.
// Format: [u64-LE count] ([u64-LE len] [utf8 bytes])...
func decodeBlobPaths(blob []byte) ([]string, error) {
	if len(blob) < 8 {
		return nil, fmt.Errorf("blob too short")
	}

	count := binary.LittleEndian.Uint64(blob[:8])
	offset := 8

	paths := make([]string, 0, count)
	for i := uint64(0); i < count; i++ {
		if offset+8 > len(blob) {
			return nil, fmt.Errorf("blob truncated at path %d length", i)
		}
		length := binary.LittleEndian.Uint64(blob[offset : offset+8])
		offset += 8

		if offset+int(length) > len(blob) {
			return nil, fmt.Errorf("blob truncated at path %d data", i)
		}
		path := string(blob[offset : offset+int(length)])
		offset += int(length)

		if path != "" {
			paths = append(paths, path)
		}
	}

	return paths, nil
}

// splitPaths splits the local_paths_array value into individual paths.
// Zed stores them newline-separated; trim whitespace and filter empties.
func splitPaths(raw string) []string {
	parts := strings.Split(raw, "\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseTimestamp parses Zed's timestamp string into a time.Time.
// Returns zero time on parse failure (non-fatal).
func parseTimestamp(ts string) time.Time {
	formats := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, ts); err == nil {
			return t
		}
	}
	return time.Time{}
}
