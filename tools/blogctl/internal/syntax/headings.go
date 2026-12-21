package syntax

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

type Heading struct {
	Level     int
	Text      string
	ID        string
	Collapsed bool
}

type TOCNode struct {
	Heading
	Children []TOCNode
}

var (
	htmlAttrRe       = regexp.MustCompile(`\s+([^\s=]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?`)
	stripTagRe       = regexp.MustCompile(`<[^>]*>`)
	nativeHeadingRe  = regexp.MustCompile(`(?is)<(h[2-4])(\s[^>]*)?>(.*?)</h[2-4]\s*>`)
	excludedClassRe  = regexp.MustCompile(`(?:^|\s)(?:info-box|def-box|theorem-box|example-box|review-box|callout|admonition|table-wrap|photo|quote|sources|chapter-nav)(?:\s|$)`)
	divClassDoubleRe = regexp.MustCompile(`^<div\b[^>]*\bclass="([^"]*)"`)
	existingIDRe     = regexp.MustCompile(`(?i)\s*\bid\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	tocExcludeTokRe  = regexp.MustCompile(`<!--TOC_EXCLUDE_(\d+)-->`)
)

func parseCollapseAttrs(attrs string) (clean string, collapsible bool, collapsed bool) {
	collapsible = true
	collapsed = false
	clean = htmlAttrRe.ReplaceAllStringFunc(attrs, func(attr string) string {
		m := htmlAttrRe.FindStringSubmatch(attr)
		name := strings.ToLower(m[1])
		val := m[2]
		if val == "" {
			val = m[3]
		}
		if val == "" {
			val = m[4]
		}
		val = strings.ToLower(strings.TrimSpace(val))
		switch name {
		case "data-collapsible":
			collapsible = val != "false"
			return ""
		case "data-collapsed":
			collapsed = val == "true"
			return ""
		default:
			return attr
		}
	})
	return clean, collapsible, collapsible && collapsed
}

func extractExistingID(attrs string) string {
	for _, m := range htmlAttrRe.FindAllStringSubmatch(attrs, -1) {
		if strings.ToLower(m[1]) == "id" {
			if m[2] != "" {
				return m[2]
			}
			if m[3] != "" {
				return m[3]
			}
			return m[4]
		}
	}
	return ""
}

func maskExcludedDivs(input string) (string, []string) {
	var saved []string
	var buf strings.Builder
	pos := 0
	for pos < len(input) {
		idx := strings.Index(input[pos:], `<div `)
		if idx < 0 {
			buf.WriteString(input[pos:])
			break
		}
		start := pos + idx
		gt := strings.IndexByte(input[start:], '>')
		if gt < 0 {
			buf.WriteString(input[pos:])
			break
		}
		openTag := input[start : start+gt+1]
		cm := divClassDoubleRe.FindStringSubmatch(openTag)
		if cm == nil || !excludedClassRe.MatchString(cm[1]) {
			buf.WriteString(input[pos : start+gt+1])
			pos = start + gt + 1
			continue
		}
		depth := 1
		i := start + gt + 1
		for i < len(input) && depth > 0 {
			if strings.HasPrefix(input[i:], "<div ") {
				nextGt := strings.IndexByte(input[i:], '>')
				if nextGt < 0 {
					i = len(input)
					break
				}
				depth++
				i += nextGt + 1
			} else if strings.HasPrefix(input[i:], "<div>") {
				depth++
				i += 5
			} else if strings.HasPrefix(input[i:], "</div>") {
				depth--
				i += 6
			} else {
				i++
			}
		}
		buf.WriteString(input[pos:start])
		tok := fmt.Sprintf("<!--TOC_EXCLUDE_%d-->", len(saved))
		saved = append(saved, input[start:i])
		buf.WriteString(tok)
		pos = i
	}
	return buf.String(), saved
}

// ProcessHeadings extracts native h2-h4 headings, assigns stable unique ids, and attaches collapse attributes.
func ProcessHeadings(bodyHTML string) (string, []Heading) {
	var headings []Heading
	counter := make(map[string]int)

	processed := ProtectHTMLBlocks(bodyHTML, func(unblocked string) string {
		masked, excluded := maskExcludedDivs(unblocked)
		out := nativeHeadingRe.ReplaceAllStringFunc(masked, func(match string) string {
			m := nativeHeadingRe.FindStringSubmatch(match)
			tag := strings.ToLower(m[1])
			level := int(tag[1] - '0')
			attrs := m[2]
			content := m[3]

			plain := strings.TrimSpace(html.UnescapeString(stripTagRe.ReplaceAllString(content, "")))
			baseID := extractExistingID(attrs)
			if baseID == "" {
				baseID = Slugify(plain)
			}
			counter[baseID]++
			id := baseID
			if counter[baseID] > 1 {
				id = fmt.Sprintf("%s-%d", baseID, counter[baseID])
			}

			cleanAttrs, collapsible, collapsed := parseCollapseAttrs(attrs)
			cleanAttrs = existingIDRe.ReplaceAllString(cleanAttrs, "")
			headings = append(headings, Heading{
				Level:     level,
				Text:      plain,
				ID:        id,
				Collapsed: collapsed,
			})
			return fmt.Sprintf(`<%s%s id="%s" data-collapsible="%t" data-collapsed="%t">%s</%s>`,
				tag, cleanAttrs, html.EscapeString(id), collapsible, collapsed, content, tag)
		})

		return tocExcludeTokRe.ReplaceAllStringFunc(out, func(tok string) string {
			m := tocExcludeTokRe.FindStringSubmatch(tok)
			if idx, err := strconv.Atoi(m[1]); err == nil && idx < len(excluded) {
				return excluded[idx]
			}
			return tok
		})
	})

	return processed, headings
}

func BuildTOCTree(headings []Heading) []TOCNode {
	var roots []TOCNode
	type stackItem struct {
		node  *TOCNode
		level int
	}
	var stack []stackItem

	for _, h := range headings {
		node := TOCNode{Heading: h}
		for len(stack) > 0 && stack[len(stack)-1].level >= h.Level {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			roots = append(roots, node)
			stack = append(stack, stackItem{node: &roots[len(roots)-1], level: h.Level})
		} else {
			parent := stack[len(stack)-1].node
			parent.Children = append(parent.Children, node)
			stack = append(stack, stackItem{node: &parent.Children[len(parent.Children)-1], level: h.Level})
		}
	}
	return roots
}

func renderTOCNode(node TOCNode, buf *strings.Builder) {
	hasChildren := len(node.Children) > 0
	buf.WriteString("<li")
	if hasChildren {
		buf.WriteString(` class="toc-parent`)
		if node.Collapsed {
			buf.WriteString(" toc-collapsed")
		}
		buf.WriteByte('"')
	}
	buf.WriteByte('>')
	if hasChildren {
		buf.WriteString(`<button class="toc-toggle" aria-label="展开/折叠"><svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9"/></svg></button>`)
	} else {
		buf.WriteString(`<span class="toc-dot"></span>`)
	}
	fmt.Fprintf(buf, `<a href="#%s" data-level="%d">%s</a>`,
		html.EscapeString(node.ID), node.Level, html.EscapeString(node.Text))
	if hasChildren {
		buf.WriteString(`<ul class="toc-children">`)
		for _, child := range node.Children {
			renderTOCNode(child, buf)
		}
		buf.WriteString("</ul>")
	}
	buf.WriteString("</li>")
}

func RenderTOCHTML(headings []Heading) string {
	if len(headings) == 0 {
		return ""
	}
	tree := BuildTOCTree(headings)
	var buf strings.Builder
	buf.WriteString(`<nav id="toc-nav" class="toc-tree"><ul>`)
	for _, node := range tree {
		renderTOCNode(node, &buf)
	}
	buf.WriteString("</ul></nav>")
	return buf.String()
}
