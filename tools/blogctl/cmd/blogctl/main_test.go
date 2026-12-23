package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gongshangzheng.github.io/tools/blogctl/internal/disclosure"
	"gongshangzheng.github.io/tools/blogctl/internal/lint"
	"gongshangzheng.github.io/tools/blogctl/internal/render"
	"gongshangzheng.github.io/tools/blogctl/internal/search"
)

func buildTestBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "blogctl")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Env = append(cmd.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build blogctl: %v\n%s", err, out)
	}
	return bin
}

func TestCLIEndToEndDisclosureAndDecision(t *testing.T) {
	bin := buildTestBinary(t)
	storePath := filepath.Join(t.TempDir(), "state.json")

	out, err := exec.Command(bin, "--skill").Output()
	if err != nil || !strings.Contains(string(out), "blogctl inspect") {
		t.Fatalf("--skill failed: err=%v out=%s", err, out)
	}

	out, err = exec.Command(bin, "create", "--kind", "report", "--title", "Stage C", "--store", storePath, "--json").Output()
	if err != nil {
		t.Fatalf("create failed: %v %s", err, out)
	}
	var created disclosure.InspectView
	if err := json.Unmarshal(out, &created); err != nil {
		t.Fatalf("unmarshal create: %v", err)
	}
	if created.State != "R_Editing" || created.PendingActor != "agent" || created.GuidePath == "" {
		t.Fatalf("unexpected initial view: %+v", created)
	}

	out, err = exec.Command(bin, "inspect", created.UUID, "--store", storePath).Output()
	if err != nil {
		t.Fatalf("inspect failed: %v %s", err, out)
	}
	inspectText := string(out)
	if !strings.Contains(inspectText, "allowed_events:") || !strings.Contains(inspectText, "guide: .agents/skills/site-report/references/writing.md") {
		t.Fatalf("unexpected inspect output:\n%s", inspectText)
	}
	if strings.Contains(inspectText, "perf-budget") || strings.Contains(inspectText, "publishing.md") {
		t.Fatalf("inspect must not leak unrelated guides:\n%s", inspectText)
	}

	if out, err := exec.Command(bin, "transition", created.UUID, "submit_report", "--actor", "agent", "--fact", "file_exists=true", "--store", storePath).CombinedOutput(); err != nil {
		t.Fatalf("submit_report failed: %v\n%s", err, out)
	}
	out, err = exec.Command(bin, "transition", created.UUID, "auto_failed", "--actor", "machine", "--fact", "zero_errors_and_http_200=false", "--store", storePath).CombinedOutput()
	if err != nil {
		t.Fatalf("auto_failed failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "decision pending: report/auto-repair | target="+created.UUID+" | actor=agent | options:") {
		t.Fatalf("missing decision pending line:\n%s", out)
	}

	if _, err := exec.Command(bin, "answer", created.UUID, "auto-fix-dims", "--actor", "human", "--store", storePath).CombinedOutput(); err == nil {
		t.Fatal("human must be rejected for agent-owned decision")
	}

	out, err = exec.Command(bin, "answer", created.UUID, "auto-fix-dims", "--actor", "agent", "--store", storePath, "--json").CombinedOutput()
	if err != nil {
		t.Fatalf("answer failed: %v\n%s", err, out)
	}
	var answered disclosure.InspectView
	if err := json.Unmarshal(out, &answered); err != nil {
		t.Fatalf("unmarshal answer: %v", err)
	}
	if answered.State != "R_Auto" || answered.PendingActor != "machine" {
		t.Fatalf("unexpected answered view: %+v", answered)
	}
}

func TestCLISubcommandsLintSearchDraftRender(t *testing.T) {
	bin := buildTestBinary(t)
	tmp := t.TempDir()

	// draft create --json
	storePath := filepath.Join(tmp, "state.json")
	out, err := exec.Command(bin, "draft", "create", "--title", "CLI Draft", "--store", storePath, "--json").CombinedOutput()
	if err != nil {
		t.Fatalf("draft create failed: %v\n%s", err, out)
	}
	var draft disclosure.InspectView
	if err := json.Unmarshal(out, &draft); err != nil {
		t.Fatalf("unmarshal draft: %v", err)
	}
	if draft.Kind != "draft" || draft.State != "D_Idea" || draft.Title != "CLI Draft" {
		t.Fatalf("unexpected draft view: %+v", draft)
	}

	// lint --json
	pagesDir := filepath.Join(tmp, "src", "pages")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		t.Fatalf("mkdir pages: %v", err)
	}
	pageContent := "---\ntitle: Hello Go\nslug: hello-go\ntags: [go, cli]\ncategories: [engineering]\nsub_id: 100\n---\nBody text.\n"
	if err := os.WriteFile(filepath.Join(pagesDir, "hello-go.md"), []byte(pageContent), 0o644); err != nil {
		t.Fatalf("write page: %v", err)
	}
	out, err = exec.Command(bin, "lint", "--root", tmp, "--json").CombinedOutput()
	if err != nil {
		t.Fatalf("lint failed: %v\n%s", err, out)
	}
	var findings []lint.Finding
	if err := json.Unmarshal(out, &findings); err != nil {
		t.Fatalf("unmarshal lint findings: %v\n%s", err, out)
	}
	if len(findings) != 0 {
		t.Fatalf("expected 0 lint findings, got: %+v", findings)
	}

	// search --json
	out, err = exec.Command(bin, "search", "--root", tmp, "--query", "hello", "--tag", "go", "--json").CombinedOutput()
	if err != nil {
		t.Fatalf("search failed: %v\n%s", err, out)
	}
	var results []search.Result
	if err := json.Unmarshal(out, &results); err != nil {
		t.Fatalf("unmarshal search results: %v\n%s", err, out)
	}
	if len(results) != 1 || results[0].Slug != "hello-go" {
		t.Fatalf("unexpected search results: %+v", results)
	}

	// render mermaid using pre-seeded cache
	diagramSrc := "graph LR\n  A --> B"
	cacheDir := filepath.Join(tmp, "mermaid-cache")
	cache := render.NewCache(cacheDir)
	if err := cache.Put(render.HashSource(diagramSrc), render.DualSVG{
		Light: `<svg data-theme="light"></svg>`,
		Dark:  `<svg data-theme="dark"></svg>`,
	}); err != nil {
		t.Fatalf("seed cache: %v", err)
	}
	inHTML := filepath.Join(tmp, "in.html")
	outHTML := filepath.Join(tmp, "out.html")
	htmlDoc := `<div class="mermaid-wrap"><pre class="mermaid">graph LR
  A --&gt; B</pre></div><script src="../assets/js/mermaid.min.js"></script>`
	if err := os.WriteFile(inHTML, []byte(htmlDoc), 0o644); err != nil {
		t.Fatalf("write in.html: %v", err)
	}
	out, err = exec.Command(bin, "render", "mermaid", inHTML, "--cache-dir", cacheDir, "--out", outHTML, "--json").CombinedOutput()
	if err != nil {
		t.Fatalf("render mermaid failed: %v\n%s", err, out)
	}
	var renderSummary struct {
		Total          int `json:"total"`
		CacheHits      int `json:"cache_hits"`
		Rendered       int `json:"rendered"`
		ScriptsRemoved int `json:"scripts_removed"`
	}
	if err := json.Unmarshal(out, &renderSummary); err != nil {
		t.Fatalf("unmarshal render summary: %v\n%s", err, out)
	}
	if renderSummary.Total != 1 || renderSummary.CacheHits != 1 || renderSummary.Rendered != 0 || renderSummary.ScriptsRemoved != 1 {
		t.Fatalf("unexpected render summary: %+v", renderSummary)
	}
	renderedBytes, err := os.ReadFile(outHTML)
	if err != nil {
		t.Fatalf("read out.html: %v", err)
	}
	rendered := string(renderedBytes)
	if strings.Contains(rendered, "mermaid.min.js") || !strings.Contains(rendered, `class="mermaid-dual"`) {
		t.Fatalf("unexpected rendered HTML:\n%s", rendered)
	}
}

func TestCLIBuildSubcommand(t *testing.T) {
	bin := buildTestBinary(t)
	tmp := t.TempDir()

	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(tmp, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}

	write("config.json", `{"site":{"title":"T","description":"D","author":"A","url":"https://example.com","base_url":"/"},"recent_posts":5,"nav":[],"shortcode_deps":[]}`)
	write("src/templates/_base.html", `<!DOCTYPE html><html><head><title>{{title}}</title></head><body><!-- INJECT header --><!-- INJECT toc_sidebar --><!-- INJECT toc_toggle --><!-- INJECT content --><!-- INCLUDE footer --><!-- INJECT audio --></body></html>`)
	write("src/templates/_header.html", `<nav></nav>`)
	write("src/templates/_footer.html", `<footer></footer>`)
	write("src/pages/index.md", "---\ntitle: Home\n---\n{{RECENT_POSTS}}")
	write("src/pages/hello.md", "---\ntitle: Hello\ntags: [go]\naliases: [\"categories/AI\"]\ncreated_at: 2026-01-01\n---\nBody.")

	out, err := exec.Command(bin, "build", "--root", tmp, "--json").CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	var summary struct {
		Posts int `json:"posts"`
	}
	if err := json.Unmarshal(out, &summary); err != nil {
		t.Fatalf("unmarshal build summary: %v\n%s", err, out)
	}
	if summary.Posts != 1 {
		t.Fatalf("expected 1 post, got %d", summary.Posts)
	}
	if _, err := os.Stat(filepath.Join(tmp, "public", "hello.html")); err != nil {
		t.Fatalf("expected public/hello.html: %v", err)
	}
}
