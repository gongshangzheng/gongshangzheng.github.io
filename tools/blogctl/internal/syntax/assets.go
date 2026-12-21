package syntax

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

type ShortcodeDep struct {
	ID     string   `json:"id"`
	Detect []string `json:"detect"`
	CSS    []string `json:"css"`
	JS     []string `json:"js"`
	CDN    []string `json:"cdn"`
}

type AssetDeps struct {
	CSS        []string
	JS         []string
	CDN        []string
	HasMath    bool
	HasCode    bool
	MatchedIDs []string
}

var (
	headBlockRe     = regexp.MustCompile(`(?is)<head\b[^>]*>.*?</head>`)
	scriptBlockRe   = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	styleBlockRe    = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	codeBlockLangRe = regexp.MustCompile(`(?i)<pre[^>]*>\s*<code[^>]*(?:class="[^"]*language-|language-)`)
	mathDisplayRe   = regexp.MustCompile(`(?s)\\\[.+?\\\]`)
	mathInlineRe    = regexp.MustCompile(`(?s)\\\(.+?\\\)`)
)

func StripHeadAndScripts(input string) string {
	s := headBlockRe.ReplaceAllString(input, "")
	s = scriptBlockRe.ReplaceAllString(s, "")
	return styleBlockRe.ReplaceAllString(s, "")
}

func HasCodeBlock(input string) bool {
	return codeBlockLangRe.MatchString(input)
}

func HasMathMarkup(input string) bool {
	body := StripHeadAndScripts(input)
	if strings.Contains(body, `class="math-inline"`) || strings.Contains(body, `class="math-block"`) {
		return true
	}
	if mathDisplayRe.MatchString(body) {
		return true
	}
	return mathInlineRe.MatchString(body)
}

func appendUnique(dst []string, seen map[string]bool, items ...string) []string {
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		dst = append(dst, item)
	}
	return dst
}

func DetectAssets(input string, rules []ShortcodeDep) AssetDeps {
	deps := AssetDeps{
		HasMath: HasMathMarkup(input),
		HasCode: HasCodeBlock(input),
	}
	seenCSS := make(map[string]bool)
	seenJS := make(map[string]bool)
	seenCDN := make(map[string]bool)

	for _, rule := range rules {
		matched := false
		for _, needle := range rule.Detect {
			if needle != "" && strings.Contains(input, needle) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		deps.MatchedIDs = append(deps.MatchedIDs, rule.ID)
		deps.CSS = appendUnique(deps.CSS, seenCSS, rule.CSS...)
		deps.JS = appendUnique(deps.JS, seenJS, rule.JS...)
		deps.CDN = appendUnique(deps.CDN, seenCDN, rule.CDN...)
	}
	return deps
}

func LoadShortcodeDeps(configPath string) ([]ShortcodeDep, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	var cfg struct {
		ShortcodeDeps []ShortcodeDep `json:"shortcode_deps"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return cfg.ShortcodeDeps, nil
}
