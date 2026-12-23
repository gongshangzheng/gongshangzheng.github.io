package localroot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveFlagOverridesAll(t *testing.T) {
	dir := t.TempDir()
	root, err := Resolve(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(root) {
		t.Fatalf("expected absolute root, got %s", root)
	}
}

func TestResolveSavedRoot(t *testing.T) {
	t.Setenv("BLOGCTL_ROOT", "")
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(repo); err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	root, err := Resolve("")
	if err != nil {
		t.Fatal(err)
	}
	if root != repo {
		t.Fatalf("got %s, want %s", root, repo)
	}

	source, from, err := Show("")
	if err != nil {
		t.Fatal(err)
	}
	if source != repo || from != SavePath(home) {
		t.Fatalf("show: root=%s source=%q from=%s", source, from, SavePath(home))
	}
}

func TestResolveStaleSavedRootFallsBackToWalk(t *testing.T) {
	t.Setenv("BLOGCTL_ROOT", "")
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(repo); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(repo); err != nil {
		t.Fatal(err)
	}

	nested := filepath.Join(t.TempDir(), "sub")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(nested), "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(nested)
	root, err := Resolve("")
	if err != nil {
		t.Fatal(err)
	}
	if root != filepath.Dir(nested) {
		t.Fatalf("got %s, want %s", root, filepath.Dir(nested))
	}
}

func TestResolveWalksUp(t *testing.T) {
	t.Setenv("BLOGCTL_ROOT", "")
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)

	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(repo, "src", "pages")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(nested)
	root, err := Resolve("")
	if err != nil {
		t.Fatal(err)
	}
	if root != repo {
		t.Fatalf("got %s, want %s", root, repo)
	}
}

func TestResolveNoRootFailsExplicitly(t *testing.T) {
	t.Setenv("BLOGCTL_ROOT", "")
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	t.Chdir(t.TempDir())
	_, err := Resolve("")
	if err == nil || !strings.Contains(err.Error(), "blogctl root init") {
		t.Fatalf("unexpected error: %v", err)
	}
}
