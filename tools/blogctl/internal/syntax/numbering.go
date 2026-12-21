package syntax

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

var (
	figTabPlaceholderRe = regexp.MustCompile(`\[\[(fig|tab):([A-Za-z0-9_-]+)\]\]`)
	secPlaceholderRe    = regexp.MustCompile(`\[\[sec:([A-Za-z0-9_-]+)\]\]`)
	autoSecAttrRe       = regexp.MustCompile(`(?i)\bdata-auto-sec\b`)
	validRefKeyRe       = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	leadingNumPrefixRe  = regexp.MustCompile(`^\d+(?:\.\d+)*\.?\s+`)
	figureOrTableOpenRe = regexp.MustCompile(`(?i)<(figure|table)\b([^>]*)>`)
	dataFigKeyRe        = regexp.MustCompile(`(?i)\bdata-fig-key\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	dataTabKeyRe        = regexp.MustCompile(`(?i)\bdata-tab-key\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	dataSecKeyRe        = regexp.MustCompile(`(?i)\bdata-sec-(?:key|id)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	dataAppendixRe      = regexp.MustCompile(`(?i)\bdata-appendix\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	sectionDivOpenRe    = regexp.MustCompile(`(?i)<(/?)(section|div|aside|footer)\b([^>]*)>`)
	headingOpenCloseRe  = regexp.MustCompile(`(?is)<(h([2-4]))\b([^>]*)>(.*?)</h[2-4]\s*>`)
	anchorTagSplitRe    = regexp.MustCompile(`(?i)(</?a\b[^>]*>)`)
	htmlCommentRe       = regexp.MustCompile(`(?s)<!--.*?-->`)
	classAttrRe         = regexp.MustCompile(`(?i)\bclass\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

func firstNonEmptyMatch(m []string, idxs ...int) string {
	for _, i := range idxs {
		if i < len(m) && m[i] != "" {
			return m[i]
		}
	}
	return ""
}

func hasClass(openTag, className string) bool {
	m := classAttrRe.FindStringSubmatch(openTag)
	if m == nil {
		return false
	}
	raw := firstNonEmptyMatch(m, 1, 2)
	for _, c := range strings.Fields(raw) {
		if c == className {
			return true
		}
	}
	return false
}

func isSkippedSectionTag(openTag string) bool {
	return hasClass(openTag, "sources") || hasClass(openTag, "footnotes")
}

func protectCommentsAndBlocks(input string, fn func(string) (string, error)) (string, error) {
	var comments []string
	masked := htmlCommentRe.ReplaceAllStringFunc(input, func(c string) string {
		tok := fmt.Sprintf("@@NUM_COMMENT_%d@@", len(comments))
		comments = append(comments, c)
		return tok
	})
	var innerErr error
	out := ProtectHTMLBlocks(masked, func(unblocked string) string {
		res, err := fn(unblocked)
		if err != nil {
			innerErr = err
			return unblocked
		}
		return res
	})
	if innerErr != nil {
		return "", innerErr
	}
	for i, c := range comments {
		out = strings.ReplaceAll(out, fmt.Sprintf("@@NUM_COMMENT_%d@@", i), c)
	}
	return out, nil
}

func NumberFiguresAndTables(input string) (string, error) {
	return protectCommentsAndBlocks(input, func(s string) (string, error) {
		hasRef := figTabPlaceholderRe.MatchString(s)
		figNums := make(map[string]int)
		tabNums := make(map[string]int)
		figCount, tabCount := 0, 0

		figTabBlockOpenRe := regexp.MustCompile(`(?is)<(figure|table|div)\b([^>]*)>`)
		classAttrRe := regexp.MustCompile(`(?i)\bclass\s*=\s*(?:"([^"]*)"|'([^']*)')`)
		for _, loc := range figTabBlockOpenRe.FindAllStringSubmatch(s, -1) {
			tag := strings.ToLower(loc[1])
			attrs := loc[2]
			isFig := tag == "figure"
			isTab := tag == "table"
			if tag == "div" {
				if cm := classAttrRe.FindStringSubmatch(attrs); cm != nil {
					cls := " " + firstNonEmptyMatch(cm, 1, 2) + " "
					if strings.Contains(cls, " photo ") || strings.Contains(cls, " figure ") {
						isFig = true
					}
					if strings.Contains(cls, " table-wrap ") {
						isTab = true
					}
				}
			}
			if isFig {
				var key string
				if m := dataFigKeyRe.FindStringSubmatch(attrs); m != nil {
					key = firstNonEmptyMatch(m, 1, 2, 3)
				} else if id := extractExistingID(attrs); strings.HasPrefix(id, "fig-") {
					key = strings.TrimPrefix(id, "fig-")
				}
				if key != "" {
					if !validRefKeyRe.MatchString(key) {
						return "", fmt.Errorf("invalid figure key %q", key)
					}
					if _, dup := figNums[key]; dup {
						return "", fmt.Errorf("duplicate figure key %q", key)
					}
					figCount++
					figNums[key] = figCount
				}
			} else if isTab {
				var key string
				if m := dataTabKeyRe.FindStringSubmatch(attrs); m != nil {
					key = firstNonEmptyMatch(m, 1, 2, 3)
				} else if id := extractExistingID(attrs); strings.HasPrefix(id, "tab-") {
					key = strings.TrimPrefix(id, "tab-")
				}
				if key != "" {
					if !validRefKeyRe.MatchString(key) {
						return "", fmt.Errorf("invalid table key %q", key)
					}
					if _, dup := tabNums[key]; dup {
						return "", fmt.Errorf("duplicate table key %q", key)
					}
					tabCount++
					tabNums[key] = tabCount
				}
			}
		}

		if !hasRef && figCount == 0 && tabCount == 0 {
			return s, nil
		}

		var resolveErr error
		out := figTabPlaceholderRe.ReplaceAllStringFunc(s, func(match string) string {
			if resolveErr != nil {
				return match
			}
			m := figTabPlaceholderRe.FindStringSubmatch(match)
			kind, key := m[1], m[2]
			if kind == "fig" {
				n, ok := figNums[key]
				if !ok {
					resolveErr = fmt.Errorf("unknown figure reference %s", match)
					return match
				}
				return fmt.Sprintf("图 %d", n)
			}
			n, ok := tabNums[key]
			if !ok {
				resolveErr = fmt.Errorf("unknown table reference %s", match)
				return match
			}
			return fmt.Sprintf("表 %d", n)
		})
		if resolveErr != nil {
			return "", resolveErr
		}
		return out, nil
	})
}

type textEdit struct {
	start int
	end   int
	text  string
}

func NumberSections(input string) (string, error) {
	return protectCommentsAndBlocks(input, func(s string) (string, error) {
		if !autoSecAttrRe.MatchString(s) && !secPlaceholderRe.MatchString(s) {
			return s, nil
		}

		type stackEntry struct {
			tag      string
			skipped  bool
			appendix string
		}
		var stack []stackEntry
		skipDepth := 0

		// Build byte-offset skip/appendix markers across container tags.
		type spanState struct {
			start    int
			end      int
			skipped  bool
			appendix string
		}
		var spans []spanState
		tagMatches := sectionDivOpenRe.FindAllStringSubmatchIndex(s, -1)
		curStart := 0
		curAppendix := ""
		for _, loc := range tagMatches {
			spans = append(spans, spanState{
				start:    curStart,
				end:      loc[0],
				skipped:  skipDepth > 0,
				appendix: curAppendix,
			})
			isClose := s[loc[2]:loc[3]] == "/"
			tagName := strings.ToLower(s[loc[4]:loc[5]])
			openTag := s[loc[0]:loc[1]]
			if isClose {
				if len(stack) > 0 && stack[len(stack)-1].tag == tagName {
					top := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					if top.skipped {
						skipDepth--
					}
					curAppendix = ""
					for i := len(stack) - 1; i >= 0; i-- {
						if stack[i].appendix != "" {
							curAppendix = stack[i].appendix
							break
						}
					}
				}
			} else {
				skipped := isSkippedSectionTag(openTag)
				app := ""
				if m := dataAppendixRe.FindStringSubmatch(openTag); m != nil {
					app = strings.TrimSpace(firstNonEmptyMatch(m, 1, 2))
				}
				if skipped {
					skipDepth++
				}
				if app != "" {
					curAppendix = app
				}
				stack = append(stack, stackEntry{tag: tagName, skipped: skipped, appendix: app})
			}
			curStart = loc[1]
		}
		spans = append(spans, spanState{
			start:    curStart,
			end:      len(s),
			skipped:  skipDepth > 0,
			appendix: curAppendix,
		})

		stateAt := func(pos int) (skipped bool, appendix string) {
			for _, sp := range spans {
				if pos >= sp.start && pos < sp.end {
					return sp.skipped, sp.appendix
				}
			}
			return false, ""
		}

		var h2, h3, h4 int
		lastAppendix := ""
		type secInfo struct {
			label  string
			anchor string
		}
		secRefs := make(map[string]secInfo)
		var edits []textEdit

		for _, loc := range headingOpenCloseRe.FindAllStringSubmatchIndex(s, -1) {
			skipped, appendix := stateAt(loc[0])
			if skipped {
				continue
			}
			if appendix != lastAppendix {
				if appendix != "" {
					h3, h4 = 0, 0
				}
				lastAppendix = appendix
			}
			level := int(s[loc[4]] - '0')
			openAttrs := s[loc[6]:loc[7]]
			innerStart, innerEnd := loc[8], loc[9]
			rawInner := s[innerStart:innerEnd]

			var prefix, refLabel string
			if appendix != "" {
				switch level {
				case 2:
					h3, h4 = 0, 0
					prefix = ""
					refLabel = fmt.Sprintf("附录 %s", appendix)
				case 3:
					h3++
					h4 = 0
					prefix = fmt.Sprintf("%s.%d ", appendix, h3)
					refLabel = fmt.Sprintf("附录 %s.%d", appendix, h3)
				default:
					h4++
					prefix = fmt.Sprintf("%s.%d.%d ", appendix, h3, h4)
					refLabel = fmt.Sprintf("附录 %s.%d.%d", appendix, h3, h4)
				}
			} else {
				switch level {
				case 2:
					h2++
					h3, h4 = 0, 0
					prefix = fmt.Sprintf("%d. ", h2)
					refLabel = fmt.Sprintf("第 %d 章", h2)
				case 3:
					h3++
					h4 = 0
					prefix = fmt.Sprintf("%d.%d ", h2, h3)
					refLabel = fmt.Sprintf("第 %d.%d 节", h2, h3)
				default:
					h4++
					prefix = fmt.Sprintf("%d.%d.%d ", h2, h3, h4)
					refLabel = fmt.Sprintf("第 %d.%d.%d 节", h2, h3, h4)
				}
			}

			anchor := extractExistingID(openAttrs)
			var keys []string
			if m := dataSecKeyRe.FindStringSubmatch(openAttrs); m != nil {
				k := firstNonEmptyMatch(m, 1, 2, 3)
				if !validRefKeyRe.MatchString(k) {
					return "", fmt.Errorf("invalid data-sec-key %q", k)
				}
				keys = append(keys, k)
			}
			if anchor != "" {
				k := strings.TrimPrefix(anchor, "sec-")
				if validRefKeyRe.MatchString(k) {
					dup := false
					for _, existing := range keys {
						if existing == k {
							dup = true
							break
						}
					}
					if !dup {
						keys = append(keys, k)
					}
				}
			}
			spanIDRe := regexp.MustCompile(`(?i)<span\b[^>]*\bid\s*=\s*["']([^"']+)["']`)
			for _, sm := range spanIDRe.FindAllStringSubmatch(rawInner, -1) {
				rawSpanID := sm[1]
				if anchor == "" {
					anchor = rawSpanID
				}
				k := strings.TrimPrefix(rawSpanID, "sec-")
				if validRefKeyRe.MatchString(k) {
					dup := false
					for _, existing := range keys {
						if existing == k {
							dup = true
							break
						}
					}
					if !dup {
						keys = append(keys, k)
					}
				}
			}
			for _, k := range keys {
				if _, exists := secRefs[k]; exists {
					return "", fmt.Errorf("duplicate section key %q", k)
				}
				targetAnchor := anchor
				if targetAnchor == "" {
					targetAnchor = k
				}
				secRefs[k] = secInfo{label: refLabel, anchor: targetAnchor}
			}

			stripped := leadingNumPrefixRe.ReplaceAllString(rawInner, "")
			updated := prefix + stripped
			if updated != rawInner {
				edits = append(edits, textEdit{start: innerStart, end: innerEnd, text: updated})
			}
		}

		var b strings.Builder
		cursor := 0
		for _, e := range edits {
			b.WriteString(s[cursor:e.start])
			b.WriteString(e.text)
			cursor = e.end
		}
		b.WriteString(s[cursor:])
		result := b.String()

		parts := anchorTagSplitRe.FindAllStringIndex(result, -1)
		var out strings.Builder
		insideAnchor := false
		pos := 0
		var resolveErr error
		replaceSecRefs := func(chunk string) string {
			return secPlaceholderRe.ReplaceAllStringFunc(chunk, func(match string) string {
				if resolveErr != nil {
					return match
				}
				m := secPlaceholderRe.FindStringSubmatch(match)
				info, ok := secRefs[m[1]]
				if !ok {
					resolveErr = fmt.Errorf("unknown section reference %s", match)
					return match
				}
				if insideAnchor {
					return info.label
				}
				return fmt.Sprintf(`<a class="sec-ref" href="#%s">%s</a>`, html.EscapeString(info.anchor), info.label)
			})
		}
		for _, loc := range parts {
			out.WriteString(replaceSecRefs(result[pos:loc[0]]))
			tag := result[loc[0]:loc[1]]
			if strings.HasPrefix(strings.ToLower(tag), "</a") {
				insideAnchor = false
			} else if strings.HasPrefix(strings.ToLower(tag), "<a") {
				insideAnchor = true
			}
			out.WriteString(tag)
			pos = loc[1]
		}
		out.WriteString(replaceSecRefs(result[pos:]))
		if resolveErr != nil {
			return "", resolveErr
		}
		return out.String(), nil
	})
}

func ApplyNumbering(html string) (string, error) {
	out, err := NumberSections(html)
	if err != nil {
		return "", err
	}
	return NumberFiguresAndTables(out)
}
