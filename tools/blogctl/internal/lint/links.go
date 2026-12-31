package lint

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var (
	textSuffixes = map[string]bool{
		".md": true, ".py": true, ".js": true, ".ts": true, ".sh": true,
		".json": true, ".yaml": true, ".yml": true, ".txt": true, ".html": true,
	}
	excludedDirs = map[string]bool{
		"node_modules": true, ".git": true, "raw": true, "openspec": true,
		"public": true, "media": true, "__pycache__": true,
		"artifacts": true, "missions": true,
	}
	mirrorSkippedTop = map[string]bool{
		".agents": true, "node_modules": true, ".git": true, "raw": true,
		"public": true, "media": true, "__pycache__": true,
	}

	repoSkillPattern = regexp.MustCompile(`~/gongshangzheng\.github\.io/\.agents/skills/([A-Za-z0-9._-]+)`)
	treeSkillPattern = regexp.MustCompile(`~/([A-Za-z0-9._/-]+)/skills/([A-Za-z0-9._-]+)`)
	localLinkAttrRe  = regexp.MustCompile(`(?i)\b(?:href|src)\s*=\s*["']([^"']+)["']`)
)

type SkillPathHit struct {
	Path      string `json:"path"`
	Line      int    `json:"line"`
	Matched   string `json:"matched"`
	BaseDir   string `json:"base_dir"`
	SkillName string `json:"skill_name"`
	Exists    bool   `json:"exists"`
}

type MirrorViolation struct {
	TreePath string `json:"tree_path"`
	Name     string `json:"name"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
}

type SkillPathReport struct {
	Hits          []SkillPathHit    `json:"hits"`
	Dead          []SkillPathHit    `json:"dead"`
	MirrorTrees   []string          `json:"mirror_trees"`
	MirrorOverlap int               `json:"mirror_overlap"`
	Violations    []MirrorViolation `json:"violations"`
}

func isPlaceholder(name string) bool {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			return false
		}
	}
	return true
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func resolvePath(path string) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved
	}
	abs, err := filepath.Abs(path)
	if err == nil {
		return abs
	}
	return path
}

func ScanSkillPaths(repoRoot, homeDir string) (SkillPathReport, error) {
	resolvedRoot := resolvePath(repoRoot)
	repoSkills := filepath.Join(resolvedRoot, ".agents", "skills")

	var report SkillPathReport
	err := filepath.WalkDir(resolvedRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			if path != resolvedRoot && excludedDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !textSuffixes[filepath.Ext(path)] {
			return nil
		}
		rel, err := filepath.Rel(resolvedRoot, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if hasExcludedPart(rel) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		lines := strings.Split(string(data), "\n")
		for idx, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			lineNo := idx + 1
			for _, m := range repoSkillPattern.FindAllStringSubmatch(line, -1) {
				name := m[1]
				if isPlaceholder(name) {
					continue
				}
				hit := SkillPathHit{
					Path:      rel,
					Line:      lineNo,
					Matched:   m[0],
					BaseDir:   repoSkills,
					SkillName: name,
					Exists:    isDir(filepath.Join(repoSkills, name)),
				}
				report.Hits = append(report.Hits, hit)
				if !hit.Exists {
					report.Dead = append(report.Dead, hit)
				}
			}
			// Strip repo-anchored matches first so treeSkillPattern does not double-count them.
			rest := repoSkillPattern.ReplaceAllString(line, "")
			for _, m := range treeSkillPattern.FindAllStringSubmatch(rest, -1) {
				tree, name := m[1], m[2]
				if isPlaceholder(name) {
					continue
				}
				base := filepath.Join(homeDir, filepath.FromSlash(tree), "skills")
				if !isDir(base) && !isDir(filepath.Join(homeDir, ".agents", "skills")) {
					continue
				}
				hit := SkillPathHit{
					Path:      rel,
					Line:      lineNo,
					Matched:   m[0],
					BaseDir:   base,
					SkillName: name,
					Exists:    isDir(filepath.Join(base, name)),
				}
				report.Hits = append(report.Hits, hit)
				if !hit.Exists {
					report.Dead = append(report.Dead, hit)
				}
			}
		}
		return nil
	})
	if err != nil {
		return SkillPathReport{}, fmt.Errorf("walk repo %s: %w", resolvedRoot, err)
	}

	trees, overlap, violations, err := scanMirrorTrees(resolvedRoot, repoSkills)
	if err != nil {
		return SkillPathReport{}, err
	}
	report.MirrorTrees = trees
	report.MirrorOverlap = overlap
	report.Violations = violations
	return report, nil
}

func hasExcludedPart(relSlash string) bool {
	for _, part := range strings.Split(relSlash, "/") {
		if excludedDirs[part] {
			return true
		}
	}
	return false
}

func scanMirrorTrees(repoRoot, repoSkills string) ([]string, int, []MirrorViolation, error) {
	agentsReal := resolvePath(repoSkills)
	topEntries, err := os.ReadDir(repoRoot)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("read repo root %s: %w", repoRoot, err)
	}
	sort.Slice(topEntries, func(i, j int) bool {
		return topEntries[i].Name() < topEntries[j].Name()
	})

	var trees []string
	for _, entry := range topEntries {
		name := entry.Name()
		if mirrorSkippedTop[name] {
			continue
		}
		entryPath := filepath.Join(repoRoot, name)
		if !isDir(entryPath) {
			continue
		}
		skillsDir := filepath.Join(entryPath, "skills")
		if !isDir(skillsDir) {
			continue
		}
		if resolvePath(skillsDir) == agentsReal {
			continue
		}
		relTree, err := filepath.Rel(repoRoot, skillsDir)
		if err != nil {
			relTree = skillsDir
		}
		trees = append(trees, filepath.ToSlash(relTree))
	}

	overlap := 0
	var violations []MirrorViolation
	for _, relTree := range trees {
		treeAbs := filepath.Join(repoRoot, filepath.FromSlash(relTree))
		entries, err := os.ReadDir(treeAbs)
		if err != nil {
			return nil, 0, nil, fmt.Errorf("read mirror tree %s: %w", treeAbs, err)
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Name() < entries[j].Name()
		})
		for _, entry := range entries {
			name := entry.Name()
			source := filepath.Join(repoSkills, name)
			if !isDir(source) {
				continue
			}
			overlap++
			expected := filepath.ToSlash(filepath.Join(".agents", "skills", name))
			entryPath := filepath.Join(treeAbs, name)
			info, err := os.Lstat(entryPath)
			if err != nil {
				continue
			}
			if info.Mode()&os.ModeSymlink == 0 {
				violations = append(violations, MirrorViolation{
					TreePath: relTree,
					Name:     name,
					Expected: expected,
					Actual:   "实体目录",
				})
				continue
			}
			if _, err := os.Stat(entryPath); err != nil {
				violations = append(violations, MirrorViolation{
					TreePath: relTree,
					Name:     name,
					Expected: expected,
					Actual:   "软链接目标不存在",
				})
				continue
			}
			if resolvePath(entryPath) != resolvePath(source) {
				target, readErr := os.Readlink(entryPath)
				if readErr != nil {
					target = "<unreadable>"
				}
				violations = append(violations, MirrorViolation{
					TreePath: relTree,
					Name:     name,
					Expected: expected,
					Actual:   fmt.Sprintf("软链接落点 %s", target),
				})
			}
		}
	}
	return trees, overlap, violations, nil
}

func CheckSkillPaths(repoRoot, homeDir string) ([]Finding, SkillPathReport, error) {
	report, err := ScanSkillPaths(repoRoot, homeDir)
	if err != nil {
		return nil, SkillPathReport{}, err
	}
	var findings []Finding
	for _, h := range report.Dead {
		shownBase := h.BaseDir
		if relHome, err := filepath.Rel(homeDir, h.BaseDir); err == nil && !strings.HasPrefix(relHome, "..") {
			shownBase = "~/" + filepath.ToSlash(relHome)
		}
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "skill-path-dead",
			Path:     h.Path,
			Line:     h.Line,
			Message:  fmt.Sprintf("%s -> %s has no %s", h.Matched, shownBase, h.SkillName),
		})
	}
	for _, v := range report.Violations {
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "skill-mirror-violation",
			Path:     filepath.ToSlash(filepath.Join(v.TreePath, v.Name)),
			Message:  fmt.Sprintf("%s (expected symlink -> %s)", v.Actual, v.Expected),
		})
	}
	return findings, report, nil
}

func CheckInternalLinks(pagesDir string, staticRoots []string) ([]Finding, error) {
	matches, err := filepath.Glob(filepath.Join(pagesDir, "*.html"))
	if err != nil {
		return nil, fmt.Errorf("glob pages dir %s: %w", pagesDir, err)
	}
	sort.Strings(matches)

	var findings []Finding
	for _, pagePath := range matches {
		data, err := os.ReadFile(pagePath)
		if err != nil {
			return nil, fmt.Errorf("read page %s: %w", pagePath, err)
		}
		lines := strings.Split(string(data), "\n")
		filename := filepath.Base(pagePath)
		for idx, line := range lines {
			for _, m := range localLinkAttrRe.FindAllStringSubmatch(line, -1) {
				target := strings.TrimSpace(m[1])
				if !isLocalLinkTarget(target) {
					continue
				}
				clean := stripQueryAndFragment(target)
				if clean == "" {
					continue
				}
				if localTargetExists(filepath.Dir(pagePath), staticRoots, clean) {
					continue
				}
				findings = append(findings, Finding{
					Severity: SeverityWarning,
					Rule:     "internal-link-broken",
					Path:     filename,
					Line:     idx + 1,
					Message:  fmt.Sprintf("broken local link %q", target),
				})
			}
		}
	}
	return findings, nil
}

func isLocalLinkTarget(target string) bool {
	if target == "" || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "//") {
		return false
	}
	lower := strings.ToLower(target)
	for _, prefix := range []string{"http://", "https://", "mailto:", "tel:", "data:", "javascript:", "blob:"} {
		if strings.HasPrefix(lower, prefix) {
			return false
		}
	}
	if strings.Contains(target, "{{") || strings.Contains(target, "${") {
		return false
	}
	return true
}

func stripQueryAndFragment(target string) string {
	if i := strings.IndexAny(target, "?#"); i >= 0 {
		return target[:i]
	}
	return target
}

func localTargetExists(pageDir string, staticRoots []string, cleanTarget string) bool {
	if strings.HasPrefix(cleanTarget, "/") {
		trimmed := strings.TrimPrefix(cleanTarget, "/")
		if trimmed == "" {
			return true
		}
		for _, root := range staticRoots {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(trimmed))); err == nil {
				return true
			}
		}
		return false
	}
	if _, err := os.Stat(filepath.Join(pageDir, filepath.FromSlash(cleanTarget))); err == nil {
		return true
	}
	for _, root := range staticRoots {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(cleanTarget))); err == nil {
			return true
		}
	}
	return false
}
