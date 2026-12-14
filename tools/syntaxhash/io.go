package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func readJSON(path string, value any) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, value)
}

func writeJSON(path string, value any) error {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	return os.WriteFile(path, body, 0o644)
}

func repoPath(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, path)
}

func repoRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		next := filepath.Dir(dir)
		if next == dir {
			return "", os.ErrNotExist
		}
		dir = next
	}
}

func basisPoints(part, total int) int {
	if total == 0 {
		return 0
	}
	return part * 10000 / total
}

func ignoredByGoTool(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || strings.HasPrefix(name, "go-build")
}

func scratchDirs() map[string]bool {
	dirs := map[string]bool{}
	for _, dir := range []string{os.TempDir(), os.Getenv("GOTMPDIR")} {
		if dir == "" {
			continue
		}
		dirs[filepath.Clean(dir)] = true
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			dirs[resolved] = true
		}
	}
	return dirs
}
