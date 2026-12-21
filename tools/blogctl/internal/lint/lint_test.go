package lint

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestFrontmatterAndSubIDChecks(t *testing.T) {
	dir := t.TempDir()
	pages := filepath.Join(dir, "src", "pages")

	writeTestFile(t, filepath.Join(pages, "a.html"), `---
title: "Alpha"
sub_id: 10
aliases: [categories/AI/Topic]
---
<p>ok</p>
`)
	writeTestFile(t, filepath.Join(pages, "b.html"), `---
title: 'Beta'
sub_id: 10
aliases:
  - categories/AI/Topic
  - other/alias
---
<p>dup</p>
`)
	writeTestFile(t, filepath.Join(pages, "c.html"), `---
title: Gamma
sub_id: 25
aliases:
  - "categories/AI/Topic"
---
<p>step</p>
`)
	writeTestFile(t, filepath.Join(pages, "d.html"), `---
title: Delta
aliases: [categories/AI/Topic]
---
<p>missing</p>
`)
	writeTestFile(t, filepath.Join(pages, "hub.html"), `---
title: Hub
sub_id: 0
aliases: [categories/AI/Topic/index]
---
<p>index</p>
`)
	writeTestFile(t, filepath.Join(pages, "no-cat.html"), `---
title: NoCategory
sub_id: 10
---
<p>ignored</p>
`)

	findings, err := CheckFrontmatter(pages, DefaultSubIDStep)
	if err != nil {
		t.Fatalf("CheckFrontmatter: %v", err)
	}

	var rules []string
	for _, f := range findings {
		rules = append(rules, string(f.Severity)+":"+f.Rule)
	}
	sort.Strings(rules)
	want := []string{
		"error:sub-id-conflict",
		"warning:sub-id-missing",
		"warning:sub-id-step",
	}
	if strings.Join(rules, ",") != strings.Join(want, ",") {
		t.Fatalf("findings rules = %v, want %v (all=%+v)", rules, want, findings)
	}

	suggestions, err := SuggestSubIDs(pages, "Topic", DefaultSubIDStep)
	if err != nil {
		t.Fatalf("SuggestSubIDs: %v", err)
	}
	if len(suggestions) != 1 || suggestions[0].CategoryPath != "categories/AI/Topic" || suggestions[0].NextSubID != 30 {
		t.Fatalf("suggestions = %+v, want [{categories/AI/Topic 30}]", suggestions)
	}
}

func TestSkillPathsAndMirrors(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()

	// Valid repo skill & global skill.
	if err := os.MkdirAll(filepath.Join(root, ".agents", "skills", "blog-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".agents", "skills", "other-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".agents", "skills", "global-skill"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Doc referencing valid paths, placeholder, and dead paths.
	writeTestFile(t, filepath.Join(root, "docs", "note.md"), strings.Join([]string{
		"ok repo: ~/gongshangzheng.github.io/.agents/skills/blog-skill",
		"ok global: ~/.agents/skills/global-skill",
		"placeholder: ~/.agents/skills/<name>",
		"dead repo: ~/gongshangzheng.github.io/.agents/skills/missing-repo",
		"dead tree: ~/.hanako/skills/html-blog",
	}, "\n"))

	// Excluded dir must be ignored.
	writeTestFile(t, filepath.Join(root, "openspec", "ignored.md"), "~/.agents/skills/nope\n")

	// Whole-tree alias (.claude -> .agents) must be skipped.
	if err := os.Symlink(filepath.Join(root, ".agents"), filepath.Join(root, ".claude")); err != nil {
		t.Fatal(err)
	}

	// Mirror tree with one valid symlink, one entity dir, and one wrong symlink.
	piSkills := filepath.Join(root, ".pi", "skills")
	if err := os.MkdirAll(filepath.Join(piSkills, "blog-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, ".agents", "skills", "blog-skill"), filepath.Join(piSkills, "other-skill")); err != nil {
		t.Fatal(err)
	}

	findings, report, err := CheckSkillPaths(root, home)
	if err != nil {
		t.Fatalf("CheckSkillPaths: %v", err)
	}

	if len(report.Hits) != 4 {
		t.Fatalf("hits = %d, want 4 (%+v)", len(report.Hits), report.Hits)
	}
	if len(report.Dead) != 2 {
		t.Fatalf("dead = %d, want 2 (%+v)", len(report.Dead), report.Dead)
	}
	if len(report.MirrorTrees) != 1 || report.MirrorTrees[0] != ".pi/skills" {
		t.Fatalf("mirror trees = %v, want [.pi/skills]", report.MirrorTrees)
	}
	if report.MirrorOverlap != 2 {
		t.Fatalf("mirror overlap = %d, want 2", report.MirrorOverlap)
	}
	if len(report.Violations) != 2 {
		t.Fatalf("violations = %d, want 2 (%+v)", len(report.Violations), report.Violations)
	}
	if len(findings) != 4 {
		t.Fatalf("findings = %d, want 4 (%+v)", len(findings), findings)
	}
}

func TestInternalLinks(t *testing.T) {
	dir := t.TempDir()
	pages := filepath.Join(dir, "src", "pages")
	assets := filepath.Join(dir, "assets")

	writeTestFile(t, filepath.Join(assets, "app.css"), "body{}")
	writeTestFile(t, filepath.Join(pages, "target.html"), "<p>ok</p>")
	writeTestFile(t, filepath.Join(pages, "index.html"), strings.Join([]string{
		`<link rel="stylesheet" href="/app.css?v=1">`,
		`<a href="target.html#top">ok</a>`,
		`<a href="https://example.com/out">ext</a>`,
		`<a href="#anchor">hash</a>`,
		`<a href="missing.html">bad</a>`,
		`<img src="/images/none.png">`,
	}, "\n"))

	findings, err := CheckInternalLinks(pages, []string{assets})
	if err != nil {
		t.Fatalf("CheckInternalLinks: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings = %d, want 2 (%+v)", len(findings), findings)
	}
	if findings[0].Line != 5 || findings[1].Line != 6 {
		t.Fatalf("unexpected lines: %+v", findings)
	}
}

func TestRepoParityWithPythonScripts(t *testing.T) {
	repoRoot := filepath.Clean(filepath.Join("..", "..", "..", ".."))
	if _, err := os.Stat(filepath.Join(repoRoot, "scripts", "check-sub-id.py")); err != nil {
		t.Skipf("repo root %s not available: %v", repoRoot, err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir: %v", err)
	}

	// Parity with scripts/check-sub-id.py --suggest
	cmd := exec.Command("python3", filepath.Join(repoRoot, "scripts", "check-sub-id.py"), "--suggest")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("python check-sub-id.py --suggest: %v", err)
	}
	pySuggest := make(map[string]int)
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			t.Fatalf("unexpected suggest line: %q", line)
		}
		n, err := strconv.Atoi(parts[0])
		if err != nil {
			t.Fatalf("parse sub_id %q: %v", parts[0], err)
		}
		pySuggest[parts[1]] = n
	}

	goSuggestions, err := SuggestSubIDs(filepath.Join(repoRoot, "src", "pages"), "", DefaultSubIDStep)
	if err != nil {
		t.Fatalf("SuggestSubIDs: %v", err)
	}
	if len(goSuggestions) != len(pySuggest) {
		t.Fatalf("suggest count mismatch: go=%d python=%d", len(goSuggestions), len(pySuggest))
	}
	for _, s := range goSuggestions {
		want, ok := pySuggest[s.CategoryPath]
		if !ok {
			t.Fatalf("category %q missing from python suggest output", s.CategoryPath)
		}
		if s.NextSubID != want {
			t.Fatalf("category %q next_sub_id: go=%d python=%d", s.CategoryPath, s.NextSubID, want)
		}
	}

	// Parity with scripts/check-skill-paths.py --quiet
	skillCmd := exec.Command("python3", filepath.Join(repoRoot, "scripts", "check-skill-paths.py"), "--quiet")
	skillOut, _ := skillCmd.CombinedOutput()
	var pyDead, pyViol int
	for _, line := range strings.Split(string(skillOut), "\n") {
		if strings.HasPrefix(line, "死路径：") {
			val := strings.TrimSuffix(strings.TrimPrefix(line, "死路径："), " 处")
			n, err := strconv.Atoi(strings.TrimSpace(val))
			if err != nil {
				t.Fatalf("parse dead count from %q: %v", line, err)
			}
			pyDead = n
		}
		if strings.HasPrefix(line, "镜像违规：") {
			val := strings.TrimSuffix(strings.TrimPrefix(line, "镜像违规："), " 处")
			n, err := strconv.Atoi(strings.TrimSpace(val))
			if err != nil {
				t.Fatalf("parse mirror violation count from %q: %v", line, err)
			}
			pyViol = n
		}
	}

	_, report, err := CheckSkillPaths(repoRoot, home)
	if err != nil {
		t.Fatalf("CheckSkillPaths: %v", err)
	}
	if len(report.Dead) != pyDead {
		t.Fatalf("dead skill path count mismatch: go=%d python=%d", len(report.Dead), pyDead)
	}
	if len(report.Violations) != pyViol {
		t.Fatalf("mirror violation count mismatch: go=%d python=%d", len(report.Violations), pyViol)
	}
}
