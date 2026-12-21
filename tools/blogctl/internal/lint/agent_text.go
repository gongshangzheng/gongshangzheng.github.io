package lint

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const skillDescriptionBudget = 4000

var (
	agentSkipDirs = map[string]bool{
		"node_modules": true,
		".git":         true,
		"public":       true,
		"media":        true,
		"drafts":       true,
	}
	generatedRefs = map[string]bool{
		"data/taxonomy-slugs.json": true,
	}
	repoPathRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9._/~-])((?:\.agents/skills/[A-Za-z0-9._-]+|scripts|lib|tests|data|src|assets|docs|githooks|media)/[A-Za-z0-9._/\-]+)`)
	agentPlaceholderRe = regexp.MustCompile(`(?i)[<>{}$*]|\.\.\.|(^|/)(xxx|foo|your|example|path/to|slug|topic|file|name|module|component)(/|\.|-|_|$)|__|YYYY|\.\.$|/\.\.\.`)
	mediaRefRe    = regexp.MustCompile(`(?:src|poster)="(media/[^"?#]+)"`)
	mediaSkipExt  = regexp.MustCompile(`(?i)\.(svg|mp4|webm|mp3|wav)$`)
	docExtRe      = regexp.MustCompile(`\.(html|md|org)$`)
)

func walkByExt(dir, ext string) []string {
	var out []string
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return out
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if p != dir && strings.HasPrefix(name, ".") && name != ".agents" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != dir && agentSkipDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}
		if ext == "" || strings.HasSuffix(name, ext) {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func skillDirNames(skillsDir string) []string {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

func parseSkillFrontmatter(path string) (name, description string, ok bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", false
	}
	text := string(data)
	if !strings.HasPrefix(text, "---\n") {
		return "", "", false
	}
	end := strings.Index(text[4:], "\n---\n")
	if end < 0 {
		return "", "", false
	}
	lines := strings.Split(text[4:4+end], "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "name:") {
			name = strings.TrimSpace(strings.TrimPrefix(line, "name:"))
		}
		if strings.HasPrefix(line, "description:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "description:"))
			if val != "" && val != "|" && val != ">" {
				description = val
				continue
			}
			var buf []string
			for _, next := range lines[i+1:] {
				if strings.HasPrefix(next, " ") || next == "" {
					buf = append(buf, strings.TrimSpace(next))
				} else {
					break
				}
			}
			description = strings.TrimSpace(strings.Join(buf, "\n"))
		}
	}
	return name, description, true
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func CheckAgentText(root string) []Finding {
	var findings []Finding
	skillsDir := filepath.Join(root, ".agents", "skills")
	names := skillDirNames(skillsDir)
	nameSet := make(map[string]bool, len(names))
	for _, n := range names {
		nameSet[n] = true
	}

	var docFiles []string
	agentsMD := filepath.Join(root, "AGENTS.md")
	if pathExists(agentsMD) {
		docFiles = append(docFiles, agentsMD)
	}
	docFiles = append(docFiles, walkByExt(skillsDir, ".md")...)
	docFiles = append(docFiles, walkByExt(filepath.Join(root, "docs"), ".md")...)

	seenRef := map[string]bool{}
	for _, file := range docFiles {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		relFile, _ := filepath.Rel(root, file)
		relFile = filepath.ToSlash(relFile)
		var skillRoot string
		if strings.HasPrefix(relFile, ".agents/skills/") {
			parts := strings.Split(relFile, "/")
			if len(parts) >= 3 {
				skillRoot = filepath.Join(skillsDir, parts[2])
			}
		}
		for idx, line := range strings.Split(string(data), "\n") {
			for _, m := range repoPathRe.FindAllStringSubmatch(line, -1) {
				ref := strings.TrimRight(strings.TrimRight(m[1], ".,):;'\"`"), "/")
				if ref == "" || agentPlaceholderRe.MatchString(ref) || generatedRefs[ref] {
					continue
				}
				if strings.HasPrefix(ref, "docs/test") && strings.HasSuffix(ref, ".md") {
					continue
				}
				candidates := []string{
					filepath.Join(root, filepath.FromSlash(ref)),
					filepath.Join(filepath.Dir(file), filepath.FromSlash(ref)),
				}
				if skillRoot != "" {
					candidates = append(candidates, filepath.Join(skillRoot, filepath.FromSlash(ref)))
				}
				found := false
				for _, c := range candidates {
					if pathExists(c) {
						found = true
						break
					}
				}
				if !found {
					key := relFile + ":" + ref
					if !seenRef[key] {
						seenRef[key] = true
						findings = append(findings, Finding{
							Severity: "error",
							Rule:     "agent-text-stale-path",
							Path:     relFile,
							Line:     idx + 1,
							Message:  fmt.Sprintf("stale path reference: %s", ref),
						})
					}
				}
			}
		}
	}

	totalDesc := 0
	for _, name := range names {
		skillMD := filepath.Join(skillsDir, name, "SKILL.md")
		rel := filepath.ToSlash(filepath.Join(".agents", "skills", name, "SKILL.md"))
		if !pathExists(skillMD) {
			findings = append(findings, Finding{Severity: "error", Rule: "skill-missing-md", Path: rel, Message: "missing SKILL.md"})
			continue
		}
		fmName, desc, ok := parseSkillFrontmatter(skillMD)
		if !ok {
			findings = append(findings, Finding{Severity: "error", Rule: "skill-bad-frontmatter", Path: rel, Message: "missing YAML frontmatter"})
			continue
		}
		if fmName != name {
			findings = append(findings, Finding{Severity: "error", Rule: "skill-name-mismatch", Path: rel, Message: fmt.Sprintf("frontmatter name=%q does not match dir %q", fmName, name)})
		}
		if desc == "" {
			findings = append(findings, Finding{Severity: "error", Rule: "skill-empty-description", Path: rel, Message: "empty description"})
		}
		totalDesc += len([]rune(desc))
	}
	if totalDesc > skillDescriptionBudget {
		findings = append(findings, Finding{
			Severity: "error",
			Rule:     "skill-description-budget",
			Path:     ".agents/skills",
			Message:  fmt.Sprintf("skill descriptions total %d chars, budget %d", totalDesc, skillDescriptionBudget),
		})
	}

	agentsReal, err := filepath.EvalSymlinks(skillsDir)
	if err == nil {
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			if !e.IsDir() || e.Name() == ".agents" || e.Name() == "node_modules" || e.Name() == ".git" {
				continue
			}
			toolSkills := filepath.Join(root, e.Name(), "skills")
			info, err := os.Stat(toolSkills)
			if err != nil || !info.IsDir() {
				continue
			}
			if realTool, err := filepath.EvalSymlinks(toolSkills); err == nil && realTool == agentsReal {
				continue
			}
			items, _ := os.ReadDir(toolSkills)
			for _, item := range items {
				if !nameSet[item.Name()] {
					continue
				}
				full := filepath.Join(toolSkills, item.Name())
				rel, _ := filepath.Rel(root, full)
				linfo, err := os.Lstat(full)
				if err != nil || linfo.Mode()&os.ModeSymlink == 0 {
					findings = append(findings, Finding{Severity: "error", Rule: "skill-duplicate-dir", Path: filepath.ToSlash(rel), Message: "real directory, must be symlink"})
					continue
				}
				if resolved, err := filepath.EvalSymlinks(full); err != nil || resolved != filepath.Join(agentsReal, item.Name()) {
					findings = append(findings, Finding{Severity: "error", Rule: "skill-bad-symlink", Path: filepath.ToSlash(rel), Message: "symlink does not resolve to .agents/skills/" + item.Name()})
				}
			}
		}
	}

	dimsPath := filepath.Join(root, "data", "media-dims.json")
	dimsData, err := os.ReadFile(dimsPath)
	if err == nil {
		dims := map[string]any{}
		if json.Unmarshal(dimsData, &dims) == nil {
			var contentFiles []string
			contentFiles = append(contentFiles, walkByExt(filepath.Join(root, "src", "pages"), "")...)
			contentFiles = append(contentFiles, walkByExt(filepath.Join(root, "src", "reports"), ".html")...)
			for _, file := range contentFiles {
				if !docExtRe.MatchString(file) || strings.Contains(file, string(filepath.Separator)+"_template"+string(filepath.Separator)) {
					continue
				}
				data, err := os.ReadFile(file)
				if err != nil {
					continue
				}
				rel, _ := filepath.Rel(root, file)
				for _, m := range mediaRefRe.FindAllStringSubmatch(string(data), -1) {
					ref := m[1]
					if mediaSkipExt.MatchString(ref) {
						continue
					}
					if _, ok := dims[ref]; !ok {
						findings = append(findings, Finding{
							Severity: "error",
							Rule:     "media-dims-missing",
							Path:     filepath.ToSlash(rel),
							Message:  fmt.Sprintf("missing data/media-dims.json entry: %s", ref),
						})
					}
				}
			}
		}
	}

	return findings
}
