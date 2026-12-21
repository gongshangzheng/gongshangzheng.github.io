package syntax

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	citeKeyRe     = regexp.MustCompile(`\[@([^\[\]\n]+?)\]`)
	wikiBracketRe = regexp.MustCompile(`\[\[([^\[\]\n]+?)\]\]`)
	mathBlockRe   = regexp.MustCompile(`(?is)<div\s+class="math-block"(?:\s+style="[^"]*")?>[\s\S]*?</div>`)
	mathSpanRe    = regexp.MustCompile(`(?is)<span\s+class="math-inline"[^>]*>[\s\S]*?</span>`)
	nonSlugRe     = regexp.MustCompile(`[^\p{L}\p{N}\s-]+`)
	multiSpaceRe  = regexp.MustCompile(`\s+`)
	trailingParen = regexp.MustCompile(`\s*[（(][^（()）]{0,40}[)）]\s*$`)
	multiDashRe   = regexp.MustCompile(`-+`)
	colonSplitRe  = regexp.MustCompile(`[：:]`)
	tokenMathRe   = regexp.MustCompile(`@@LINK_MATH_(\d+)@@`)
)

func Slugify(text string) string {
	s := strings.TrimSpace(text)
	s = nonSlugRe.ReplaceAllString(s, "")
	s = multiSpaceRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	runes := []rune(s)
	if len(runes) > 60 {
		s = string(runes[:60])
	}
	if s == "" {
		return "section"
	}
	return s
}

func normalizeRefTitle(text string) string {
	s := trailingParen.ReplaceAllString(text, "")
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func toSlugish(text string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func fallbackSlug(title string) string {
	s := multiSpaceRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(title)), "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteString(url.PathEscape(string(r)))
		}
	}
	out := strings.Trim(multiDashRe.ReplaceAllString(b.String(), "-"), "-")
	if out == "" {
		return "index"
	}
	return out
}

func buildRefIndex(postMap map[string]string) (normMap map[string]string, suffixMap map[string]string, slugs map[string]bool) {
	normMap = make(map[string]string, len(postMap))
	suffixMap = make(map[string]string, len(postMap))
	slugs = make(map[string]bool, len(postMap))
	ambiguous := make(map[string]bool)

	for title, slug := range postMap {
		if n := normalizeRefTitle(title); n != "" {
			if _, exists := normMap[n]; !exists {
				normMap[n] = slug
			}
		}
		slugs[slug] = true
		if loc := colonSplitRe.FindStringIndex(title); loc != nil && loc[0] > 0 {
			if suf := normalizeRefTitle(title[loc[1]:]); suf != "" {
				if existing, exists := suffixMap[suf]; exists && existing != slug {
					ambiguous[suf] = true
				} else {
					suffixMap[suf] = slug
				}
			}
		}
	}
	for suf := range ambiguous {
		delete(suffixMap, suf)
	}
	return normMap, suffixMap, slugs
}

func lookupPostSlug(title string, postMap, normMap, suffixMap map[string]string, slugs map[string]bool) (string, bool) {
	if len(postMap) == 0 {
		return "", false
	}
	if slug, ok := postMap[title]; ok {
		return slug, true
	}
	norm := normalizeRefTitle(title)
	if slug, ok := normMap[norm]; ok {
		return slug, true
	}
	if slug, ok := suffixMap[norm]; ok {
		return slug, true
	}
	if loc := colonSplitRe.FindStringIndex(title); loc != nil && loc[0] > 0 {
		if suf := normalizeRefTitle(title[loc[1]:]); suf != "" {
			if slug, ok := suffixMap[suf]; ok {
				return slug, true
			}
		}
	}
	if candidate := toSlugish(title); candidate != "" && slugs[candidate] {
		return candidate, true
	}
	return "", false
}

func protectMathNodes(input string, fn func(string) string) string {
	var saved []string
	mask := func(m string) string {
		tok := fmt.Sprintf("@@LINK_MATH_%d@@", len(saved))
		saved = append(saved, m)
		return tok
	}
	s := mathBlockRe.ReplaceAllStringFunc(input, mask)
	s = mathSpanRe.ReplaceAllStringFunc(s, mask)
	out := fn(s)
	return tokenMathRe.ReplaceAllStringFunc(out, func(tok string) string {
		m := tokenMathRe.FindStringSubmatch(tok)
		if idx, err := strconv.Atoi(m[1]); err == nil && idx < len(saved) {
			return saved[idx]
		}
		return tok
	})
}

func ProcessLinks(bodyHTML string, postMap map[string]string, onXrefMiss func(title, url string)) string {
	normMap, suffixMap, slugs := buildRefIndex(postMap)

	return ProtectHTMLBlocks(bodyHTML, func(unblocked string) string {
		return protectMathNodes(unblocked, func(noMath string) string {
			return ProtectHTMLTags(noMath, func(text string) string {
				text = wikiBracketRe.ReplaceAllStringFunc(text, func(match string) string {
					m := wikiBracketRe.FindStringSubmatch(match)
					inner := strings.TrimSpace(m[1])

					// Keep numbering placeholders intact for numbering.go.
					if strings.HasPrefix(inner, "sec:") || strings.HasPrefix(inner, "fig:") || strings.HasPrefix(inner, "tab:") {
						return match
					}

					if strings.HasPrefix(inner, "@") {
						raw := strings.TrimSpace(inner[1:])
						title, label := raw, raw
						if pipe := strings.IndexByte(raw, '|'); pipe >= 0 {
							title = strings.TrimSpace(raw[:pipe])
							label = strings.TrimSpace(raw[pipe+1:])
						}
						slug, found := lookupPostSlug(title, postMap, normMap, suffixMap, slugs)
						var href string
						if found {
							href = "./" + slug + ".html"
						} else {
							href = "./" + fallbackSlug(title) + ".html"
							if onXrefMiss != nil {
								onXrefMiss(title, href)
							}
						}
						return `<a href="` + html.EscapeString(href) + `" class="xref" data-xref-title="` + html.EscapeString(title) + `">` + html.EscapeString(label) + `</a>`
					}

					target, label := inner, ""
					if pipe := strings.IndexByte(inner, '|'); pipe >= 0 {
						target = strings.TrimSpace(inner[:pipe])
						label = strings.TrimSpace(inner[pipe+1:])
					}
					pathPart, anchor := target, ""
					if hash := strings.IndexByte(target, '#'); hash >= 0 {
						pathPart = strings.TrimSpace(target[:hash])
						anchor = strings.TrimSpace(target[hash+1:])
					}
					var href string
					switch {
					case pathPart != "" && anchor != "":
						href = pathPart + "#" + anchor
					case pathPart != "":
						href = pathPart
					case anchor != "":
						href = "#" + Slugify(anchor)
					default:
						return match
					}
					if label == "" {
						if anchor != "" && pathPart == "" {
							label = "#" + anchor
						} else {
							label = target
						}
					}
					return `<a href="` + html.EscapeString(href) + `" class="jump-internal">` + html.EscapeString(label) + `</a>`
				})

				return citeKeyRe.ReplaceAllStringFunc(text, func(match string) string {
					m := citeKeyRe.FindStringSubmatch(match)
					key := strings.TrimSpace(m[1])
					esc := html.EscapeString(key)
					return `<cite data-cite-key="` + esc + `">` + esc + `</cite>`
				})
			})
		})
	})
}

var termItemBlockRe = regexp.MustCompile(`(?is)<(li|p)([^>]*)>([\s\S]*?)</(li|p)>`)

func ProcessTermDefinitions(input string) string {
	return ProtectHTMLBlocks(input, func(s string) string {
		if !strings.Contains(s, " :: ") {
			return s
		}
		return termItemBlockRe.ReplaceAllStringFunc(s, func(match string) string {
			m := termItemBlockRe.FindStringSubmatch(match)
			openTag := strings.ToLower(m[1])
			closeTag := strings.ToLower(m[4])
			if openTag != closeTag {
				return match
			}
			attrs := m[2]
			inner := m[3]
			lowerInner := strings.ToLower(inner)
			if strings.Contains(lowerInner, "<li") || strings.Contains(lowerInner, "<p") || strings.Contains(lowerInner, "<div") {
				return match
			}
			sepIdx := strings.Index(inner, " :: ")
			if sepIdx <= 0 {
				return match
			}
			term := inner[:sepIdx]
			def := inner[sepIdx+4:]
			return fmt.Sprintf(`<dl class="term-list"%s><%s class="term"><dt>%s</dt><dd>%s</dd></%s></dl>`, attrs, openTag, term, def, openTag)
		})
	})
}
