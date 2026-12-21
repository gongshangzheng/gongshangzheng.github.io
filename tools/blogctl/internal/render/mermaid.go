package render

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type Renderer interface {
	Render(ctx context.Context, source string, theme Theme) (string, error)
}

type MMDCConfig struct {
	Binary          string
	ConfigPath      string
	PuppeteerConfig string
	ExtraArgs       []string
}

type MMDCRenderer struct {
	cfg MMDCConfig
}

func NewMMDCRenderer(cfg MMDCConfig) *MMDCRenderer {
	if cfg.Binary == "" {
		cfg.Binary = "mmdc"
	}
	return &MMDCRenderer{cfg: cfg}
}

// DefaultThemeVariables mirrors the light/dark palette defined in assets/js/mermaid-init.js.
func DefaultThemeVariables(theme Theme) map[string]string {
	if theme == ThemeDark {
		return map[string]string{
			"primaryColor":       "#2e2820",
			"primaryTextColor":   "#d8cfc2",
			"primaryBorderColor": "#3d362c",
			"lineColor":          "#8b7355",
			"secondaryColor":     "#352e25",
			"tertiaryColor":      "#3d3020",
			"fontFamily":         "system-ui, sans-serif",
		}
	}
	return map[string]string{
		"primaryColor":       "#f0ece6",
		"primaryTextColor":   "#2c2418",
		"primaryBorderColor": "#d4ccc0",
		"lineColor":          "#8b7355",
		"secondaryColor":     "#e8ddd0",
		"tertiaryColor":      "#f5e6c0",
		"fontFamily":         "system-ui, sans-serif",
	}
}

func (r *MMDCRenderer) Render(ctx context.Context, source string, theme Theme) (string, error) {
	binPath, err := exec.LookPath(r.cfg.Binary)
	if err != nil {
		return "", fmt.Errorf("mermaid renderer binary %q not found: %w", r.cfg.Binary, err)
	}
	tmpDir, err := os.MkdirTemp("", "blogctl-mermaid-*")
	if err != nil {
		return "", fmt.Errorf("create temp dir for mermaid render: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "diagram.mmd")
	outPath := filepath.Join(tmpDir, "diagram.svg")
	if err := os.WriteFile(inPath, []byte(source), 0o600); err != nil {
		return "", fmt.Errorf("write mermaid source: %w", err)
	}

	configPath := r.cfg.ConfigPath
	if configPath == "" {
		configPath = filepath.Join(tmpDir, "mermaid-config.json")
		cfgBytes, err := json.Marshal(map[string]any{
			"startOnLoad":    false,
			"securityLevel":  "loose",
			"theme":          "base",
			"themeVariables": DefaultThemeVariables(theme),
		})
		if err != nil {
			return "", fmt.Errorf("marshal mermaid config: %w", err)
		}
		if err := os.WriteFile(configPath, cfgBytes, 0o600); err != nil {
			return "", fmt.Errorf("write mermaid config: %w", err)
		}
	}

	args := []string{"-i", inPath, "-o", outPath, "-c", configPath, "-b", "transparent"}
	if r.cfg.PuppeteerConfig != "" {
		args = append(args, "-p", r.cfg.PuppeteerConfig)
	}
	args = append(args, r.cfg.ExtraArgs...)

	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, binPath, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg != "" {
			return "", fmt.Errorf("mmdc render failed (%s): %w: %s", theme, err, msg)
		}
		return "", fmt.Errorf("mmdc render failed (%s): %w", theme, err)
	}

	svgBytes, err := os.ReadFile(outPath)
	if err != nil {
		return "", fmt.Errorf("read rendered mermaid svg: %w", err)
	}
	svg := cleanSVG(strings.TrimSpace(string(svgBytes)))
	if svg == "" {
		return "", errors.New("mmdc produced empty svg output")
	}
	return svg, nil
}

type TransformOptions struct {
	Cache    *Cache
	Renderer Renderer
}

type UnrenderedBlock struct {
	Index  int
	Hash   string
	Reason string
}

type TransformResult struct {
	HTML           string
	Total          int
	CacheHits      int
	Rendered       int
	Uncached       []UnrenderedBlock
	ScriptsRemoved int
}

var (
	mermaidBlockRe = regexp.MustCompile(`(?is)<div\s+class="mermaid-wrap"\s*>\s*<pre\s+class="mermaid"[^>]*>([\s\S]*?)</pre>\s*</div>|<pre\s+class="mermaid"[^>]*>([\s\S]*?)</pre>|<div\s+class="mermaid"(?:\s+[^>]*)?>([\s\S]*?)</div>|\{\{<\s*mermaid\s*>\}\}([\s\S]*?)\{\{<\s*/mermaid\s*>\}\}`)
	mermaidScriptRe = regexp.MustCompile(`(?is)\s*<script\b[^>]*\bsrc\s*=\s*["'][^"']*mermaid\.min\.js(?:\?[^"']*)?["'][^>]*>\s*</script\s*>`)
	brTagRe         = regexp.MustCompile(`(?i)<br\s*/?>`)
	importantColorRe = regexp.MustCompile(`(?i)color:\s*rgb\([^)]+\)\s*!important;?`)
	importantBgRe    = regexp.MustCompile(`(?i)background:\s*[^;]+!important;?`)
	foreignDivStyleRe = regexp.MustCompile(`(?is)(<div\b[^>]*\bstyle=")([^"]*!important[^"]*)(")`)
)

func TransformHTML(ctx context.Context, htmlInput string, opts TransformOptions) (TransformResult, error) {
	var res TransformResult
	matches := mermaidBlockRe.FindAllStringSubmatchIndex(htmlInput, -1)
	if len(matches) == 0 {
		stripped, removed := stripMermaidScripts(htmlInput)
		res.HTML = stripped
		res.ScriptsRemoved = removed
		return res, nil
	}

	var b strings.Builder
	b.Grow(len(htmlInput))
	cursor := 0

	for idx, m := range matches {
		b.WriteString(htmlInput[cursor:m[0]])
		rawBlock := htmlInput[m[0]:m[1]]
		rawSource := firstMatchedGroup(htmlInput, m)
		source := decodeMermaidSource(rawSource)
		if strings.TrimSpace(source) == "" {
			b.WriteString(rawBlock)
			cursor = m[1]
			continue
		}

		res.Total++
		hash := HashSource(source)

		dual, hit, err := opts.Cache.Get(hash)
		if err != nil {
			return res, err
		}
		if hit {
			res.CacheHits++
			b.WriteString(wrapDualSVG(hash, dual))
			cursor = m[1]
			continue
		}

		if opts.Renderer == nil {
			res.Uncached = append(res.Uncached, UnrenderedBlock{
				Index:  idx,
				Hash:   hash,
				Reason: "cache miss and no renderer configured",
			})
			b.WriteString(rawBlock)
			cursor = m[1]
			continue
		}

		lightSVG, err := opts.Renderer.Render(ctx, source, ThemeLight)
		if err != nil {
			return res, fmt.Errorf("render mermaid block %d (%s) light: %w", idx, hash[:12], err)
		}
		darkSVG, err := opts.Renderer.Render(ctx, source, ThemeDark)
		if err != nil {
			return res, fmt.Errorf("render mermaid block %d (%s) dark: %w", idx, hash[:12], err)
		}
		dual = DualSVG{
			Light: cleanSVG(lightSVG),
			Dark:  cleanSVG(darkSVG),
		}
		if opts.Cache != nil {
			if err := opts.Cache.Put(hash, dual); err != nil {
				return res, err
			}
		}
		res.Rendered++
		b.WriteString(wrapDualSVG(hash, dual))
		cursor = m[1]
	}
	b.WriteString(htmlInput[cursor:])

	stripped, removed := stripMermaidScripts(b.String())
	res.HTML = stripped
	res.ScriptsRemoved = removed
	return res, nil
}

func firstMatchedGroup(s string, m []int) string {
	for i := 2; i+1 < len(m); i += 2 {
		if m[i] >= 0 && m[i+1] >= 0 {
			return s[m[i]:m[i+1]]
		}
	}
	return ""
}

func decodeMermaidSource(raw string) string {
	withNewlines := brTagRe.ReplaceAllString(raw, "\n")
	return strings.TrimSpace(html.UnescapeString(withNewlines))
}

func stripMermaidScripts(s string) (string, int) {
	count := 0
	out := mermaidScriptRe.ReplaceAllStringFunc(s, func(_ string) string {
		count++
		return ""
	})
	return out, count
}

func cleanSVG(svg string) string {
	return foreignDivStyleRe.ReplaceAllStringFunc(svg, func(match string) string {
		sub := foreignDivStyleRe.FindStringSubmatch(match)
		if len(sub) != 4 {
			return match
		}
		s := importantColorRe.ReplaceAllString(sub[2], "")
		s = importantBgRe.ReplaceAllString(s, "")
		s = strings.Trim(s, "; ")
		parts := strings.Split(s, ";")
		cleaned := make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				cleaned = append(cleaned, trimmed)
			}
		}
		if len(cleaned) == 0 {
			return ""
		}
		return sub[1] + strings.Join(cleaned, "; ") + sub[3]
	})
}

func wrapDualSVG(hash string, dual DualSVG) string {
	return fmt.Sprintf(
		`<div class="mermaid-dual" data-mermaid-hash="%s"><div class="mermaid-d">%s</div><div class="mermaid-d mermaid-d--dark">%s</div></div>`,
		hash,
		dual.Light,
		dual.Dark,
	)
}
