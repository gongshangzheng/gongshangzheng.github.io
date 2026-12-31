package build

import (
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gongshangzheng.github.io/tools/blogctl/internal/frontmatter"
)

var htmlTitleTagRe = regexp.MustCompile(`(?i)<title[^>]*>([^<]*)</title>`)

func isHiddenRelative(rel string) bool {
	for _, part := range strings.Split(rel, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

func encodePathSegments(rel string) string {
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

func (b *builder) buildSlides() (int, error) {
	if _, err := os.Stat(b.paths.Slides); err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}

	files := walkDirSorted(b.paths.Slides)
	expected := make(map[string]bool)
	var decks []string

	for _, file := range files {
		rel := relSlash(b.paths.Slides, file)
		if isHiddenRelative(rel) || rel == "README.md" {
			continue
		}
		outRel := "slides/_source/" + rel
		expected[outRel] = true
		lower := strings.ToLower(file)
		if strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".htm") {
			decks = append(decks, file)
			raw, err := os.ReadFile(file)
			if err != nil {
				return 0, err
			}
			body := frontmatter.Parse(string(raw)).Content
			if err := b.writePublic(outRel, []byte(body)); err != nil {
				return 0, err
			}
		} else {
			target := filepath.Join(b.paths.Public, filepath.FromSlash(outRel))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return 0, err
			}
			if err := copyFile(file, target); err != nil {
				return 0, err
			}
		}
	}

	shell := func(content, title string, presentation bool) string {
		page := b.assemblePage(content, b.baseContext(map[string]any{
			"title":       title,
			"description": title,
			"PAGE_STYLE":  "",
		}))
		cls := "slides-page"
		if presentation {
			cls += " slides-presentation"
		}
		page = strings.Replace(page, "<body>", `<body class="`+cls+`">`, 1)
		return strings.Replace(page, "</head>", `<link rel="stylesheet" href="assets/css/slides.css"></head>`, 1)
	}

	routes := make(map[string]bool)
	var links strings.Builder
	for _, file := range decks {
		rel := relSlash(b.paths.Slides, file)
		ext := filepath.Ext(rel)
		route := strings.TrimSuffix(rel, ext) + ".html"
		if route == "index.html" || strings.HasPrefix(route, "_source/") {
			return 0, fmt.Errorf("reserved slides path: %s", rel)
		}
		if routes[route] {
			return 0, fmt.Errorf("duplicate slides route: %s", route)
		}
		routes[route] = true

		raw, err := os.ReadFile(file)
		if err != nil {
			return 0, err
		}
		parsed := frontmatter.Parse(string(raw))
		title := frontmatter.StringField(parsed.Data, "title")
		if title == "" {
			if m := htmlTitleTagRe.FindStringSubmatch(parsed.Content); m != nil {
				title = strings.TrimSpace(m[1])
			}
		}
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
		}
		escTitle := html.EscapeString(title)
		source := "slides/_source/" + encodePathSegments(rel)
		content := fmt.Sprintf(`<main class="slides-stage"><h1 class="slides-title">%s</h1><button class="slides-fullscreen" type="button">全屏</button><span class="slides-error" role="status"></span><iframe class="slides-frame" title="%s" src="%s" allow="autoplay; fullscreen" allowfullscreen></iframe></main><script defer src="assets/js/slides.js"></script>`,
			escTitle, escTitle, source)
		outRel := "slides/" + route
		expected[outRel] = true
		if err := b.writePublic(outRel, []byte(shell(content, title, true))); err != nil {
			return 0, err
		}
		fmt.Fprintf(&links, `<li><a href="slides/%s">%s</a></li>`, encodePathSegments(route), escTitle)
	}

	indexContent := `<main class="wrap"><h1>Slides</h1><p>暂无幻灯片。</p></main>`
	if links.Len() > 0 {
		indexContent = `<main class="wrap"><h1>Slides</h1><ul>` + links.String() + `</ul></main>`
	}
	expected["slides/index.html"] = true
	if err := b.writePublic("slides/index.html", []byte(shell(indexContent, "Slides", false))); err != nil {
		return 0, err
	}

	slidesOut := filepath.Join(b.paths.Public, "slides")
	for _, f := range walkDirSorted(slidesOut) {
		rel := relSlash(b.paths.Public, f)
		if !expected[rel] {
			_ = os.Remove(f)
		}
	}
	return len(decks), nil
}

func (b *builder) buildPresentations() (Stats, error) {
	if _, err := os.Stat(b.paths.Presentations); err != nil {
		if os.IsNotExist(err) {
			return Stats{}, nil
		}
		return Stats{}, err
	}
	copied := 0
	for _, file := range walkDirSorted(b.paths.Presentations) {
		rel := relSlash(b.paths.Presentations, file)
		if isHiddenRelative(rel) {
			continue
		}
		outRel := "presentations/" + rel
		lower := strings.ToLower(file)
		if strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".htm") {
			data, err := os.ReadFile(file)
			if err != nil {
				return Stats{}, err
			}
			if err := b.writePublic(outRel, data); err != nil {
				return Stats{}, err
			}
		} else {
			target := filepath.Join(b.paths.Public, filepath.FromSlash(outRel))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return Stats{}, err
			}
			if err := copyFile(file, target); err != nil {
				return Stats{}, err
			}
		}
		copied++
	}
	return Stats{Copied: copied, Total: copied}, nil
}
