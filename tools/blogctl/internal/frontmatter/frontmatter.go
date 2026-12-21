package frontmatter

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Result struct {
	Data    map[string]any
	Content string
}

var (
	singleLineTOMLRe = regexp.MustCompile(`^\+\+\+ ([\s\S]+?) \+\+\+($|\n)`)
	tomlPairRe       = regexp.MustCompile(`([\w-]+)\s*=\s*("[^"]*"|'[^']*'|\S+)`)
	multiLineTOMLRe  = regexp.MustCompile(`^\+\+\+\n([\s\S]*?)\n\+\+\+(\n|$)`)
	emptyTOMLRe      = regexp.MustCompile(`^\+\+\+\n\+\+\+\n([\s\S]*)$`)
	yamlBlockRe      = regexp.MustCompile(`^---\n([\s\S]*?)\n---\n([\s\S]*)$`)
	digitsOnlyRe     = regexp.MustCompile(`^\d+$`)
	sectionRe        = regexp.MustCompile(`(?s)\{\{#([\w]+)\}\}(.*?)\{\{/([\w]+)\}\}`)
	varRe            = regexp.MustCompile(`\{\{([\w]+)\}\}`)
)

func stripQuotes(val string) string {
	if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
		return val[1 : len(val)-1]
	}
	return val
}

func Parse(content string) Result {
	normalized := strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n")

	if m := singleLineTOMLRe.FindStringSubmatch(normalized); m != nil {
		data := make(map[string]any)
		for _, pair := range tomlPairRe.FindAllStringSubmatch(m[1], -1) {
			data[pair[1]] = stripQuotes(pair[2])
		}
		body := ""
		if nl := strings.IndexByte(normalized, '\n'); nl >= 0 {
			body = normalized[nl+1:]
		}
		return Result{Data: data, Content: body}
	}

	if m := multiLineTOMLRe.FindStringSubmatch(normalized); m != nil {
		data := make(map[string]any)
		for _, line := range strings.Split(m[1], "\n") {
			eq := strings.IndexByte(line, '=')
			if eq == -1 || strings.TrimSpace(line) == "" {
				continue
			}
			key := strings.TrimSpace(line[:eq])
			if strings.HasPrefix(key, "#") {
				continue
			}
			data[key] = stripQuotes(strings.TrimSpace(line[eq+1:]))
		}
		body := ""
		if closeIdx := strings.Index(normalized[3:], "+++"); closeIdx >= 0 {
			start := 3 + closeIdx + 4
			if start <= len(normalized) {
				body = normalized[start:]
			}
		}
		return Result{Data: data, Content: body}
	}

	if m := emptyTOMLRe.FindStringSubmatch(normalized); m != nil {
		return Result{Data: make(map[string]any), Content: m[1]}
	}

	if m := yamlBlockRe.FindStringSubmatch(normalized); m != nil {
		return parseYAMLBlock(m[1], m[2])
	}

	return Result{Data: make(map[string]any), Content: normalized}
}

func parseYAMLBlock(block, body string) Result {
	data := make(map[string]any)
	lines := strings.Split(block, "\n")
	for i := 0; i < len(lines); {
		line := lines[i]
		ci := strings.IndexByte(line, ':')
		if ci == -1 {
			i++
			continue
		}
		key := strings.TrimSpace(line[:ci])
		if strings.HasPrefix(key, "#") {
			i++
			continue
		}
		val := stripQuotes(strings.TrimSpace(line[ci+1:]))
		if val == "|" {
			var parts []string
			i++
			for i < len(lines) && (strings.HasPrefix(lines[i], "  ") || lines[i] == "") {
				parts = append(parts, strings.TrimPrefix(lines[i], "  "))
				i++
			}
			val = strings.TrimSpace(strings.Join(parts, "\n"))
		} else {
			i++
		}
		if digitsOnlyRe.MatchString(val) && (key == "sub_id" || key == "sub_index" || key == "order") {
			if n, err := strconv.Atoi(val); err == nil {
				data[key] = n
				continue
			}
		}
		data[key] = val
	}
	return Result{Data: data, Content: body}
}

func ParseListField(val any) []string {
	if val == nil {
		return nil
	}
	switch v := val.(type) {
	case []string:
		out := make([]string, len(v))
		copy(out, v)
		return out
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			s := strings.TrimSpace(fmt.Sprint(item))
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		raw := strings.TrimSpace(v)
		if raw == "" {
			return nil
		}
		if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
			raw = raw[1 : len(raw)-1]
			parts := strings.Split(raw, ",")
			out := make([]string, 0, len(parts))
			for _, part := range parts {
				cleaned := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(part), "'", ""), `"`, "")
				if cleaned != "" {
					out = append(out, cleaned)
				}
			}
			return out
		}
		parts := strings.Split(raw, ",")
		out := make([]string, 0, len(parts))
		for _, part := range parts {
			cleaned := strings.TrimSpace(part)
			if cleaned != "" {
				out = append(out, cleaned)
			}
		}
		return out
	default:
		return nil
	}
}

func StringField(data map[string]any, key string) string {
	val, ok := data[key]
	if !ok || val == nil {
		return ""
	}
	return fmt.Sprint(val)
}

func IntField(data map[string]any, key string) (int, bool) {
	val, ok := data[key]
	if !ok || val == nil {
		return 0, false
	}
	switch v := val.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		return n, err == nil
	default:
		return 0, false
	}
}

func isTruthy(val any) bool {
	if val == nil {
		return false
	}
	switch v := val.(type) {
	case bool:
		return v
	case string:
		return v != ""
	case int:
		return v != 0
	case []map[string]any:
		return len(v) > 0
	case []any:
		return len(v) > 0
	default:
		return true
	}
}

func Render(tmpl string, data map[string]any) string {
	rendered := sectionRe.ReplaceAllStringFunc(tmpl, func(match string) string {
		m := sectionRe.FindStringSubmatch(match)
		if m[1] != m[3] {
			return match
		}
		key, block := m[1], m[2]
		val, ok := data[key]
		if !ok {
			return ""
		}
		switch arr := val.(type) {
		case []map[string]any:
			var b strings.Builder
			for _, item := range arr {
				d := item
				if link, hasLink := item["link"]; hasLink {
					d = map[string]any{
						"name": item["name"],
						"url":  link,
					}
				}
				b.WriteString(Render(block, d))
			}
			return b.String()
		case []any:
			var b strings.Builder
			for _, raw := range arr {
				item, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				d := item
				if link, hasLink := item["link"]; hasLink {
					d = map[string]any{
						"name": item["name"],
						"url":  link,
					}
				}
				b.WriteString(Render(block, d))
			}
			return b.String()
		default:
			if isTruthy(val) {
				return block
			}
			return ""
		}
	})

	return varRe.ReplaceAllStringFunc(rendered, func(match string) string {
		m := varRe.FindStringSubmatch(match)
		val, ok := data[m[1]]
		if !ok || val == nil {
			return match
		}
		return fmt.Sprint(val)
	})
}
