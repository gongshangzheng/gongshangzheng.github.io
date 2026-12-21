package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigAndPaths(t *testing.T) {
	dir := t.TempDir()
	raw := `{
  "site": {
    "title": "Test Site",
    "description": "Desc",
    "author": "Tester",
    "url": "https://example.com",
    "base_url": "/"
  },
  "shortcode_deps": [
    {
      "id": "mermaid",
      "detect": ["class=\"mermaid\""],
      "css": ["css/modules/mermaid.css"],
      "js": ["js/mermaid.min.js"]
    }
  ],
  "nav": [
    {"name": "Home", "link": "./"}
  ]
}`
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(raw), 0o644); err != nil {
		t.Fatalf("write config.json: %v", err)
	}

	cfg, paths, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Site.Title != "Test Site" {
		t.Fatalf("unexpected site title: %q", cfg.Site.Title)
	}
	if cfg.RecentPosts != DefaultRecentPosts {
		t.Fatalf("expected default recent_posts %d, got %d", DefaultRecentPosts, cfg.RecentPosts)
	}
	if len(cfg.ShortcodeDeps) != 1 || cfg.ShortcodeDeps[0].ID != "mermaid" {
		t.Fatalf("unexpected shortcode_deps: %+v", cfg.ShortcodeDeps)
	}
	if len(cfg.Nav) != 1 || cfg.Nav[0].Name != "Home" || cfg.Nav[0].Link != "./" {
		t.Fatalf("unexpected nav: %+v", cfg.Nav)
	}

	if paths.Pages != filepath.Join(paths.Root, "src", "pages") {
		t.Fatalf("unexpected pages path: %q", paths.Pages)
	}
	if paths.Public != filepath.Join(paths.Root, "public") {
		t.Fatalf("unexpected public path: %q", paths.Public)
	}
}

func TestLoadMissingConfig(t *testing.T) {
	if _, _, err := Load(t.TempDir()); err == nil {
		t.Fatal("expected error for missing config.json")
	}
}
