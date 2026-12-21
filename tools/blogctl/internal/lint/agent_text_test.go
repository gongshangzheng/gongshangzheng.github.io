package lint

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckAgentTextInvariants(t *testing.T) {
	root := t.TempDir()
	skillDir := filepath.Join(root, ".agents", "skills", "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "src", "pages"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "data", "media-dims.json"), []byte(`{"media/ok.webp":{"w":10,"h":10}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("See scripts/missing.py\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: wrong-name\ndescription: demo\n---\n# Demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "pages", "a.html"), []byte(`<img src="media/ok.webp"><img src="media/missing.webp">`), 0o644); err != nil {
		t.Fatal(err)
	}

	findings := CheckAgentText(root)
	rules := map[string]int{}
	for _, f := range findings {
		rules[f.Rule]++
	}
	if rules["agent-text-stale-path"] != 1 {
		t.Fatalf("expected 1 stale path finding, got %+v", findings)
	}
	if rules["skill-name-mismatch"] != 1 {
		t.Fatalf("expected 1 skill name mismatch finding, got %+v", findings)
	}
	if rules["media-dims-missing"] != 1 {
		t.Fatalf("expected 1 media-dims-missing finding, got %+v", findings)
	}
}
