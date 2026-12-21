package lint

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	pairedShortcodes = map[string]bool{
		"mermaid": true, "plot": true,
	}
	selfClosingShortcodes = map[string]bool{
		"doc": true, "embed": true, "list": true, "graph": true,
	}
	blockTags = map[string]bool{
		"div": true, "p": true, "ul": true, "ol": true,
		"figure": true, "figcaption": true, "blockquote": true,
		"section": true, "article": true, "header": true, "footer": true,
		"nav": true, "aside": true, "main": true,
		"details": true, "summary": true,
		"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	}
	voidOrSvgTags = map[string]bool{
		"img": true, "br": true, "hr": true, "input": true, "meta": true,
		"link": true, "source": true, "track": true, "area": true, "base": true,
		"col": true, "embed": true, "param": true, "wbr": true,
		"path": true, "circle": true, "rect": true, "line": true,
		"polyline": true, "polygon": true, "use": true, "g": true,
		"defs": true, "stop": true, "text": true, "tspan": true,
	}
	deprecatedFMFields = []string{"categories", "subcategory", "subsubcategory", "hub"}

	displayMathRe     = regexp.MustCompile(`\$\$[^$]*\$\$`)
	inlineMathRe      = regexp.MustCompile(`\$[^$]*\$`)
	bracketMathRe     = regexp.MustCompile(`\\\[.*?\\\]`)
	parenMathRe       = regexp.MustCompile(`\\\(.*?\\\)`)
	htmlTagRe         = regexp.MustCompile(`<(\/?)(\w+)([^>]*?)>`)
	tagClassAttrRe    = regexp.MustCompile(`class="([^"]+)"`)
	shortcodeRe       = regexp.MustCompile(`\{\{<\s*(\/?)\s*([a-zA-Z0-9_-]+)([^>]*)>\}\}`)
	figureTagRe       = regexp.MustCompile(`(?i)<figure\b`)
	figcaptionTagRe   = regexp.MustCompile(`(?i)<figcaption\b`)
	imgSrcRe          = regexp.MustCompile(`(?i)<img\s+[^>]*src="([^"]+)"`)
	httpURLRe         = regexp.MustCompile(`(?i)^https?://`)
	nonWebPExtRe      = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|bmp|tiff?)$`)
	svgBlockRe        = regexp.MustCompile(`(?is)<svg\b.*?</svg>`)
	svgForbiddenTagRe = regexp.MustCompile(`(?i)<(?:p|div|br)\b`)
	svgCircledDigitRe = regexp.MustCompile(`[\x{2460}-\x{2473}]`)
	svgEmptyTspanDyRe = regexp.MustCompile(`(?is)<tspan\b[^>]*\bdy\s*=\s*["'][^"']+["'][^>]*>\s*</tspan>`)
	svgTextBlockRe    = regexp.MustCompile(`(?is)<text\b[^>]*>(.*?)</text>`)
	svgAnyTagRe       = regexp.MustCompile(`<[^>]+>`)
	svgRawMathRe      = regexp.MustCompile(`\b[A-Za-z]_[A-Za-z0-9]{1,3}\b|\^[0-9]+`)
	svgRectOrLineRe   = regexp.MustCompile(`(?i)<(rect|line)\b[^>]*>`)
	svgMarkerAttrRe   = regexp.MustCompile(`\bmarker-(?:start|end)\s*=`)
	placeholderRe     = regexp.MustCompile(`\{\{(?:sec|fig|tab):[^}\n]+\}\}`)
	heroTaglineRe     = regexp.MustCompile(`(?m)^hero_tagline:\s*["']?([^\n"']+)["']?\s*$`)
	cjkCharRe         = regexp.MustCompile(`[\x{4e00}-\x{9fff}]`)
	codeInlineRe      = regexp.MustCompile(`(?i)<code>([^<]{1,24})</code>`)
	codeMathSubRe     = regexp.MustCompile(`^[A-Za-z]_[A-Za-z0-9θφψαβγμσ]{1,2}$`)
	codeMathSymRe     = regexp.MustCompile(`[θφψαβγμσ]|\^[A-Za-z0-9]|⌊|⌋`)
	dataAutoSecRe     = regexp.MustCompile(`(?i)\bdata-auto-sec\b`)
	hardSecRefRe      = regexp.MustCompile(`第\s*\d+\.\d+(?:\.\d+)?\s*节`)
	ignoredCodeTagRe  = regexp.MustCompile(`(?is)<(pre|code|script|style|svg)\b.*?</(?:pre|code|script|style|svg)>`)
	yamlKeyLineRe     = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_-]*):\s*(.*)$`)
	inlineTomlCloseRe = regexp.MustCompile(` \+\+\+$`)
)

type htmlToken struct {
	kind string
	tag  string
	cls  string
	name string
	pos  int
	raw  string
}

type stackItem struct {
	kind string
	tag  string
	cls  string
	name string
	line int
	raw  string
}

type svgRect struct {
	x1, x2, y1, y2 float64
}

type frontmatterSplit struct {
	fmType           string
	ok               bool
	errMsg           string
	block            string
	body             string
	frontmatterLines int
}

func CheckHTMLFile(path string) ([]Finding, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read html file %s: %w", path, err)
	}
	return CheckHTMLSource(path, string(data)), nil
}

func CheckHTMLSource(path, raw string) []Finding {
	fm := splitFrontmatter(raw)
	var findings []Finding
	if !fm.ok {
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "html-frontmatter-delimiter",
			Path:     path,
			Line:     1,
			Message:  fm.errMsg,
		})
	} else if fm.fmType == "yaml" {
		findings = append(findings, validateYAMLBlock(path, fm.block, 1)...)
	}

	findings = append(findings, lintHTMLBody(path, fm.body, fm.frontmatterLines)...)
	findings = append(findings, lintImageFormat(path, fm.body, fm.frontmatterLines)...)
	findings = append(findings, lintInlineSVGs(path, fm.body, fm.frontmatterLines)...)
	findings = append(findings, lintUnexpandedPlaceholders(path, fm.body, fm.frontmatterLines)...)
	findings = append(findings, lintReportRules(path, raw, fm.body, fm.frontmatterLines)...)
	findings = append(findings, lintFrontmatterFields(path, fm)...)
	return findings
}

func splitFrontmatter(raw string) frontmatterSplit {
	if strings.HasPrefix(raw, "---\n") {
		end := strings.Index(raw[4:], "\n---\n")
		if end == -1 {
			return frontmatterSplit{fmType: "yaml", ok: false, errMsg: "YAML frontmatter starts with --- but has no closing ---", body: raw}
		}
		endIdx := 4 + end
		return frontmatterSplit{
			fmType:           "yaml",
			ok:               true,
			block:            raw[4:endIdx],
			body:             raw[endIdx+5:],
			frontmatterLines: strings.Count(raw[:endIdx+5], "\n"),
		}
	}
	if strings.HasPrefix(raw, "+++\n") {
		end := strings.Index(raw[4:], "\n+++\n")
		if end == -1 {
			return frontmatterSplit{fmType: "toml", ok: false, errMsg: "TOML frontmatter starts with +++ but has no closing +++", body: raw}
		}
		endIdx := 4 + end
		return frontmatterSplit{
			fmType:           "toml",
			ok:               true,
			block:            raw[4:endIdx],
			body:             raw[endIdx+5:],
			frontmatterLines: strings.Count(raw[:endIdx+5], "\n"),
		}
	}
	if strings.HasPrefix(raw, "+++ ") {
		nl := strings.IndexByte(raw, '\n')
		firstLine := raw
		body := ""
		if nl != -1 {
			firstLine = raw[:nl]
			body = raw[nl+1:]
		}
		if !inlineTomlCloseRe.MatchString(firstLine) {
			return frontmatterSplit{fmType: "toml-inline", ok: false, errMsg: "Inline TOML frontmatter starts with +++ but has no closing +++ on the same line", body: raw}
		}
		return frontmatterSplit{fmType: "toml-inline", ok: true, block: firstLine, body: body, frontmatterLines: 1}
	}
	return frontmatterSplit{ok: true, body: raw}
}

func validateYAMLBlock(path, block string, lineOffset int) []Finding {
	var findings []Finding
	lines := strings.Split(block, "\n")
	inLiteral := false
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		if inLiteral {
			if len(line) > 0 && line[0] != ' ' && line[0] != '\t' {
				inLiteral = false
			} else {
				continue
			}
		}
		colon := strings.IndexByte(line, ':')
		if colon == -1 {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "html-frontmatter-yaml",
				Path:     path,
				Line:     lineOffset + i + 1,
				Message:  fmt.Sprintf("Malformed YAML frontmatter line: missing colon (%s)", trim),
			})
			continue
		}
		if strings.TrimSpace(line[colon+1:]) == "|" {
			inLiteral = true
		}
	}
	return findings
}

func tokenizeHTMLLine(line string) []htmlToken {
	clean := displayMathRe.ReplaceAllString(line, " ")
	clean = inlineMathRe.ReplaceAllString(clean, " ")
	clean = bracketMathRe.ReplaceAllString(clean, " ")
	clean = parenMathRe.ReplaceAllString(clean, " ")

	var tokens []htmlToken
	for _, m := range htmlTagRe.FindAllStringSubmatchIndex(clean, -1) {
		slash := clean[m[2]:m[3]]
		tag := strings.ToLower(clean[m[4]:m[5]])
		attrs := clean[m[6]:m[7]]
		if voidOrSvgTags[tag] || !blockTags[tag] || strings.HasSuffix(attrs, "/") {
			continue
		}
		cls := ""
		if cm := tagClassAttrRe.FindStringSubmatch(attrs); cm != nil {
			cls = cm[1]
		}
		kind := "open"
		if slash == "/" {
			kind = "close"
		}
		tokens = append(tokens, htmlToken{
			kind: kind,
			tag:  tag,
			cls:  cls,
			pos:  m[0],
			raw:  clean[m[0]:m[1]],
		})
	}
	for _, m := range shortcodeRe.FindAllStringSubmatchIndex(line, -1) {
		slash := line[m[2]:m[3]]
		name := line[m[4]:m[5]]
		kind := "shortcode-open"
		if slash != "" {
			kind = "shortcode-close"
		}
		tokens = append(tokens, htmlToken{
			kind: kind,
			tag:  "shortcode",
			name: name,
			pos:  m[0],
			raw:  line[m[0]:m[1]],
		})
	}
	sort.Slice(tokens, func(i, j int) bool {
		return tokens[i].pos < tokens[j].pos
	})
	return tokens
}

func lintHTMLBody(path, body string, frontmatterLines int) []Finding {
	var findings []Finding
	var stack []stackItem
	lines := strings.Split(body, "\n")
	wrapCloseLine := 0
	lastHeadingLevel := 1
	inPreBlock := false
	inComment := false

	for i, line := range lines {
		lineNo := frontmatterLines + i + 1
		if strings.Contains(line, "<pre") && !strings.Contains(line, "</pre>") {
			inPreBlock = true
		}
		if inPreBlock {
			if strings.Contains(line, "</pre>") {
				inPreBlock = false
			}
			continue
		}

		working := line
		if inComment {
			end := strings.Index(working, "-->")
			if end == -1 {
				continue
			}
			working = working[end+3:]
			inComment = false
		}
		for {
			start := strings.Index(working, "<!--")
			if start == -1 {
				break
			}
			end := strings.Index(working[start+4:], "-->")
			if end == -1 {
				working = working[:start]
				inComment = true
				break
			}
			endIdx := start + 4 + end
			working = working[:start] + " " + working[endIdx+3:]
		}

		for _, tok := range tokenizeHTMLLine(working) {
			switch tok.kind {
			case "shortcode-open":
				if pairedShortcodes[tok.name] {
					stack = append(stack, stackItem{kind: "shortcode", tag: "shortcode", name: tok.name, line: lineNo, raw: tok.raw})
				} else if !selfClosingShortcodes[tok.name] {
					findings = append(findings, Finding{
						Severity: SeverityWarning,
						Rule:     "html-shortcode-unknown",
						Path:     path,
						Line:     lineNo,
						Message:  fmt.Sprintf("Unknown shortcode '%s' treated as self-closing", tok.name),
					})
				}
			case "shortcode-close":
				if len(stack) == 0 || stack[len(stack)-1].kind != "shortcode" || stack[len(stack)-1].name != tok.name {
					findings = append(findings, Finding{
						Severity: SeverityError,
						Rule:     "html-shortcode-mismatch",
						Path:     path,
						Line:     lineNo,
						Message:  fmt.Sprintf("Shortcode close mismatch: {{< /%s >}}", tok.name),
					})
				} else {
					stack = stack[:len(stack)-1]
				}
			case "open":
				if len(tok.tag) == 2 && tok.tag[0] == 'h' && tok.tag[1] >= '1' && tok.tag[1] <= '6' {
					level := int(tok.tag[1] - '0')
					if level == 1 {
						findings = append(findings, Finding{
							Severity: SeverityError,
							Rule:     "html-heading-h1",
							Path:     path,
							Line:     lineNo,
							Message:  "Body must not contain <h1>; frontmatter title renders the page <h1>",
						})
					} else {
						if level > lastHeadingLevel+1 {
							findings = append(findings, Finding{
								Severity: SeverityWarning,
								Rule:     "html-heading-skip",
								Path:     path,
								Line:     lineNo,
								Message:  fmt.Sprintf("Heading level skip: <h%d> follows <h%d>", level, lastHeadingLevel),
							})
						}
						lastHeadingLevel = level
					}
				}
				stack = append(stack, stackItem{kind: "tag", tag: tok.tag, cls: tok.cls, line: lineNo, raw: tok.raw})
			case "close":
				if len(stack) == 0 {
					findings = append(findings, Finding{
						Severity: SeverityError,
						Rule:     "html-tag-extra",
						Path:     path,
						Line:     lineNo,
						Message:  fmt.Sprintf("Extra </%s> with no matching open tag", tok.tag),
					})
					continue
				}
				top := stack[len(stack)-1]
				if top.kind == "shortcode" {
					findings = append(findings, Finding{
						Severity: SeverityError,
						Rule:     "html-tag-mismatch",
						Path:     path,
						Line:     lineNo,
						Message:  fmt.Sprintf("Tag mismatch: </%s> found but expected {{< /%s >}} (opened at L%d)", tok.tag, top.name, top.line),
					})
				} else if top.tag != tok.tag {
					clsHint := ""
					if top.cls != "" {
						clsHint = fmt.Sprintf(` class="%s"`, top.cls)
					}
					findings = append(findings, Finding{
						Severity: SeverityError,
						Rule:     "html-tag-mismatch",
						Path:     path,
						Line:     lineNo,
						Message:  fmt.Sprintf("Tag mismatch: </%s> found but expected </%s> (opened at L%d%s)", tok.tag, top.tag, top.line, clsHint),
					})
				} else {
					if top.tag == "div" && top.cls == "wrap" && wrapCloseLine == 0 {
						wrapCloseLine = lineNo
					}
					stack = stack[:len(stack)-1]
				}
			}
		}
	}

	for _, unclosed := range stack {
		if unclosed.kind == "tag" {
			clsHint := ""
			if unclosed.cls != "" {
				clsHint = fmt.Sprintf(` class="%s"`, unclosed.cls)
			}
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "html-tag-unclosed",
				Path:     path,
				Line:     unclosed.line,
				Message:  fmt.Sprintf("Unclosed <%s%s>", unclosed.tag, clsHint),
			})
		} else {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "html-shortcode-unclosed",
				Path:     path,
				Line:     unclosed.line,
				Message:  fmt.Sprintf("Unclosed shortcode {{< %s >}}", unclosed.name),
			})
		}
	}

	if wrapCloseLine > 0 && wrapCloseLine < frontmatterLines+len(lines) {
		after := lines[wrapCloseLine-frontmatterLines:]
		hasContent := false
		for _, l := range after {
			if strings.TrimSpace(l) != "" && !strings.Contains(l, "</div>") {
				hasContent = true
				break
			}
		}
		hasNonWrapUnclosed := false
		for _, s := range stack {
			if s.kind == "tag" && s.cls != "wrap" {
				hasNonWrapUnclosed = true
				break
			}
		}
		if hasContent || hasNonWrapUnclosed {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "html-wrap-closed-early",
				Path:     path,
				Line:     wrapCloseLine,
				Message:  `<div class="wrap"> closed prematurely; content after it falls outside the article container`,
			})
		}
	}

	return findings
}

func lintImageFormat(path, body string, lineOffset int) []Finding {
	var findings []Finding
	for i, line := range strings.Split(body, "\n") {
		lineNo := lineOffset + i + 1
		if figureTagRe.MatchString(line) {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "html-image-figure",
				Path:     path,
				Line:     lineNo,
				Message:  `Use <div class="photo"> instead of <figure>`,
			})
		}
		if figcaptionTagRe.MatchString(line) {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "html-image-figcaption",
				Path:     path,
				Line:     lineNo,
				Message:  `Use <div class="cap"> instead of <figcaption>`,
			})
		}
		if m := imgSrcRe.FindStringSubmatch(line); m != nil {
			src := m[1]
			if httpURLRe.MatchString(src) {
				findings = append(findings, Finding{
					Severity: SeverityError,
					Rule:     "html-image-hotlink",
					Path:     path,
					Line:     lineNo,
					Message:  fmt.Sprintf("Hotlink not allowed: %s", src),
				})
			}
			if nonWebPExtRe.MatchString(src) {
				findings = append(findings, Finding{
					Severity: SeverityError,
					Rule:     "html-image-non-webp",
					Path:     path,
					Line:     lineNo,
					Message:  fmt.Sprintf("Image must be WebP format: %s", src),
				})
			}
			if strings.HasPrefix(src, "/media/") {
				findings = append(findings, Finding{
					Severity: SeverityWarning,
					Rule:     "html-image-leading-slash",
					Path:     path,
					Line:     lineNo,
					Message:  fmt.Sprintf("Image path should not start with '/': %s", src),
				})
			}
		}
	}
	return findings
}

func parseSVGNumAttr(tag, name string) (float64, bool) {
	re := regexp.MustCompile(`\b` + name + `\s*=\s*["'](-?\d+(?:\.\d+)?)["']`)
	m := re.FindStringSubmatch(tag)
	if m == nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func lintInlineSVGs(path, body string, lineOffset int) []Finding {
	var findings []Finding
	for _, match := range svgBlockRe.FindAllStringIndex(body, -1) {
		svg := body[match[0]:match[1]]
		startLine := lineOffset + strings.Count(body[:match[0]], "\n") + 1

		if svgForbiddenTagRe.MatchString(svg) {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "svg-html-tag",
				Path:     path,
				Line:     startLine,
				Message:  "Inline SVG contains HTML block/break tag (<p>/<div>/<br>), which breaks rendering",
			})
		}
		if c := svgCircledDigitRe.FindString(svg); c != "" {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "svg-circled-digit",
				Path:     path,
				Line:     startLine,
				Message:  fmt.Sprintf(`Inline SVG contains circled digit %q (use "1." / "2." to avoid blank glyph fallback)`, c),
			})
		}
		if dyIdx := svgEmptyTspanDyRe.FindStringIndex(svg); dyIdx != nil {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "svg-empty-tspan-dy",
				Path:     path,
				Line:     startLine + strings.Count(svg[:dyIdx[0]], "\n"),
				Message:  `Inline SVG contains empty <tspan dy=...> reset (ignored by browsers, causes baseline drift); use baseline-shift="sub"/"super"`,
			})
		}

		for _, tm := range svgTextBlockRe.FindAllStringSubmatchIndex(svg, -1) {
			plain := strings.TrimSpace(svgAnyTagRe.ReplaceAllString(svg[tm[2]:tm[3]], ""))
			lineNo := startLine + strings.Count(svg[:tm[0]], "\n")
			if strings.Contains(plain, "边界说明：") {
				findings = append(findings, Finding{
					Severity: SeverityError,
					Rule:     "svg-boundary-note",
					Path:     path,
					Line:     lineNo,
					Message:  `Inline SVG contains a prose "边界说明：" bar; place boundary notes in article text instead`,
				})
			}
			if rawMath := svgRawMathRe.FindString(plain); rawMath != "" {
				findings = append(findings, Finding{
					Severity: SeverityWarning,
					Rule:     "svg-raw-math",
					Path:     path,
					Line:     lineNo,
					Message:  fmt.Sprintf("Inline SVG uses plain ASCII subscript/superscript %q; use <tspan dy=...> or Draw.io math: true LaTeX", rawMath),
				})
			}
		}

		var rects []svgRect
		for _, em := range svgRectOrLineRe.FindAllStringSubmatchIndex(svg, -1) {
			tag := svg[em[0]:em[1]]
			kind := strings.ToLower(svg[em[2]:em[3]])
			lineNo := startLine + strings.Count(svg[:em[0]], "\n")
			if kind == "rect" {
				x, okX := parseSVGNumAttr(tag, "x")
				y, okY := parseSVGNumAttr(tag, "y")
				w, okW := parseSVGNumAttr(tag, "width")
				h, okH := parseSVGNumAttr(tag, "height")
				if okX && okY && okW && okH && w >= 120 && w <= 700 && h >= 28 && h <= 120 {
					rects = append(rects, svgRect{x1: x, x2: x + w, y1: y, y2: y + h})
				}
				continue
			}
			x1, okX1 := parseSVGNumAttr(tag, "x1")
			x2, okX2 := parseSVGNumAttr(tag, "x2")
			y1, okY1 := parseSVGNumAttr(tag, "y1")
			y2, okY2 := parseSVGNumAttr(tag, "y2")
			if !okX1 || !okX2 || !okY1 || !okY2 {
				continue
			}
			if svgMarkerAttrRe.MatchString(tag) && absFloat(x2-x1) > 2 && absFloat(y2-y1) > 2 {
				findings = append(findings, Finding{
					Severity: SeverityError,
					Rule:     "svg-diagonal-connector",
					Path:     path,
					Line:     lineNo,
					Message:  fmt.Sprintf("Diagonal SVG connector line (%.0f,%.0f -> %.0f,%.0f); use orthogonal horizontal/vertical <path> segments", x1, y1, x2, y2),
				})
			}
			if x1 == x2 && absFloat(y2-y1) >= 120 {
				ly1, ly2 := y1, y2
				if ly1 > ly2 {
					ly1, ly2 = ly2, ly1
				}
				for _, r := range rects {
					if x1 > r.x1+8 && x1 < r.x2-8 && ly1 < r.y2 && ly2 > r.y1 {
						findings = append(findings, Finding{
							Severity: SeverityError,
							Rule:     "svg-guide-over-box",
							Path:     path,
							Line:     lineNo,
							Message:  fmt.Sprintf("Vertical SVG guide line at x=%.0f is drawn on top of a box (draw guide lines behind lane boxes or shorten y2)", x1),
						})
						break
					}
				}
			}
		}
	}
	return findings
}

func lintUnexpandedPlaceholders(path, body string, lineOffset int) []Finding {
	var findings []Finding
	inPreOrCode := false
	inComment := false
	for i, line := range strings.Split(body, "\n") {
		lineNo := lineOffset + i + 1
		if (strings.Contains(line, "<pre") && !strings.Contains(line, "</pre>")) ||
			(strings.Contains(line, "<code") && !strings.Contains(line, "</code>")) {
			inPreOrCode = true
		}
		if inPreOrCode {
			if strings.Contains(line, "</pre>") || strings.Contains(line, "</code>") {
				inPreOrCode = false
			}
			continue
		}
		working := line
		if inComment {
			end := strings.Index(working, "-->")
			if end == -1 {
				continue
			}
			working = working[end+3:]
			inComment = false
		}
		for {
			start := strings.Index(working, "<!--")
			if start == -1 {
				break
			}
			end := strings.Index(working[start+4:], "-->")
			if end == -1 {
				working = working[:start]
				inComment = true
				break
			}
			endIdx := start + 4 + end
			working = working[:start] + " " + working[endIdx+3:]
		}
		working = codeInlineRe.ReplaceAllString(working, " ")
		for _, m := range placeholderRe.FindAllString(working, -1) {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "placeholder-unexpanded",
				Path:     path,
				Line:     lineNo,
				Message:  fmt.Sprintf("Unexpanded reference placeholder %s", m),
			})
		}
	}
	return findings
}

func lintReportRules(path, raw, body string, lineOffset int) []Finding {
	var findings []Finding
	if m := heroTaglineRe.FindStringSubmatch(raw); m != nil {
		cjk := len(cjkCharRe.FindAllString(m[1], -1))
		if cjk > 45 {
			findings = append(findings, Finding{
				Severity: SeverityWarning,
				Rule:     "report-hero-tagline-length",
				Path:     path,
				Line:     1,
				Message:  fmt.Sprintf("hero_tagline has %d CJK chars (guideline: <= 40 chars, single-line summary only)", cjk),
			})
		}
	}
	for _, cm := range codeInlineRe.FindAllStringSubmatchIndex(body, -1) {
		txt := strings.TrimSpace(body[cm[2]:cm[3]])
		if (codeMathSubRe.MatchString(txt) || codeMathSymRe.MatchString(txt)) && !strings.Contains(txt, "/") {
			findings = append(findings, Finding{
				Severity: SeverityWarning,
				Rule:     "report-code-math",
				Path:     path,
				Line:     lineOffset + strings.Count(body[:cm[0]], "\n") + 1,
				Message:  fmt.Sprintf(`<code>%s</code> looks like plain-text math; use MathJax \(...\) instead`, txt),
			})
		}
	}
	if dataAutoSecRe.MatchString(body) {
		stripped := ignoredCodeTagRe.ReplaceAllString(body, "")
		hardRefs := hardSecRefRe.FindAllString(stripped, -1)
		if len(hardRefs) > 0 {
			findings = append(findings, Finding{
				Severity: SeverityWarning,
				Rule:     "report-hardcoded-sec-ref",
				Path:     path,
				Line:     lineOffset + 1,
				Message:  fmt.Sprintf(`Page uses data-auto-sec but has %d hardcoded section ref(s) (e.g. %q); prefer [[sec:<key>]]`, len(hardRefs), hardRefs[0]),
			})
		}
	}
	return findings
}

func lintFrontmatterFields(path string, fm frontmatterSplit) []Finding {
	if !fm.ok || fm.fmType == "" {
		return nil
	}
	var findings []Finding
	present := make(map[string]bool)
	for _, line := range strings.Split(fm.block, "\n") {
		if m := yamlKeyLineRe.FindStringSubmatch(line); m != nil {
			present[m[1]] = true
		}
	}
	for _, dep := range deprecatedFMFields {
		if present[dep] {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "fm-deprecated-field",
				Path:     path,
				Line:     1,
				Message:  fmt.Sprintf("Deprecated frontmatter field '%s' — use aliases with categories/ path instead", dep),
			})
		}
	}
	parsed := ParseFrontmatter("---\n" + fm.block + "\n---\n")
	if parsed.Title == "" && fm.fmType == "yaml" {
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "fm-missing-title",
			Path:     path,
			Line:     1,
			Message:  "Missing required frontmatter field: title",
		})
	}
	if len(parsed.Aliases) > 0 && ExtractCategoryPath(parsed.Aliases) == "" {
		findings = append(findings, Finding{
			Severity: SeverityWarning,
			Rule:     "fm-alias-category",
			Path:     path,
			Line:     1,
			Message:  "No categories/ path found in aliases",
		})
	}
	return findings
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
