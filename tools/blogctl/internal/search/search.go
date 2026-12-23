package search

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	SourcePage   = "page"
	SourceReport = "report"
	SourceSlide  = "slide"
	SourceDraft  = "draft"
)

// Scopes is the ordered default set searched when no --in filter is given.
var Scopes = []string{SourcePage, SourceReport, SourceSlide, SourceDraft}

type Result struct {
	Slug       string   `json:"slug"`
	Title      string   `json:"title"`
	Tags       []string `json:"tags"`
	Categories []string `json:"categories"`
	Summary    string   `json:"summary"`
	Source     string   `json:"source"`
	Path       string   `json:"path"`
	bodyLower  string
}

type Query struct {
	Keyword  string
	Tag      string
	Category string
	// Scopes restricts the content types searched; nil or empty means all.
	Scopes []string
}

var (
	fmBlockRe    = regexp.MustCompile(`(?s)^---\r?\n(.*?)\r?\n---\r?\n?`)
	orgKeywordRe = regexp.MustCompile(`(?m)^#\+([A-Z0-9_]+):\s*(.*)$`)
	orgTitleRe   = regexp.MustCompile(`(?m)^#\+TITLE:\s*(.*)$`)
	inlineListRe = regexp.MustCompile(`^\[(.*)\]$`)
	htmlTitleRe  = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	htmlTagStrip = regexp.MustCompile(`(?s)<[^>]+>`)
	whitespaceRe = regexp.MustCompile(`\s+`)
)

func ParseScopes(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		for _, name := range strings.Split(part, ",") {
			name = strings.ToLower(strings.TrimSpace(name))
			if name == "" {
				continue
			}
			valid := false
			for _, s := range Scopes {
				if s == name {
					valid = true
					break
				}
			}
			if !valid {
				return nil, fmt.Errorf("unknown scope %q (valid: %s)", name, strings.Join(Scopes, ", "))
			}
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	return out, nil
}

func Scan(repoRoot string) ([]Result, error) {
	info, err := os.Stat(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("stat repo root %s: %w", repoRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("repo root %s is not a directory", repoRoot)
	}

	var results []Result
	sources := []struct {
		dir    string
		source string
		exts   map[string]bool
	}{
		{dir: filepath.Join(repoRoot, "src", "pages"), source: SourcePage, exts: map[string]bool{".md": true, ".html": true}},
		{dir: filepath.Join(repoRoot, "src", "reports"), source: SourceReport, exts: map[string]bool{".md": true, ".html": true}},
		{dir: filepath.Join(repoRoot, "src", "slides"), source: SourceSlide, exts: map[string]bool{".md": true, ".html": true}},
		{dir: filepath.Join(repoRoot, "drafts"), source: SourceDraft, exts: map[string]bool{".md": true, ".org": true}},
	}

	for _, src := range sources {
		if _, err := os.Stat(src.dir); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("stat %s: %w", src.dir, err)
		}
		err := filepath.WalkDir(src.dir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if !src.exts[ext] {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read %s: %w", path, err)
			}
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				return err
			}
			results = append(results, parseEntry(string(data), filepath.ToSlash(rel), src.source, ext))
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Source != results[j].Source {
			return results[i].Source < results[j].Source
		}
		return results[i].Path < results[j].Path
	})
	return results, nil
}

func Search(repoRoot string, q Query) ([]Result, error) {
	items, err := Scan(repoRoot)
	if err != nil {
		return nil, err
	}
	return Filter(items, q), nil
}

func Filter(items []Result, q Query) []Result {
	kw := strings.ToLower(strings.TrimSpace(q.Keyword))
	tag := strings.ToLower(strings.TrimSpace(q.Tag))
	cat := strings.ToLower(strings.Trim(strings.TrimSpace(q.Category), "/"))
	if strings.HasPrefix(cat, "categories/") {
		cat = strings.TrimPrefix(cat, "categories/")
	}
	scopes := map[string]bool{}
	for _, s := range q.Scopes {
		scopes[strings.ToLower(strings.TrimSpace(s))] = true
	}

	out := make([]Result, 0)
	for _, item := range items {
		if len(scopes) > 0 && !scopes[item.Source] {
			continue
		}
		if tag != "" && !hasExactFold(item.Tags, tag) {
			continue
		}
		if cat != "" && !matchesCategory(item.Categories, cat) {
			continue
		}
		if kw != "" && !matchesKeyword(item, kw) {
			continue
		}
		out = append(out, item)
	}
	return out
}

func parseEntry(content, relPath, source, ext string) Result {
	if ext == ".org" {
		return parseOrgEntry(content, relPath, source)
	}
	slug := strings.TrimSuffix(filepath.Base(relPath), ext)
	if ext == ".html" {
		title := slug
		if m := htmlTitleRe.FindStringSubmatch(content); m != nil {
			title = strings.TrimSpace(whitespaceRe.ReplaceAllString(m[1], " "))
		}
		plain := strings.TrimSpace(whitespaceRe.ReplaceAllString(htmlTagStrip.ReplaceAllString(content, " "), " "))
		return Result{
			Slug:       slug,
			Title:      title,
			Tags:       []string{},
			Categories: []string{},
			Summary:    truncate(plain, 160),
			Source:     source,
			Path:       relPath,
			bodyLower:  strings.ToLower(plain),
		}
	}

	fm, body := parseYAMLFrontmatter(content)
	if s := firstValue(fm, "slug"); s != "" {
		slug = s
	}
	title := firstValue(fm, "title")
	if title == "" {
		title = slug
	}
	tags := parseListValues(fm["tags"])
	cats := extractCategories(fm)
	summary := firstValue(fm, "description")
	if summary == "" {
		summary = firstValue(fm, "summary")
	}
	if summary == "" {
		summary = firstSnippet(body)
	}
	return Result{
		Slug:       slug,
		Title:      title,
		Tags:       tags,
		Categories: cats,
		Summary:    summary,
		Source:     source,
		Path:       relPath,
		bodyLower:  strings.ToLower(body),
	}
}

func parseOrgEntry(content, relPath, source string) Result {
	slug := strings.TrimSuffix(filepath.Base(relPath), ".org")
	title := slug
	if m := orgTitleRe.FindStringSubmatch(content); m != nil {
		if t := strings.TrimSpace(m[1]); t != "" {
			title = t
		}
	}
	var tags []string
	for _, m := range orgKeywordRe.FindAllStringSubmatch(content, -1) {
		switch strings.ToUpper(m[1]) {
		case "SLUG":
			if s := strings.TrimSpace(m[2]); s != "" {
				slug = s
			}
		case "TAGS":
			tags = parseListValues(splitInlineList(m[2]))
		}
	}
	body := orgKeywordRe.ReplaceAllString(content, "")
	if idx := strings.Index(body, "\n* "); idx >= 0 {
		body = body[idx:]
	}
	return Result{
		Slug:       slug,
		Title:      title,
		Tags:       tags,
		Categories: []string{},
		Summary:    firstSnippet(body),
		Source:     source,
		Path:       relPath,
		bodyLower:  strings.ToLower(body),
	}
}

func splitInlineList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if m := inlineListRe.FindStringSubmatch(raw); m != nil {
		raw = m[1]
	}
	return strings.Split(raw, ",")
}

func parseYAMLFrontmatter(content string) (map[string][]string, string) {
	m := fmBlockRe.FindStringSubmatchIndex(content)
	if m == nil {
		return map[string][]string{}, content
	}
	block := content[m[2]:m[3]]
	body := content[m[1]:]

	fields := make(map[string][]string)
	var currentKey string
	for _, rawLine := range strings.Split(block, "\n") {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "- ") && currentKey != "" && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			val := cleanScalar(strings.TrimPrefix(trimmed, "- "))
			if val != "" {
				fields[currentKey] = append(fields[currentKey], val)
			}
			continue
		}
		idx := strings.IndexByte(line, ':')
		if idx <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])
		currentKey = key
		if val == "" {
			continue
		}
		if listMatch := inlineListRe.FindStringSubmatch(val); listMatch != nil {
			for _, part := range strings.Split(listMatch[1], ",") {
				cleaned := cleanScalar(part)
				if cleaned != "" {
					fields[key] = append(fields[key], cleaned)
				}
			}
			continue
		}
		fields[key] = append(fields[key], cleanScalar(val))
	}
	return fields, body
}

func extractCategories(fm map[string][]string) []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(s string) {
		s = strings.Trim(strings.TrimSpace(s), "/")
		if s == "" {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	for _, v := range fm["categories"] {
		add(v)
	}
	for _, v := range fm["category"] {
		add(v)
	}
	for _, a := range fm["aliases"] {
		if strings.HasPrefix(a, "categories/") {
			path := strings.TrimPrefix(a, "categories/")
			for _, seg := range strings.Split(path, "/") {
				add(seg)
			}
		}
	}
	if out == nil {
		return []string{}
	}
	return out
}

func parseListValues(vals []string) []string {
	if len(vals) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func firstValue(fm map[string][]string, key string) string {
	vals := fm[key]
	if len(vals) == 0 {
		return ""
	}
	return vals[0]
}

func cleanScalar(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, " #"); idx >= 0 {
		s = strings.TrimSpace(s[:idx])
	}
	return strings.Trim(s, `"'`)
}

func firstSnippet(body string) string {
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		return truncate(trimmed, 160)
	}
	return ""
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "..."
}

func hasExactFold(items []string, needleLower string) bool {
	for _, item := range items {
		if strings.ToLower(item) == needleLower {
			return true
		}
	}
	return false
}

func matchesCategory(cats []string, catLower string) bool {
	joined := strings.ToLower(strings.Join(cats, "/"))
	if strings.Contains(joined, catLower) {
		return true
	}
	for _, c := range cats {
		if strings.ToLower(c) == catLower {
			return true
		}
	}
	return false
}

func matchesKeyword(item Result, kwLower string) bool {
	if strings.Contains(strings.ToLower(item.Title), kwLower) ||
		strings.Contains(strings.ToLower(item.Slug), kwLower) ||
		strings.Contains(strings.ToLower(item.Summary), kwLower) ||
		strings.Contains(item.bodyLower, kwLower) {
		return true
	}
	for _, t := range item.Tags {
		if strings.Contains(strings.ToLower(t), kwLower) {
			return true
		}
	}
	for _, c := range item.Categories {
		if strings.Contains(strings.ToLower(c), kwLower) {
			return true
		}
	}
	return false
}
