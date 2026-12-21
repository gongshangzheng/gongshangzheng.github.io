package syntax

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

var (
	directiveAttrRe     = regexp.MustCompile(`([\w-]+)\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
	directivePosArgRe   = regexp.MustCompile(`^\s*(?:"([^"]+)"|'([^']+)'|([^\s=>]+))`)
	mermaidDirectiveRe  = regexp.MustCompile(`(?s)\{\{<\s*mermaid\s*>\}\}(.*?)\{\{<\s*/mermaid\s*>\}\}`)
	plotPairedRe        = regexp.MustCompile(`(?s)\{\{<\s*plot\s*([^>]*?)>\}\}(.*?)\{\{<\s*/plot\s*>\}\}`)
	plotSelfClosingRe   = regexp.MustCompile(`\{\{<\s*plot\s*([^>]*?)>\}\}`)
	docDirectiveRe      = regexp.MustCompile(`\{\{<\s*doc\s*([^>]*?)>\}\}`)
	embedDirectiveRe    = regexp.MustCompile(`\{\{<\s*embed\s*([^>]*?)>\}\}`)
	listDirectiveRe     = regexp.MustCompile(`\{\{<\s*list\s*([^>]*?)>\}\}`)
	graphDirectiveRe    = regexp.MustCompile(`\{\{<\s*graph\s*([^>]*?)>\}\}`)
	mediaPrefixRe       = regexp.MustCompile(`(?i)^(?:https?:)?//`)
	localMediaPrefixRe  = regexp.MustCompile(`^(?:\.{0,2}/)?media/`)
	leadingMediaStripRe = regexp.MustCompile(`^(?:\.{0,2}/)+`)
	pageRangeRe         = regexp.MustCompile(`^(\d+)\s*-\s*(\d+)$`)
	digitsOnlyRe        = regexp.MustCompile(`^\d+$`)
)

func ParseDirectiveAttrs(raw string) map[string]string {
	out := make(map[string]string)
	for _, m := range directiveAttrRe.FindAllStringSubmatch(raw, -1) {
		val := m[2]
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		out[m[1]] = val
	}
	return out
}

func firstPositionalArg(raw string) string {
	m := directivePosArgRe.FindStringSubmatch(raw)
	if m == nil {
		return ""
	}
	for i := 1; i <= 3; i++ {
		if m[i] != "" {
			return m[i]
		}
	}
	return ""
}

func MediaURL(src string) string {
	s := strings.TrimSpace(src)
	if mediaPrefixRe.MatchString(s) {
		return s
	}
	if localMediaPrefixRe.MatchString(s) {
		return leadingMediaStripRe.ReplaceAllString(s, "")
	}
	if strings.HasPrefix(s, "/") || strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../") {
		return s
	}
	return "media/" + s
}

func dedent(code string) string {
	trimmed := strings.TrimPrefix(code, "\n")
	trimmed = strings.TrimSuffix(trimmed, "\n")
	lines := strings.Split(trimmed, "\n")
	minIndent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}
	if minIndent <= 0 {
		return trimmed
	}
	for i, line := range lines {
		if len(line) >= minIndent {
			lines[i] = line[minIndent:]
		} else {
			lines[i] = strings.TrimLeft(line, " \t")
		}
	}
	return strings.Join(lines, "\n")
}

func stableID(prefix, input string) string {
	sum := sha1.Sum([]byte(input))
	return prefix + "-" + hex.EncodeToString(sum[:])[:10]
}

func parsePageList(spec string) []int {
	var pages []int
	for _, part := range strings.Split(spec, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if m := pageRangeRe.FindStringSubmatch(p); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			step := 1
			if a > b {
				step = -1
			}
			for x := a; ; x += step {
				pages = append(pages, x)
				if x == b {
					break
				}
			}
		} else if digitsOnlyRe.MatchString(p) {
			n, _ := strconv.Atoi(p)
			pages = append(pages, n)
		}
	}
	return pages
}

func renderPlotDirective(attrsStr, body, rawMatch string) string {
	attrs := ParseDirectiveAttrs(attrsStr)
	engine := strings.ToLower(strings.TrimSpace(attrs["engine"]))
	if engine == "" {
		engine = "jsxgraph"
	}
	title := attrs["title"]
	trimmedBody := strings.TrimSpace(body)

	if engine == "functionplot" {
		if title == "" {
			title = "函数图像"
		}
		height := 360
		if h, err := strconv.Atoi(attrs["height"]); err == nil && h > 0 {
			height = h
		}
		id := attrs["id"]
		if id == "" {
			id = stableID("functionplot", rawMatch)
		}
		cfg := map[string]any{
			"title":  title,
			"height": height,
		}
		if trimmedBody != "" {
			var parsed any
			if err := json.Unmarshal([]byte(trimmedBody), &parsed); err == nil {
				if m, ok := parsed.(map[string]any); ok {
					for k, v := range m {
						cfg[k] = v
					}
					cfg["title"] = title
					cfg["height"] = height
				} else {
					cfg["data"] = parsed
				}
			} else {
				cfg["data"] = []map[string]any{{"fn": trimmedBody}}
			}
		} else if fn := attrs["fn"]; fn != "" {
			cfg["data"] = []map[string]any{{"fn": fn}}
		}
		cfgJSON, _ := json.Marshal(cfg)
		return fmt.Sprintf(
			"<figure class=\"functionplot-card math-plot\" data-functionplot data-functionplot-config='%s'>\n  <div class=\"math-plot-head\"><strong>%s</strong><span>function-plot</span></div>\n  <div id=\"%s\" class=\"functionplot-target\" style=\"min-height:%dpx\"></div>\n  <figcaption>%s</figcaption>\n</figure>",
			html.EscapeString(string(cfgJSON)),
			html.EscapeString(title),
			html.EscapeString(id),
			height,
			html.EscapeString(title),
		)
	}

	if title == "" {
		title = "交互式数学演示"
	}
	height := 420
	if h, err := strconv.Atoi(attrs["height"]); err == nil && h > 0 {
		height = h
	}
	id := attrs["id"]
	if id == "" {
		id = stableID("jsxgraph", rawMatch)
	}
	cfg := map[string]any{
		"id":     id,
		"title":  title,
		"height": height,
		"code":   trimmedBody,
	}
	cfgJSON, _ := json.Marshal(cfg)
	return fmt.Sprintf(
		"<figure class=\"jsxgraph-card math-plot\" data-jsxgraph data-jsxgraph-config='%s'>\n  <div class=\"math-plot-head\"><strong>%s</strong><span>JSXGraph</span></div>\n  <div id=\"%s\" class=\"jxgbox jsxgraph-target\" style=\"height:%dpx\"></div>\n  <figcaption>%s</figcaption>\n</figure>",
		html.EscapeString(string(cfgJSON)),
		html.EscapeString(title),
		html.EscapeString(id),
		height,
		html.EscapeString(title),
	)
}

func renderDocCard(src, page, title, docType string) string {
	u := MediaURL(src)
	if title == "" {
		title = src
	}
	if docType == "" {
		lower := strings.ToLower(src)
		if strings.HasSuffix(lower, ".ppt") || strings.HasSuffix(lower, ".pptx") {
			docType = "PPT"
		} else {
			docType = "PDF"
		}
	} else {
		docType = strings.ToUpper(docType)
	}
	pageLabel := ""
	if page != "" {
		if docType == "PPT" {
			pageLabel = "slide " + page
		} else {
			pageLabel = "p." + page
		}
	}
	href := u
	if docType == "PDF" && page != "" {
		href = u + "#page=" + page
	}
	pageSpan := ""
	sourcePage := ""
	if pageLabel != "" {
		pageSpan = `<span class="doc-ref-page">` + html.EscapeString(pageLabel) + `</span>`
		sourcePage = " · " + html.EscapeString(pageLabel)
	}
	return fmt.Sprintf(
		`<div class="doc-ref docref"><div class="doc-ref-head"><span class="doc-ref-type">%s</span><strong>%s</strong>%s</div><p class="doc-ref-source">%s%s</p><p class="caption"><a href="%s" target="_blank" rel="noopener">打开原文</a></p></div>`,
		html.EscapeString(docType),
		html.EscapeString(title),
		pageSpan,
		html.EscapeString(src),
		sourcePage,
		html.EscapeString(href),
	)
}

func renderDocEmbed(src, page, title string) string {
	u := MediaURL(src)
	if page == "" {
		page = "1"
	}
	if title == "" {
		title = fmt.Sprintf("%s p.%s", src, page)
	}
	pageURL := u + "#page=" + page
	return fmt.Sprintf(
		`<figure class="doc-page doc-page-iframe"><div class="doc-page-head"><span>PDF</span><strong>%s</strong><em>p.%s</em></div><iframe src="%s" loading="lazy" width="100%%" height="620" frameborder="0"></iframe><figcaption><a href="%s" target="_blank" rel="noopener">打开 PDF 第 %s 页</a></figcaption></figure>`,
		html.EscapeString(title),
		html.EscapeString(page),
		html.EscapeString(pageURL),
		html.EscapeString(pageURL),
		html.EscapeString(page),
	)
}

func renderDocCanvas(src string, pages []int, title string) string {
	u := MediaURL(src)
	if len(pages) == 0 {
		pages = []int{1}
	}
	if title == "" {
		title = src
	}
	if len(pages) == 1 {
		p := strconv.Itoa(pages[0])
		return fmt.Sprintf(
			`<figure class="doc-page doc-page-canvas" data-docpage-pdf="%s" data-docpage-page="%s"><div class="doc-page-head"><span>PDF</span><strong>%s</strong><em>p.%s</em></div><div class="doc-page-stage"><canvas aria-label="%s"></canvas><div class="doc-page-loading">正在渲染 PDF 第 %s 页…</div></div><figcaption>%s（PDF 第 %s 页） · <a href="%s#page=%s" target="_blank" rel="noopener">打开原文</a></figcaption></figure>`,
			html.EscapeString(u),
			p,
			html.EscapeString(title),
			p,
			html.EscapeString(title),
			p,
			html.EscapeString(title),
			p,
			html.EscapeString(u),
			p,
		)
	}
	pagesRange := fmt.Sprintf("p.%d–%d", pages[0], pages[len(pages)-1])
	var stages strings.Builder
	for _, page := range pages {
		p := strconv.Itoa(page)
		stageTitle := fmt.Sprintf("%s · p.%s", title, p)
		fmt.Fprintf(&stages, `<div class="doc-page-stage" data-docpage-pdf="%s" data-docpage-page="%s"><canvas aria-label="%s"></canvas><div class="doc-page-loading">正在渲染 PDF 第 %s 页…</div></div>`,
			html.EscapeString(u), p, html.EscapeString(stageTitle), p)
	}
	return fmt.Sprintf(
		`<figure class="doc-page doc-page-canvas doc-pages"><div class="doc-page-head"><span>PDF</span><strong>%s · %s</strong><em>%s</em></div>%s<figcaption>%s（PDF %s） · <a href="%s#page=%d" target="_blank" rel="noopener">打开原文</a></figcaption></figure>`,
		html.EscapeString(title),
		pagesRange,
		pagesRange,
		stages.String(),
		html.EscapeString(title),
		pagesRange,
		html.EscapeString(u),
		pages[0],
	)
}

func renderDocDirective(attrsStr string) string {
	attrs := ParseDirectiveAttrs(attrsStr)
	src := attrs["src"]
	if src == "" {
		src = firstPositionalArg(attrsStr)
	}
	title := attrs["title"]
	mode := strings.ToLower(strings.TrimSpace(attrs["mode"]))
	if mode == "" {
		mode = "canvas"
	}
	cleanSrc := strings.ToLower(strings.Split(strings.Split(src, "?")[0], "#")[0])
	if strings.HasSuffix(cleanSrc, ".ppt") || strings.HasSuffix(cleanSrc, ".pptx") {
		return renderDocCard(src, attrs["page"], title, "PPT")
	}
	switch mode {
	case "card":
		return renderDocCard(src, attrs["page"], title, "PDF")
	case "embed":
		return renderDocEmbed(src, attrs["page"], title)
	default:
		spec := attrs["pages"]
		if spec == "" {
			spec = attrs["page"]
		}
		if spec == "" {
			spec = "1"
		}
		return renderDocCanvas(src, parsePageList(spec), title)
	}
}

func renderEmbedDirective(attrsStr string) string {
	attrs := ParseDirectiveAttrs(attrsStr)
	provider := strings.ToLower(strings.TrimSpace(attrs["provider"]))
	switch provider {
	case "bilibili":
		bvid := attrs["id"]
		if bvid == "" {
			bvid = attrs["src"]
		}
		page := attrs["page"]
		if page == "" {
			page = attrs["p"]
		}
		if page == "" {
			page = "1"
		}
		titleAttr := ""
		if t := attrs["title"]; t != "" {
			titleAttr = ` title="` + html.EscapeString(t) + `"`
		}
		return fmt.Sprintf(
			`<div class="bilibili-embed"><iframe src="https://player.bilibili.com/player.html?bvid=%s&amp;page=%s&amp;high_quality=1&amp;danmaku=0"%s scrolling="no" frameborder="0" allowfullscreen="true"></iframe></div>`,
			html.EscapeString(bvid),
			html.EscapeString(page),
			titleAttr,
		)
	case "pdf":
		src := attrs["src"]
		if src == "" {
			src = attrs["id"]
		}
		return renderDocEmbed(src, attrs["page"], attrs["title"])
	default:
		return fmt.Sprintf(`<div class="embed-placeholder" data-embed-provider="%s"></div>`, html.EscapeString(provider))
	}
}

func renderListDirective(attrsStr string) string {
	attrs := ParseDirectiveAttrs(attrsStr)
	query := attrs["query"]
	if query == "" {
		query = attrs["path"]
	}
	if query == "" {
		query = firstPositionalArg(attrsStr)
	}
	var attrBuf strings.Builder
	attrBuf.WriteString(` class="sortable-list" data-sortable-list`)
	if query != "" {
		fmt.Fprintf(&attrBuf, ` data-query="%s"`, html.EscapeString(query))
	}
	if sortBy := attrs["sort"]; sortBy != "" {
		fmt.Fprintf(&attrBuf, ` data-sort="%s"`, html.EscapeString(sortBy))
	}
	return `<div` + attrBuf.String() + `></div>`
}

func renderGraphDirective(attrsStr string) string {
	attrs := ParseDirectiveAttrs(attrsStr)
	query := attrs["query"]
	if query == "" {
		query = attrs["path"]
	}
	if query == "" {
		query = firstPositionalArg(attrsStr)
	}
	var attrBuf strings.Builder
	attrBuf.WriteString(` class="post-graph" data-post-graph`)
	if query != "" {
		fmt.Fprintf(&attrBuf, ` data-query="%s"`, html.EscapeString(query))
	}
	if h := attrs["height"]; h != "" {
		fmt.Fprintf(&attrBuf, ` data-height="%s"`, html.EscapeString(h))
	}
	if d := attrs["depth"]; d != "" {
		fmt.Fprintf(&attrBuf, ` data-depth="%s"`, html.EscapeString(d))
	}
	if t := attrs["title"]; t != "" {
		fmt.Fprintf(&attrBuf, ` data-title="%s"`, html.EscapeString(t))
	}
	if l := attrs["labels"]; l != "" {
		fmt.Fprintf(&attrBuf, ` data-labels="%s"`, html.EscapeString(l))
	}
	if hi := attrs["hide_isolated"]; hi != "" {
		fmt.Fprintf(&attrBuf, ` data-hide-isolated="%s"`, html.EscapeString(hi))
	}
	return `<div` + attrBuf.String() + `></div>`
}

func ProcessDirectives(bodyHTML string) string {
	return ProtectHTMLBlocks(bodyHTML, func(s string) string {
		s = mermaidDirectiveRe.ReplaceAllStringFunc(s, func(match string) string {
			m := mermaidDirectiveRe.FindStringSubmatch(match)
			return `<div class="mermaid">` + dedent(m[1]) + `</div>`
		})
		s = plotPairedRe.ReplaceAllStringFunc(s, func(match string) string {
			m := plotPairedRe.FindStringSubmatch(match)
			return renderPlotDirective(m[1], m[2], match)
		})
		s = plotSelfClosingRe.ReplaceAllStringFunc(s, func(match string) string {
			m := plotSelfClosingRe.FindStringSubmatch(match)
			return renderPlotDirective(m[1], "", match)
		})
		s = docDirectiveRe.ReplaceAllStringFunc(s, func(match string) string {
			m := docDirectiveRe.FindStringSubmatch(match)
			return renderDocDirective(m[1])
		})
		s = embedDirectiveRe.ReplaceAllStringFunc(s, func(match string) string {
			m := embedDirectiveRe.FindStringSubmatch(match)
			return renderEmbedDirective(m[1])
		})
		s = listDirectiveRe.ReplaceAllStringFunc(s, func(match string) string {
			m := listDirectiveRe.FindStringSubmatch(match)
			return renderListDirective(m[1])
		})
		s = graphDirectiveRe.ReplaceAllStringFunc(s, func(match string) string {
			m := graphDirectiveRe.FindStringSubmatch(match)
			return renderGraphDirective(m[1])
		})
		return s
	})
}
