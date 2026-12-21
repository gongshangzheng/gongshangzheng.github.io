package lint

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	mathJaxMarker = "mathjax@3/es5/tex-svg"
	prismMarker   = "prismjs@1.29.0"
	perfKB        = 1024
)

type Budgets struct {
	PageGzipBytes       int      `json:"page_gzip_bytes"`
	IndexGzipBytes      int      `json:"index_gzip_bytes"`
	ChromeGzipBytes     int      `json:"chrome_gzip_bytes"`
	SingleImageBytes    int64    `json:"single_image_bytes"`
	TotalPublicBytes    int64    `json:"total_public_bytes"`
	MaxHeavyPages       int      `json:"max_heavy_pages"`
	Band                float64  `json:"band"`
	ThirdPartyAllowlist []string `json:"third_party_allowlist"`
}

func DefaultBudgets() Budgets {
	return Budgets{
		PageGzipBytes:    40 * 1024,
		IndexGzipBytes:   15 * 1024,
		ChromeGzipBytes:  12 * 1024,
		SingleImageBytes: 2 * 1024 * 1024,
		TotalPublicBytes: 1024 * 1024 * 1024,
		MaxHeavyPages:    60,
		Band:             0.02,
		ThirdPartyAllowlist: []string{
			"cdn.jsdelivr.net",
			"player.bilibili.com",
			"www.youtube.com",
			"docs.google.com",
			"viewer.diagrams.net",
			"upload.wikimedia.org",
			"fonts.googleapis.com",
			"fonts.gstatic.com",
		},
	}
}

type ImgStats struct {
	Count              int      `json:"count"`
	WithLazy           int      `json:"with_lazy"`
	WithWidthHeight    int      `json:"with_width_height"`
	WithSrcset         int      `json:"with_srcset"`
	MissingDims        []string `json:"missing_dims"`
	Unmeasurable       []string `json:"unmeasurable"`
	LargeWithoutSrcset []string `json:"large_without_srcset"`
}

type PagePerfMetrics struct {
	Path                string   `json:"path"`
	Tier                string   `json:"tier"`
	Bytes               int      `json:"bytes"`
	GzipBytes           int      `json:"gzip_bytes"`
	ExternalDomains     []string `json:"external_domains"`
	HasDataTree         bool     `json:"has_data_tree"`
	HasCategoryTreeJSON bool     `json:"has_category_tree_json"`
	HasMathJax          bool     `json:"has_mathjax"`
	HasMathMarkup       bool     `json:"has_math_markup"`
	HasPrism            bool     `json:"has_prism"`
	HasCodeBlock        bool     `json:"has_code_block"`
	HasCategoryBrowser  bool     `json:"has_category_browser"`
	ContentGzipBytes    *int     `json:"content_gzip_bytes"`
	ChromeGzipBytes     *int     `json:"chrome_gzip_bytes"`
	Imgs                ImgStats `json:"imgs"`
}

type ImageFileMetric struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

type CategoryTreeMetric struct {
	Bytes     int64 `json:"bytes"`
	GzipBytes int   `json:"gzip_bytes"`
}

type PerfMetrics struct {
	PublicExists bool                `json:"public_exists"`
	TotalBytes   int64               `json:"total_bytes"`
	TotalFiles   int                 `json:"total_files"`
	Pages        []PagePerfMetrics   `json:"pages"`
	Images       []ImageFileMetric   `json:"images"`
	CategoryTree *CategoryTreeMetric `json:"category_tree"`
	ThirdParty   map[string]int      `json:"third_party"`
}

var (
	chromeStartRe      = regexp.MustCompile(`<div class="(?:wrap|main-content)"`)
	srcHTTPAttrRe      = regexp.MustCompile(`\bsrc="(https?://[^"]+)"`)
	dataSrcHTTPAttrRe  = regexp.MustCompile(`\bdata-src="(https?://[^"]+)"`)
	linkHrefHTTPAttrRe = regexp.MustCompile(`<link\b[^>]*\bhref="(https?://[^"]+)"[^>]*>`)
	srcsetAttrRe       = regexp.MustCompile(`(?i)\bsrcset="([^"]*)"`)
	imgTagRe           = regexp.MustCompile(`(?i)<img\b[^>]*>`)
	loadingLazyAttrRe  = regexp.MustCompile(`(?i)loading="lazy"`)
	imgSrcAttrAnyRe    = regexp.MustCompile(`(?i)\bsrc="([^"]*)"`)
	widthNumAttrRe     = regexp.MustCompile(`(?i)\bwidth="(\d+)"`)
	heightNumAttrRe    = regexp.MustCompile(`(?i)\bheight="(\d+)"`)
	svgAssetURLRe      = regexp.MustCompile(`(?i)\.svg(?:$|[?#])`)
	imageFileExtRe     = regexp.MustCompile(`(?i)\.(webp|png|jpe?g|gif|avif|svg)$`)
	codeBlockMarkupRe  = regexp.MustCompile(`(?i)<pre[^>]*>\s*<code[^>]*(?:class="[^"]*language-|language-)`)
	stripHeadRe        = regexp.MustCompile(`(?is)<head>.*?</head>`)
	stripScriptRe      = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	stripStyleRe       = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	mathInlineRe       = regexp.MustCompile(`\$[^$\s][^$\n]{0,300}?\$`)
	cssBlockRe         = regexp.MustCompile(`([^{}]+)\{([^}]*)\}`)
	cssCommentRe       = regexp.MustCompile(`(?s)/\*.*?\*/`)
	cssHeightAutoRe    = regexp.MustCompile(`(?i)height:\s*auto`)
)

func gzipSize(data []byte) (int, error) {
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, 6)
	if err != nil {
		return 0, err
	}
	if _, err := w.Write(data); err != nil {
		_ = w.Close()
		return 0, err
	}
	if err := w.Close(); err != nil {
		return 0, err
	}
	return buf.Len(), nil
}

func hasCodeBlock(html string) bool {
	return codeBlockMarkupRe.MatchString(html)
}

func hasBoundedPair(s, open, close string, maxLen int) bool {
	offset := 0
	for {
		start := strings.Index(s[offset:], open)
		if start < 0 {
			return false
		}
		innerStart := offset + start + len(open)
		end := strings.Index(s[innerStart:], close)
		if end < 0 {
			return false
		}
		if end >= 1 && end <= maxLen {
			return true
		}
		offset = innerStart
	}
}

func hasMathMarkup(html string) bool {
	body := stripHeadRe.ReplaceAllString(html, "")
	body = stripScriptRe.ReplaceAllString(body, "")
	body = stripStyleRe.ReplaceAllString(body, "")
	if hasBoundedPair(body, "$$", "$$", 4000) ||
		hasBoundedPair(body, `\(`, `\)`, 2000) ||
		hasBoundedPair(body, `\[`, `\]`, 4000) {
		return true
	}
	return mathInlineRe.MatchString(body)
}

func extractExternalDomains(html string) []string {
	seen := make(map[string]bool)
	add := func(rawURL string) {
		u, err := url.Parse(rawURL)
		if err != nil || u.Host == "" {
			return
		}
		seen[u.Host] = true
	}
	for _, m := range srcHTTPAttrRe.FindAllStringSubmatch(html, -1) {
		add(m[1])
	}
	for _, m := range dataSrcHTTPAttrRe.FindAllStringSubmatch(html, -1) {
		add(m[1])
	}
	for _, m := range linkHrefHTTPAttrRe.FindAllStringSubmatch(html, -1) {
		add(m[1])
	}
	for _, m := range srcsetAttrRe.FindAllStringSubmatch(html, -1) {
		for _, part := range strings.Split(m[1], ",") {
			fields := strings.Fields(part)
			if len(fields) > 0 && (strings.HasPrefix(fields[0], "http://") || strings.HasPrefix(fields[0], "https://")) {
				add(fields[0])
			}
		}
	}
	domains := make([]string, 0, len(seen))
	for d := range seen {
		domains = append(domains, d)
	}
	sort.Strings(domains)
	return domains
}

func analyzeImgTags(html, publicDir string) ImgStats {
	var stats ImgStats
	for _, tag := range imgTagRe.FindAllString(html, -1) {
		stats.Count++
		if loadingLazyAttrRe.MatchString(tag) {
			stats.WithLazy++
		}
		src := "(no src)"
		if m := imgSrcAttrAnyRe.FindStringSubmatch(tag); m != nil {
			src = m[1]
		}
		wMatch := widthNumAttrRe.FindStringSubmatch(tag)
		hMatch := heightNumAttrRe.FindStringSubmatch(tag)
		if wMatch != nil && hMatch != nil {
			stats.WithWidthHeight++
		} else {
			isLocal := strings.HasPrefix(src, "media/") || strings.HasPrefix(src, "./media/")
			localPath := filepath.Join(publicDir, filepath.FromSlash(strings.TrimPrefix(src, "./")))
			if !isLocal {
				stats.Unmeasurable = append(stats.Unmeasurable, src)
			} else if _, err := os.Stat(localPath); err != nil {
				stats.Unmeasurable = append(stats.Unmeasurable, src)
			} else {
				stats.MissingDims = append(stats.MissingDims, src)
			}
		}
		srcsetMatch := srcsetAttrRe.FindStringSubmatch(tag)
		if srcsetMatch != nil {
			stats.WithSrcset++
		}
		if wMatch != nil && !svgAssetURLRe.MatchString(src) {
			if w, err := strconv.Atoi(wMatch[1]); err == nil && w > 1600 {
				candidates := 0
				if srcsetMatch != nil {
					for _, part := range strings.Split(srcsetMatch[1], ",") {
						if strings.TrimSpace(part) != "" {
							candidates++
						}
					}
				}
				if candidates < 2 {
					stats.LargeWithoutSrcset = append(stats.LargeWithoutSrcset, fmt.Sprintf("%s (%d candidates)", src, candidates))
				}
			}
		}
	}
	return stats
}

func splitChrome(html string) (content, chrome string, ok bool) {
	loc := chromeStartRe.FindStringIndex(html)
	if loc == nil {
		return "", "", false
	}
	end := strings.Index(html, `<footer class="site-footer">`)
	if end < 0 || end <= loc[0] {
		return "", "", false
	}
	return html[loc[0]:end], html[:loc[0]] + html[end:], true
}

func ReadHeavyPages(heavyPagesFile string) ([]string, error) {
	data, err := os.ReadFile(heavyPagesFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read heavy pages file %s: %w", heavyPagesFile, err)
	}
	var pages []string
	for _, line := range strings.Split(string(data), "\n") {
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = line[:idx]
		}
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			pages = append(pages, trimmed)
		}
	}
	return pages, nil
}

func CollectPerfMetrics(publicDir string) (PerfMetrics, error) {
	metrics := PerfMetrics{
		ThirdParty: make(map[string]int),
	}
	if _, err := os.Stat(filepath.Join(publicDir, "index.html")); err != nil {
		return metrics, nil
	}
	treePath := filepath.Join(publicDir, "assets", "data", "category-tree.json")
	if _, err := os.Stat(treePath); err != nil {
		return metrics, nil
	}
	metrics.PublicExists = true

	treeData, err := os.ReadFile(treePath)
	if err != nil {
		return PerfMetrics{}, fmt.Errorf("read category-tree.json: %w", err)
	}
	treeGz, err := gzipSize(treeData)
	if err != nil {
		return PerfMetrics{}, fmt.Errorf("gzip category-tree.json: %w", err)
	}
	metrics.CategoryTree = &CategoryTreeMetric{Bytes: int64(len(treeData)), GzipBytes: treeGz}

	err = filepath.WalkDir(publicDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		metrics.TotalFiles++
		metrics.TotalBytes += info.Size()

		relPath, err := filepath.Rel(publicDir, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(relPath)

		if imageFileExtRe.MatchString(relSlash) {
			metrics.Images = append(metrics.Images, ImageFileMetric{Path: relSlash, Bytes: info.Size()})
		}
		if !strings.HasSuffix(relSlash, ".html") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		gz, err := gzipSize(data)
		if err != nil {
			return err
		}
		html := string(data)
		domains := extractExternalDomains(html)
		for _, dom := range domains {
			metrics.ThirdParty[dom]++
		}
		tier := "page"
		if relSlash == "index.html" {
			tier = "index"
		}
		var contentGz, chromeGz *int
		if content, chrome, ok := splitChrome(html); ok {
			cg, err := gzipSize([]byte(content))
			if err != nil {
				return err
			}
			chg, err := gzipSize([]byte(chrome))
			if err != nil {
				return err
			}
			contentGz = &cg
			chromeGz = &chg
		}
		metrics.Pages = append(metrics.Pages, PagePerfMetrics{
			Path:                relSlash,
			Tier:                tier,
			Bytes:               len(data),
			GzipBytes:           gz,
			ExternalDomains:     domains,
			HasDataTree:         strings.Contains(html, "data-tree="),
			HasCategoryTreeJSON: strings.Contains(html, "category-tree.json"),
			HasMathJax:          strings.Contains(html, mathJaxMarker),
			HasMathMarkup:       hasMathMarkup(html),
			HasPrism:            strings.Contains(html, prismMarker),
			HasCodeBlock:        hasCodeBlock(html),
			HasCategoryBrowser:  strings.Contains(html, `id="category-nav"`),
			ContentGzipBytes:    contentGz,
			ChromeGzipBytes:     chromeGz,
			Imgs:                analyzeImgTags(html, publicDir),
		})
		return nil
	})
	if err != nil {
		return PerfMetrics{}, fmt.Errorf("walk public dir %s: %w", publicDir, err)
	}

	sort.Slice(metrics.Pages, func(i, j int) bool {
		return metrics.Pages[i].GzipBytes > metrics.Pages[j].GzipBytes
	})
	sort.Slice(metrics.Images, func(i, j int) bool {
		return metrics.Images[i].Bytes > metrics.Images[j].Bytes
	})
	return metrics, nil
}

func imgRuleAllowsAutoHeight(css string) bool {
	stripped := cssCommentRe.ReplaceAllString(css, "")
	for _, m := range cssBlockRe.FindAllStringSubmatch(stripped, -1) {
		for _, sel := range strings.Split(m[1], ",") {
			if strings.EqualFold(strings.TrimSpace(sel), "img") && cssHeightAutoRe.MatchString(m[2]) {
				return true
			}
		}
	}
	return false
}

func fmtBytes(n int64) string {
	switch {
	case n < perfKB:
		return fmt.Sprintf("%d B", n)
	case n < perfKB*perfKB:
		return fmt.Sprintf("%.1f KB", float64(n)/perfKB)
	case n < perfKB*perfKB*perfKB:
		return fmt.Sprintf("%.1f MB", float64(n)/(perfKB*perfKB))
	default:
		return fmt.Sprintf("%.2f GB", float64(n)/(perfKB*perfKB*perfKB))
	}
}

func CheckPerfMetrics(metrics PerfMetrics, budgets Budgets, heavyPages []string, cssContent string) []Finding {
	if !metrics.PublicExists {
		return []Finding{{
			Severity: SeverityWarning,
			Rule:     "perf-skipped-unbuilt",
			Path:     "public/",
			Message:  "public/ is missing or incomplete; skipping performance budget checks",
		}}
	}

	var findings []Finding
	unmeasured := 0
	for _, p := range metrics.Pages {
		if p.ChromeGzipBytes == nil {
			unmeasured++
			if p.GzipBytes > budgets.PageGzipBytes {
				findings = append(findings, Finding{
					Severity: SeverityError,
					Rule:     "perf-page-unsplit-budget",
					Path:     p.Path,
					Message:  fmt.Sprintf("page without site chrome exceeds %s: %s", fmtBytes(int64(budgets.PageGzipBytes)), fmtBytes(int64(p.GzipBytes))),
				})
			}
			continue
		}
		if *p.ChromeGzipBytes > budgets.ChromeGzipBytes {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-chrome-budget",
				Path:     p.Path,
				Message:  fmt.Sprintf("chrome gzip %s exceeds budget %s", fmtBytes(int64(*p.ChromeGzipBytes)), fmtBytes(int64(budgets.ChromeGzipBytes))),
			})
		}
	}
	if unmeasured > 0 {
		findings = append(findings, Finding{
			Severity: SeverityWarning,
			Rule:     "perf-page-unsplit-warn",
			Path:     "public/",
			Message:  fmt.Sprintf("%d page(s) lack site chrome markers and were checked against whole-page budget", unmeasured),
		})
	}

	heavySet := make(map[string]bool, len(heavyPages))
	for _, hp := range heavyPages {
		heavySet[hp] = true
	}
	if len(heavyPages) > budgets.MaxHeavyPages {
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "perf-heavy-list-limit",
			Path:     "data/perf-heavy-pages.txt",
			Message:  fmt.Sprintf("heavy pages exemption list has %d entries > max %d", len(heavyPages), budgets.MaxHeavyPages),
		})
	}

	pageExists := make(map[string]bool, len(metrics.Pages))
	ratchetFloor := float64(budgets.PageGzipBytes) * (1 - budgets.Band)
	for _, p := range metrics.Pages {
		pageExists[p.Path] = true
		budget := budgets.PageGzipBytes
		if p.Tier == "index" {
			budget = budgets.IndexGzipBytes
		}
		exempt := heavySet[p.Path]
		if !exempt && p.GzipBytes > budget {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-page-budget",
				Path:     p.Path,
				Message:  fmt.Sprintf("page gzip %s exceeds budget %s", fmtBytes(int64(p.GzipBytes)), fmtBytes(int64(budget))),
			})
		}
		if exempt && p.Tier != "index" && float64(p.GzipBytes) < ratchetFloor {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-heavy-ratchet-passed",
				Path:     p.Path,
				Message:  fmt.Sprintf("exempt page gzip %s is below ratchet floor %s (remove from data/perf-heavy-pages.txt)", fmtBytes(int64(p.GzipBytes)), fmtBytes(int64(ratchetFloor))),
			})
		}
	}
	for _, hp := range heavyPages {
		if !pageExists[hp] {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-heavy-missing",
				Path:     hp,
				Message:  "heavy pages exemption points to missing page",
			})
		}
	}

	allow := make(map[string]bool, len(budgets.ThirdPartyAllowlist))
	for _, d := range budgets.ThirdPartyAllowlist {
		allow[d] = true
	}
	domains := make([]string, 0, len(metrics.ThirdParty))
	for d := range metrics.ThirdParty {
		domains = append(domains, d)
	}
	sort.Strings(domains)
	for _, d := range domains {
		if !allow[d] {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-third-party-domain",
				Path:     d,
				Message:  fmt.Sprintf("third-party domain %s is not allowlisted (%d page(s))", d, metrics.ThirdParty[d]),
			})
		}
	}

	hasCategoryBrowser := false
	pagesWithDims := 0
	for _, p := range metrics.Pages {
		if p.HasDataTree {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-inline-data-tree",
				Path:     p.Path,
				Message:  "page inlines category tree via data-tree=",
			})
		}
		if p.HasCategoryBrowser {
			hasCategoryBrowser = true
			if !p.HasCategoryTreeJSON {
				findings = append(findings, Finding{
					Severity: SeverityError,
					Rule:     "perf-missing-category-tree-ref",
					Path:     p.Path,
					Message:  "page has category browser without referencing category-tree.json",
				})
			}
		}
		if p.HasPrism && !p.HasCodeBlock {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-unneeded-prism",
				Path:     p.Path,
				Message:  "page loads Prism without any code block",
			})
		}
		if p.HasMathJax && !p.HasMathMarkup {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-unneeded-mathjax",
				Path:     p.Path,
				Message:  "page loads MathJax without any math markup",
			})
		}
		for _, src := range p.Imgs.MissingDims {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-img-missing-dims",
				Path:     p.Path,
				Message:  fmt.Sprintf("img missing width/height: %s", src),
			})
		}
		for _, src := range p.Imgs.Unmeasurable {
			findings = append(findings, Finding{
				Severity: SeverityWarning,
				Rule:     "perf-img-unmeasurable",
				Path:     p.Path,
				Message:  fmt.Sprintf("img targets external or missing file without dimensions: %s", src),
			})
		}
		for _, entry := range p.Imgs.LargeWithoutSrcset {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-img-large-no-srcset",
				Path:     p.Path,
				Message:  fmt.Sprintf(">1600px img lacks multi-candidate srcset: %s", entry),
			})
		}
		if p.Imgs.WithWidthHeight > 0 {
			pagesWithDims++
		}
	}
	if hasCategoryBrowser && metrics.CategoryTree == nil {
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "perf-missing-category-tree-json",
			Path:     "assets/data/category-tree.json",
			Message:  "missing shared category-tree.json",
		})
	}
	if pagesWithDims > 0 && !imgRuleAllowsAutoHeight(cssContent) {
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "perf-css-img-height-auto",
			Path:     "assets/css/hugo-theme.css",
			Message:  fmt.Sprintf("theme CSS lacks img { height: auto } while %d page(s) declare width/height", pagesWithDims),
		})
	}

	for _, img := range metrics.Images {
		if img.Bytes > budgets.SingleImageBytes {
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "perf-single-image-budget",
				Path:     img.Path,
				Message:  fmt.Sprintf("image size %s exceeds budget %s", fmtBytes(img.Bytes), fmtBytes(budgets.SingleImageBytes)),
			})
		}
	}
	if metrics.TotalBytes > budgets.TotalPublicBytes {
		findings = append(findings, Finding{
			Severity: SeverityError,
			Rule:     "perf-total-public-budget",
			Path:     "public/",
			Message:  fmt.Sprintf("total public size %s exceeds budget %s", fmtBytes(metrics.TotalBytes), fmtBytes(budgets.TotalPublicBytes)),
		})
	}

	return findings
}

func CheckPerfBudget(publicDir, heavyPagesFile string, budgets Budgets) ([]Finding, PerfMetrics, error) {
	metrics, err := CollectPerfMetrics(publicDir)
	if err != nil {
		return nil, PerfMetrics{}, err
	}
	heavyPages, err := ReadHeavyPages(heavyPagesFile)
	if err != nil {
		return nil, PerfMetrics{}, err
	}
	cssBytes, err := os.ReadFile(filepath.Join(publicDir, "assets", "css", "hugo-theme.css"))
	if err != nil && !os.IsNotExist(err) {
		return nil, PerfMetrics{}, fmt.Errorf("read hugo-theme.css: %w", err)
	}
	return CheckPerfMetrics(metrics, budgets, heavyPages, string(cssBytes)), metrics, nil
}
