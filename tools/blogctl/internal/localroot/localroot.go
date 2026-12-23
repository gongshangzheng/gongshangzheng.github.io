package localroot

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Resolve determines the repository root for a command. Precedence:
// 1. explicit --root flag ("" when not given)
// 2. BLOGCTL_ROOT environment variable
// 3. saved location from ~/.blogctl/root (written by blogctl root init)
// 4. walk up from the working directory looking for config.json (repo marker)
func Resolve(flagRoot string) (string, error) {
	if flagRoot != "" {
		return abs(flagRoot)
	}
	if env := strings.TrimSpace(os.Getenv("BLOGCTL_ROOT")); env != "" {
		return abs(env)
	}
	if saved, err := loadSaved(); err == nil && saved != "" {
		if info, statErr := os.Stat(saved); statErr == nil && info.IsDir() {
			return saved, nil
		}
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	dir := wd
	for {
		if fileExists(filepath.Join(dir, "config.json")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("no blog repository found: run inside the repo, set BLOGCTL_ROOT, or run `blogctl root init <dir>` once")
}

// Save persists the blog repository location for use without --root.
func Save(root string) (string, error) {
	absRoot, err := abs(root)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return "", fmt.Errorf("stat %s: %w", absRoot, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a directory", absRoot)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	path := SavePath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(absRoot+"\n"), 0o644); err != nil {
		return "", err
	}
	return absRoot, nil
}

// Show reports the effective root (no repo required) plus where it came from.
func Show(flagRoot string) (string, string, error) {
	if flagRoot != "" {
		root, err := abs(flagRoot)
		return root, "flag --root", err
	}
	if env := strings.TrimSpace(os.Getenv("BLOGCTL_ROOT")); env != "" {
		root, err := abs(env)
		return root, "env BLOGCTL_ROOT", err
	}
	home, _ := os.UserHomeDir()
	if saved, err := loadSaved(); err == nil && saved != "" {
		if info, statErr := os.Stat(saved); statErr == nil && info.IsDir() {
			return saved, SavePath(home), nil
		}
		return "", SavePath(home), fmt.Errorf("saved root %s no longer exists; run `blogctl root init <dir>` again", saved)
	}
	wd, _ := os.Getwd()
	return "", SavePath(home), fmt.Errorf("no saved root (run `blogctl root init <dir>`); current directory %s is not inside a blog repository", wd)
}

func loadSaved() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(SavePath(home))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func SavePath(home string) string {
	return filepath.Join(home, ".blogctl", "root")
}

func abs(p string) (string, error) {
	absRoot, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("resolve root %q: %w", p, err)
	}
	return absRoot, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
