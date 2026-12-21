package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildCacheRoundTrip(t *testing.T) {
	root := t.TempDir()
	cachePath := filepath.Join(root, ".cache", "build-cache.json")
	pagePath := filepath.Join(root, "src", "pages", "hello.html")

	c := Open(cachePath, root)
	if err := c.SetPage(pagePath, map[string]string{"hash": "abc"}); err != nil {
		t.Fatalf("SetPage: %v", err)
	}
	if err := c.SetGlobal("fp", "xyz"); err != nil {
		t.Fatalf("SetGlobal: %v", err)
	}
	if err := c.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	reloaded := Open(cachePath, root)
	var page map[string]string
	ok, err := reloaded.GetPage(pagePath, &page)
	if err != nil || !ok || page["hash"] != "abc" {
		t.Fatalf("GetPage failed: ok=%v err=%v page=%v", ok, err, page)
	}
	var fp string
	ok, err = reloaded.GetGlobal("fp", &fp)
	if err != nil || !ok || fp != "xyz" {
		t.Fatalf("GetGlobal failed: ok=%v err=%v fp=%q", ok, err, fp)
	}
	reloaded.DeletePage(pagePath)
	if _, ok := reloaded.GetPageRaw(pagePath); ok {
		t.Fatal("expected deleted page to be absent")
	}
}

func TestGlobalsFingerprintChangesOnRegistryEdit(t *testing.T) {
	root := t.TempDir()
	tplDir := filepath.Join(root, "src", "templates")
	dataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tplDir, "page.html"), []byte("<html></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}

	fp1 := BuildGlobalsFingerprint(root, tplDir)
	if fp1.TaxonomyRegistryHash != "" {
		t.Fatalf("expected empty hash for missing registry, got %q", fp1.TaxonomyRegistryHash)
	}

	if err := os.WriteFile(filepath.Join(dataDir, "taxonomy-slugs.json"), []byte(`{"version":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	fp2 := BuildGlobalsFingerprint(root, tplDir)
	if fp2.TaxonomyRegistryHash == "" {
		t.Fatal("expected non-empty hash after writing taxonomy-slugs.json")
	}
	if fp1.Combined == fp2.Combined {
		t.Fatal("expected combined fingerprint to change")
	}
}
