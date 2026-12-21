package syntax

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	htmlTagRe      = regexp.MustCompile(`<[^<>]*>`)
	htmlBlockOpenRe = regexp.MustCompile(`(?i)<(pre|code|script|style)\b[^>]*>`)
	displayMathRe  = regexp.MustCompile(`(?s)\\\[(.+?)\\\]`)
	inlineMathRe   = regexp.MustCompile(`(?s)\\\((.+?)\\\)`)
	displayMathPRe = regexp.MustCompile(`<p([^>]*)>\s*@@MATH_DISPLAY_(\d+)@@\s*</p>`)
	textAlignRe    = regexp.MustCompile(`text-align\s*:\s*([^;"]+)`)
	tokenHTMLTagRe = regexp.MustCompile(`@@HTML_TAG_(\d+)@@`)
	tokenBlockRe   = regexp.MustCompile(`@@HTML_BLOCK_(\d+)@@`)
	tokenDisplayRe = regexp.MustCompile(`@@MATH_DISPLAY_(\d+)@@`)
)

func ProtectHTMLTags(input string, fn func(string) string) string {
	var tags []string
	masked := htmlTagRe.ReplaceAllStringFunc(input, func(tag string) string {
		token := fmt.Sprintf("@@HTML_TAG_%d@@", len(tags))
		tags = append(tags, tag)
		return token
	})
	out := fn(masked)
	return tokenHTMLTagRe.ReplaceAllStringFunc(out, func(tok string) string {
		m := tokenHTMLTagRe.FindStringSubmatch(tok)
		if idx, err := strconv.Atoi(m[1]); err == nil && idx < len(tags) {
			return tags[idx]
		}
		return tok
	})
}

// ProtectHTMLBlocks masks pre, code, script, and style elements without relying on backreferences (RE2).
func ProtectHTMLBlocks(input string, fn func(string) string) string {
	var blocks []string
	var buf strings.Builder
	pos := 0
	for pos < len(input) {
		loc := htmlBlockOpenRe.FindStringSubmatchIndex(input[pos:])
		if loc == nil {
			buf.WriteString(input[pos:])
			break
		}
		openStart := pos + loc[0]
		openEnd := pos + loc[1]
		tagName := strings.ToLower(input[pos+loc[2] : pos+loc[3]])
		closeTag := "</" + tagName + ">"
		closeIdx := indexCaseInsensitive(input[openEnd:], closeTag)
		if closeIdx < 0 {
			buf.WriteString(input[pos:openEnd])
			pos = openEnd
			continue
		}
		blockEnd := openEnd + closeIdx + len(closeTag)
		buf.WriteString(input[pos:openStart])
		token := fmt.Sprintf("@@HTML_BLOCK_%d@@", len(blocks))
		blocks = append(blocks, input[openStart:blockEnd])
		buf.WriteString(token)
		pos = blockEnd
	}
	out := fn(buf.String())
	return tokenBlockRe.ReplaceAllStringFunc(out, func(tok string) string {
		m := tokenBlockRe.FindStringSubmatch(tok)
		if idx, err := strconv.Atoi(m[1]); err == nil && idx < len(blocks) {
			return blocks[idx]
		}
		return tok
	})
}

func indexCaseInsensitive(s, lowerSubstr string) int {
	n := len(lowerSubstr)
	if n == 0 {
		return 0
	}
	if len(s) < n {
		return -1
	}
	first := lowerSubstr[0]
	for i := 0; i <= len(s)-n; i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != first {
			continue
		}
		match := true
		for j := 1; j < n; j++ {
			cj := s[i+j]
			if cj >= 'A' && cj <= 'Z' {
				cj += 'a' - 'A'
			}
			if cj != lowerSubstr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func escapeMathText(latex string) string {
	r := strings.ReplaceAll(latex, "<", "&lt;")
	return strings.ReplaceAll(r, ">", "&gt;")
}

func TransformMath(bodyHTML string) string {
	return ProtectHTMLBlocks(bodyHTML, func(unblocked string) string {
		var displayMath []string
		// Mask display math before inline math so nested content stays intact.
		s := displayMathRe.ReplaceAllStringFunc(unblocked, func(match string) string {
			inner := strings.TrimSpace(match[2 : len(match)-2])
			token := fmt.Sprintf("@@MATH_DISPLAY_%d@@", len(displayMath))
			displayMath = append(displayMath, `<div class="math-block">\[`+escapeMathText(inner)+`\]</div>`)
			return token
		})

		s = ProtectHTMLTags(s, func(text string) string {
			return inlineMathRe.ReplaceAllStringFunc(text, func(match string) string {
				inner := match[2 : len(match)-2]
				return `<span class="math-inline">\(` + escapeMathText(inner) + `\)</span>`
			})
		})

		// Absorb wrapping <p> around display math blocks to keep HTML valid.
		s = displayMathPRe.ReplaceAllStringFunc(s, func(match string) string {
			m := displayMathPRe.FindStringSubmatch(match)
			attrs := m[1]
			idx, err := strconv.Atoi(m[2])
			if err != nil || idx >= len(displayMath) {
				return match
			}
			block := displayMath[idx]
			if alignMatch := textAlignRe.FindStringSubmatch(attrs); alignMatch != nil {
				align := strings.TrimSpace(alignMatch[1])
				return strings.Replace(block, `class="math-block"`, `class="math-block" style="text-align:`+align+`"`, 1)
			}
			return block
		})

		return tokenDisplayRe.ReplaceAllStringFunc(s, func(tok string) string {
			m := tokenDisplayRe.FindStringSubmatch(tok)
			if idx, err := strconv.Atoi(m[1]); err == nil && idx < len(displayMath) {
				return displayMath[idx]
			}
			return tok
		})
	})
}
