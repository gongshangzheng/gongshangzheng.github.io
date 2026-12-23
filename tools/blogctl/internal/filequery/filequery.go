package filequery

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gongshangzheng.github.io/tools/blogctl/internal/search"
)

type Entry struct {
	Source   string `json:"source"`
	Title    string `json:"title"`
	Slug     string `json:"slug"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
}

type Heading struct {
	Number string `json:"number,omitempty"`
	Level  int    `json:"level"`
	Text   string `json:"text"`
	Anchor string `json:"anchor,omitempty"`
}

type headingSpan struct {
	Heading
	start int
}

func List(root string, scopes []string) ([]Entry, error) {
	items, err := search.Scan(root)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	for _, s := range scopes {
		allowed[s] = true
	}
	out := make([]Entry, 0)
	for _, item := range items {
		if len(allowed) > 0 && !allowed[item.Source] {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(item.Path))
		info, err := os.Stat(full)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", full, err)
		}
		out = append(out, Entry{
			Source:   item.Source,
			Title:    item.Title,
			Slug:     item.Slug,
			Path:     item.Path,
			Size:     info.Size(),
			Modified: info.ModTime().Format("2006-01-02 15:04"),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Source != out[j].Source {
			return out[i].Source < out[j].Source
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

func Tree(root string, scopes []string, depth int) (string, error) {
	entries, err := List(root, scopes)
	if err != nil {
		return "", err
	}
	type line struct {
		path    string
		display string
	}
	lines := make([]line, len(entries))
	for i, e := range entries {
		lines[i] = line{path: e.Path, display: fmt.Sprintf("%s  [%s]", e.Title, e.Source)}
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].path < lines[j].path })

	var b strings.Builder
	var lastSegs []string
	for _, l := range lines {
		segs := strings.Split(l.path, "/")
		dirDepth := len(segs) - 1
		if depth > 0 && dirDepth > depth {
			dirDepth = depth
		}
		common := 0
		for common < len(lastSegs) && common < dirDepth && lastSegs[common] == segs[common] {
			common++
		}
		for i := common; i < dirDepth; i++ {
			fmt.Fprintf(&b, "%s%s/\n", strings.Repeat("  ", i), segs[i])
		}
		fmt.Fprintf(&b, "%s%s\n", strings.Repeat("  ", dirDepth), l.display)
		lastSegs = segs[:dirDepth]
	}
	return b.String(), nil
}

func Find(root string, scopesSpec []string, ref string) (*Entry, error) {
	list, err := List(root, nil)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	for _, s := range scopesSpec {
		allowed[s] = true
	}
	var matches []*Entry
	for i := range list {
		e := &list[i]
		if len(allowed) > 0 && !allowed[e.Source] {
			continue
		}
		slug := strings.TrimSuffix(filepath.Base(e.Path), filepath.Ext(e.Path))
		if slug == ref || e.Slug == ref || e.Title == ref || e.Path == ref || e.Path == ref+".md" || e.Path == ref+".org" || e.Path == ref+".html" {
			matches = append(matches, e)
		}
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no file matches %q (matched against slug, title and path%s)", ref, scopeHint(scopesSpec))
	}
	if len(matches) > 1 {
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, m.Path)
		}
		return nil, fmt.Errorf("ambiguous reference %q, matches:\n  %s\nnarrow it with --in <scope> or use the path", ref, strings.Join(names, "\n  "))
	}
	return matches[0], nil
}

func Sections(root, ref string, scopesSpec []string) ([]Heading, *Entry, error) {
	e, err := Find(root, scopesSpec, ref)
	if err != nil {
		return nil, nil, err
	}
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(e.Path)))
	if err != nil {
		return nil, nil, err
	}
	spans := headingSpans(string(content), filepath.Ext(e.Path))
	headings := make([]Heading, len(spans))
	for i, sp := range spans {
		headings[i] = sp.Heading
	}
	return headings, e, nil
}

func ShowSection(root, ref, chapter string, scopesSpec []string) (string, *Entry, error) {
	e, err := Find(root, scopesSpec, ref)
	if err != nil {
		return "", nil, err
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(e.Path)))
	if err != nil {
		return "", nil, err
	}
	content := string(raw)
	spans := headingSpans(content, filepath.Ext(e.Path))
	idx := -1
	for i, sp := range spans {
		if matchChapter(sp.Heading, chapter) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return "", e, fmt.Errorf("section %q not found in %s; run `blogctl file show %s` to list sections", chapter, e.Path, ref)
	}
	end := len(content)
	for j := idx + 1; j < len(spans); j++ {
		if spans[j].Level <= spans[idx].Level {
			end = spans[j].start
			break
		}
	}
	section := content[spans[idx].start:end]
	if strings.EqualFold(filepath.Ext(e.Path), ".org") {
		section = orgDrawerRe.ReplaceAllString(section, "")
	}
	return strings.TrimRight(section, "\n \t") + "\n", e, nil
}

var (
	mdHeadingRe    = regexp.MustCompile(`(?m)^(#{1,6})\s+(.+?)\s*$`)
	orgHeadingRe   = regexp.MustCompile(`(?m)^(\*{1,6})\s+(.+?)(?:\s+:[\w@%+#:-]+:)?\s*$`)
	htmlHeadingRe  = regexp.MustCompile(`(?is)<(h[2-4])\b([^>]*)>(.*?)</h[2-4]\s*>`)
	htmlTagStripRe = regexp.MustCompile(`(?s)<[^>]+>`)
	htmlIDRe       = regexp.MustCompile(`(?i)\bid\s*=\s*["']?([^"'\s>]+)`)
	orgDrawerRe    = regexp.MustCompile(`(?s)[ \t]*:PROPERTIES:.*?:END:\s*`)
	orgTitleRe     = regexp.MustCompile(`(?m)^#\+TITLE:\s*(.*)$`)
	literalNumRe     = regexp.MustCompile(`^\d+(?:\.\d+)*\.?\s+`)
)

func headingSpans(content, ext string) []headingSpan {
	switch strings.ToLower(ext) {
	case ".org":
		return orgSpans(content)
	case ".html":
		return htmlSpans(content)
	default:
		return mdSpans(content)
	}
}

// number matches the published pipeline (syntax/numbering.go): literal
// heading numbers are stripped and chapter numbers are recomputed positionally.
func number(state *[7]int, level, top int, text string) (string, string) {
	state[level]++
	for l := level + 1; l <= 6; l++ {
		state[l] = 0
	}
	var parts []string
	for l := top; l <= level; l++ {
		parts = append(parts, strconv.Itoa(state[l]))
	}
	joined := strings.Join(parts, ".")
	if len(parts) == 1 {
		joined += "."
	}
	return joined + " ", literalNumRe.ReplaceAllString(text, "")
}

func mdSpans(content string) []headingSpan {
	var spans []headingSpan
	var state [7]int
	for _, loc := range mdHeadingRe.FindAllStringSubmatchIndex(content, -1) {
		level := len(content[loc[2]:loc[3]])
		text := strings.TrimSpace(content[loc[4]:loc[5]])
		num, text := number(&state, level, 2, text)
		spans = append(spans, headingSpan{
			Heading: Heading{Number: num, Level: level, Text: text},
			start:   loc[0],
		})
	}
	return spans
}

func orgSpans(content string) []headingSpan {
	title := ""
	if m := orgTitleRe.FindStringSubmatch(content); m != nil {
		title = strings.TrimSpace(m[1])
	}
	var spans []headingSpan
	var state [7]int
	for _, loc := range orgHeadingRe.FindAllStringSubmatchIndex(content, -1) {
		level := len(content[loc[2]:loc[3]])
		text := strings.TrimSpace(content[loc[4]:loc[5]])
		if level == 1 && title != "" && text == title {
			continue
		}
		num, text := number(&state, level, 1, text)
		spans = append(spans, headingSpan{
			Heading: Heading{Number: num, Level: level, Text: text},
			start:   loc[0],
		})
	}
	return spans
}

func htmlSpans(content string) []headingSpan {
	var spans []headingSpan
	var state [7]int
	for _, loc := range htmlHeadingRe.FindAllStringSubmatchIndex(content, -1) {
		level := int(content[loc[2]+1] - '0')
		attrs := content[loc[4]:loc[5]]
		inner := content[loc[6]:loc[7]]
		anchor := ""
		if m := htmlIDRe.FindStringSubmatch(attrs); m != nil {
			anchor = m[1]
		} else if m := htmlIDRe.FindStringSubmatch(inner); m != nil {
			anchor = m[1]
		}
		text := strings.Join(strings.Fields(htmlTagStripRe.ReplaceAllString(inner, " ")), " ")
		if text == "" {
			continue
		}
		num, text := number(&state, level, 2, text)
		spans = append(spans, headingSpan{
			Heading: Heading{Number: num, Level: level, Text: text, Anchor: anchor},
			start:   loc[0],
		})
	}
	return spans
}

func matchChapter(h Heading, chapter string) bool {
	chapter = strings.TrimSpace(chapter)
	if chapter == "" {
		return false
	}
	label := strings.TrimSpace(h.Number + h.Text)
	fields := strings.Fields(label)
	if len(fields) > 0 {
		numToken := strings.TrimSuffix(fields[0], ".")
		chapToken := strings.TrimSuffix(strings.Fields(chapter)[0], ".")
		if numToken == chapToken && chapToken != "" {
			return true
		}
	}
	normalize := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	return normalize(label) == normalize(chapter)
}

func scopeHint(scopes []string) string {
	if len(scopes) == 0 {
		return ""
	}
	return " in scope: " + strings.Join(scopes, ",")
}
