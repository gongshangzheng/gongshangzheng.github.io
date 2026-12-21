package build

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gongshangzheng.github.io/tools/blogctl/internal/config"
	"gongshangzheng.github.io/tools/blogctl/internal/cache"
	"gongshangzheng.github.io/tools/blogctl/internal/frontmatter"
	"gongshangzheng.github.io/tools/blogctl/internal/render"
	"gongshangzheng.github.io/tools/blogctl/internal/syntax"
	"gongshangzheng.github.io/tools/blogctl/internal/taxonomy"
)

type Post struct {
	File          string
	SourcePath    string
	Slug          string
	URL           string
	Title         string
	Description   string
	Tags          []string
	CategoryPath  []string
	CategoryPaths [][]string
	SubID         *int
	Aliases       []string
	Pin           bool
	CreatedAt     string
	UpdatedAt     string
}

type templateSet struct {
	Base   string
	Header string
	Footer string
}

type articleBuildOptions struct {
	Files           []string
	TotalFiles      int
	AllPosts        []Post
	PostsBySource   map[string]Post
	Taxonomy        *taxonomy.Resolver
	CategoryTreeSrc string
	RawByFile       map[string]string
	ForceArticle    bool
	OnOutputPath    func(file string) string
	OnBuilt         func(file, outRel string)
}

var (
	includeRe      = regexp.MustCompile(`<!-- INCLUDE (\w+) -->`)
	mdMathRe       = regexp.MustCompile(`(?s)\\\[.+?\\\]|\\\(.+?\\\)`)
	mdCodeSpanRe   = regexp.MustCompile("(?s)```.*?```|`[^`\n]+`")
	chClassRe      = regexp.MustCompile(`<div class="ch fade-in"`)
	chOpenRe       = regexp.MustCompile(`<div class="ch"`)
	fullDocRe      = regexp.MustCompile(`(?i)<!DOCTYPE\s*html`)
	htmlRootRe     = regexp.MustCompile(`(?i)<html[\s>]`)
	htmlCloseRe    = regexp.MustCompile(`(?i)</html>\s*$`)
	headEndRe      = regexp.MustCompile(`</head>\r?\n`)
	firstWrapDivRe = regexp.MustCompile(`(?i)<div class="wrap">`)
	stripHTMLTagRe = regexp.MustCompile(`<[^>]+>`)
	arxivURLRe     = regexp.MustCompile(`arxiv\.org/(?:abs|pdf)/([0-9.]+)`)
	githubURLRe    = regexp.MustCompile(`github\.com/([^/]+/[^/]+)`)
)

func loadTemplates(dir string) (templateSet, error) {
	base, err := os.ReadFile(filepath.Join(dir, "_base.html"))
	if err != nil {
		return templateSet{}, fmt.Errorf("read _base.html: %w", err)
	}
	header, err := os.ReadFile(filepath.Join(dir, "_header.html"))
	if err != nil {
		return templateSet{}, fmt.Errorf("read _header.html: %w", err)
	}
	footer, err := os.ReadFile(filepath.Join(dir, "_footer.html"))
	if err != nil {
		return templateSet{}, fmt.Errorf("read _footer.html: %w", err)
	}
	return templateSet{
		Base:   string(base),
		Header: string(header),
		Footer: string(footer),
	}, nil
}

func (b *builder) baseContext(overrides map[string]any) map[string]any {
	baseURL := b.cfg.Site.BaseURL
	if baseURL == "" {
		baseURL = "/"
	}
	nav := make([]map[string]any, len(b.cfg.Nav))
	for i, item := range b.cfg.Nav {
		nav[i] = map[string]any{
			"name": item.Name,
			"link": item.Link,
		}
	}
	ctx := map[string]any{
		"title":       b.cfg.Site.Title,
		"site_title":  b.cfg.Site.Title,
		"description": b.cfg.Site.Description,
		"author":      b.cfg.Site.Author,
		"url":         b.cfg.Site.URL,
		"base_url":    baseURL,
		"PAGE_STYLE":  "",
		"nav":         nav,
		"year":        time.Now().Year(),
	}
	for k, v := range overrides {
		ctx[k] = v
	}
	return ctx
}

func (b *builder) assemblePage(contentHTML string, ctx map[string]any) string {
	page := includeRe.ReplaceAllStringFunc(b.tmpls.Base, func(match string) string {
		m := includeRe.FindStringSubmatch(match)
		if m[1] == "footer" {
			return b.tmpls.Footer
		}
		return match
	})
	renderedHeader := frontmatter.Render(b.tmpls.Header, ctx)
	page = strings.Replace(page, "<!-- INJECT header -->", renderedHeader, 1)
	page = strings.Replace(page, "<!-- INJECT content -->", contentHTML, 1)
	return frontmatter.Render(page, ctx)
}

func isEnabledFlag(val any) bool {
	if val == nil {
		return false
	}
	if b, ok := val.(bool); ok {
		return b
	}
	return strings.EqualFold(strings.TrimSpace(fmt.Sprint(val)), "true")
}

func (b *builder) collectPosts(rawByFile map[string]string, pageHashes map[string]string, mediaRefSet map[string]bool, pendingMeta map[string]pageCacheEntry) ([]Post, []string, error) {
	files := walkDirSorted(b.paths.Pages)
	type rawRecord struct {
		file          string
		sourcePath    string
		title         string
		description   string
		tags          []string
		categoryPath  []string
		categoryPaths [][]string
		subID         *int
		aliases       []string
		pin           bool
		createdAt     string
		updatedAt     string
		size          int64
		modTimeNano   int64
		sourceHash    string
		mediaRefs     []string
	}
	var records []rawRecord

	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file))
		if ext != ".md" && ext != ".html" {
			continue
		}
		info, statErr := os.Stat(file)
		var size, modNano int64
		if statErr == nil {
			size = info.Size()
			modNano = info.ModTime().UnixNano()
		}

		var prev pageCacheEntry
		hasPrev, _ := b.cache.GetPage(file, &prev)
		if !b.opts.Full && hasPrev && statErr == nil && prev.Size == size && prev.ModTimeNano == modNano && prev.SourceHash != "" {
			pageHashes[file] = prev.SourceHash
			for _, ref := range prev.MediaRefs {
				mediaRefSet[ref] = true
			}
			if prev.Skipped || prev.Excluded || prev.Meta == nil {
				continue
			}
			m := prev.Meta
			records = append(records, rawRecord{
				file:          file,
				sourcePath:    m.SourcePath,
				title:         m.Title,
				description:   m.Description,
				tags:          m.Tags,
				categoryPath:  m.CategoryPath,
				categoryPaths: m.CategoryPaths,
				subID:         m.SubID,
				aliases:       m.Aliases,
				pin:           m.Pin,
				createdAt:     m.CreatedAt,
				updatedAt:     m.UpdatedAt,
				size:          size,
				modTimeNano:   modNano,
				sourceHash:    prev.SourceHash,
				mediaRefs:     prev.MediaRefs,
			})
			continue
		}

		data, err := os.ReadFile(file)
		if err != nil {
			return nil, nil, fmt.Errorf("read %q: %w", file, err)
		}
		raw := string(data)
		rawByFile[file] = raw
		hash := cache.SHA1(raw)
		pageHashes[file] = hash

		var fileMedia []string
		if strings.Contains(raw, "media/") {
			seen := make(map[string]bool)
			for _, m := range mediaRefRe.FindAllString(raw, -1) {
				r := strings.TrimRight(m, `.,;:)`)
				if !seen[r] {
					seen[r] = true
					fileMedia = append(fileMedia, r)
					mediaRefSet[r] = true
				}
			}
		}

		base := filepath.Base(file)
		if strings.HasPrefix(base, "index.") || strings.HasPrefix(base, "about.") {
			pendingMeta[file] = pageCacheEntry{
				SourceHash:  hash,
				Output:      prev.Output,
				Size:        size,
				ModTimeNano: modNano,
				Skipped:     true,
				MediaRefs:   fileMedia,
			}
			continue
		}
		fm := frontmatter.Parse(raw).Data
		if isEnabledFlag(fm["excluded"]) {
			pendingMeta[file] = pageCacheEntry{
				SourceHash:  hash,
				Output:      prev.Output,
				Size:        size,
				ModTimeNano: modNano,
				Excluded:    true,
				MediaRefs:   fileMedia,
			}
			continue
		}

		aliases := frontmatter.ParseListField(fm["aliases"])
		catPaths := taxonomy.ExtractCategoryPaths(aliases)
		var catPath []string
		if len(catPaths) > 0 {
			catPath = catPaths[0]
		}
		title := frontmatter.StringField(fm, "title")
		if title == "" {
			title = strings.TrimSuffix(base, ext)
		}
		var subID *int
		if n, ok := frontmatter.IntField(fm, "sub_id"); ok {
			v := n
			subID = &v
		}
		rec := rawRecord{
			file:          file,
			sourcePath:    relSlash(b.paths.Root, file),
			title:         title,
			description:   frontmatter.StringField(fm, "description"),
			tags:          frontmatter.ParseListField(fm["tags"]),
			categoryPath:  catPath,
			categoryPaths: catPaths,
			subID:         subID,
			aliases:       aliases,
			pin:           isEnabledFlag(fm["pin"]),
			createdAt:     frontmatter.StringField(fm, "created_at"),
			updatedAt:     frontmatter.StringField(fm, "updated_at"),
			size:          size,
			modTimeNano:   modNano,
			sourceHash:    hash,
			mediaRefs:     fileMedia,
		}
		records = append(records, rec)
		meta := Post{
			SourcePath:    rec.sourcePath,
			Title:         rec.title,
			Description:   rec.description,
			Tags:          rec.tags,
			CategoryPath:  rec.categoryPath,
			CategoryPaths: rec.categoryPaths,
			SubID:         rec.subID,
			Aliases:       rec.aliases,
			Pin:           rec.pin,
			CreatedAt:     rec.createdAt,
			UpdatedAt:     rec.updatedAt,
		}
		pendingMeta[file] = pageCacheEntry{
			SourceHash:  hash,
			Output:      prev.Output,
			Size:        size,
			ModTimeNano: modNano,
			MediaRefs:   fileMedia,
			Meta:        &meta,
		}
	}

	slugInputs := make([]taxonomy.ArticleRecord, len(records))
	for i, r := range records {
		slugInputs[i] = taxonomy.ArticleRecord{
			SourcePath: r.sourcePath,
			Title:      r.title,
		}
	}
	articleReg, err := taxonomy.EnsureArticleSlugs(
		filepath.Join(b.paths.Root, "data", "article-slugs.json"),
		filepath.Join(b.paths.Root, "data", "category-names.json"),
		slugInputs,
	)
	if err != nil {
		return nil, nil, err
	}

	posts := make([]Post, len(records))
	for i, r := range records {
		slug := taxonomy.GetArticleSlug(articleReg, r.sourcePath)
		posts[i] = Post{
			File:          r.file,
			SourcePath:    r.sourcePath,
			Slug:          slug,
			URL:           "./" + slug + ".html",
			Title:         r.title,
			Description:   r.description,
			Tags:          r.tags,
			CategoryPath:  r.categoryPath,
			CategoryPaths: r.categoryPaths,
			SubID:         r.subID,
			Aliases:       r.aliases,
			Pin:           r.pin,
			CreatedAt:     r.createdAt,
			UpdatedAt:     r.updatedAt,
		}
	}
	sort.SliceStable(posts, func(i, j int) bool {
		return posts[i].CreatedAt > posts[j].CreatedAt
	})
	return posts, files, nil
}

func (b *builder) buildArticles(opts articleBuildOptions) (Stats, error) {
	postMap := make(map[string]string, len(opts.AllPosts))
	for _, p := range opts.AllPosts {
		if p.Title != "" {
			postMap[p.Title] = p.Slug
		}
	}

	shortcodeDeps := make([]syntax.ShortcodeDep, len(b.cfg.ShortcodeDeps))
	for i, d := range b.cfg.ShortcodeDeps {
		shortcodeDeps[i] = syntax.ShortcodeDep{
			ID:     d.ID,
			Detect: d.Detect,
			CSS:    d.CSS,
			JS:     d.JS,
			CDN:    d.CDN,
		}
	}

	built := 0
	for _, file := range opts.Files {
		ext := strings.ToLower(filepath.Ext(file))
		if ext != ".md" && ext != ".html" {
			continue
		}
		raw, ok := opts.RawByFile[file]
		if !ok {
			data, err := os.ReadFile(file)
			if err != nil {
				return Stats{}, fmt.Errorf("read page %q: %w", file, err)
			}
			raw = string(data)
		}
		parsed := frontmatter.Parse(raw)
		fm := parsed.Data
		bodyContent := parsed.Content

		var bodyHTML string
		if ext == ".md" {
			withDirectives := syntax.ProcessDirectives(bodyContent)
			masked, mathSaved := maskMarkdownMath(withDirectives)
			rendered, err := syntax.RenderMarkdown(masked)
			if err != nil {
				return Stats{}, fmt.Errorf("render markdown %q: %w", file, err)
			}
			bodyHTML = unmaskMarkdownMath(rendered, mathSaved)
		} else {
			bodyHTML = syntax.ProcessDirectives(bodyContent)
		}

		sourcePath := relSlash(b.paths.Root, file)
		outSlug := strings.TrimSuffix(filepath.Base(file), ext)
		if p, exists := opts.PostsBySource[sourcePath]; exists && p.Slug != "" {
			outSlug = p.Slug
		}
		outRel := outSlug + ".html"
		if opts.OnOutputPath != nil {
			outRel = opts.OnOutputPath(file)
		}

		if isEnabledFlag(fm["slide"]) {
			out := bodyHTML
			isFull := fullDocRe.MatchString(out) || (htmlRootRe.MatchString(out) && htmlCloseRe.MatchString(strings.TrimSpace(out)))
			if !isFull {
				title := frontmatter.StringField(fm, "title")
				if title == "" {
					title = outSlug
				}
				pageStyle := frontmatter.StringField(fm, "page_style")
				styleTag := ""
				if pageStyle != "" {
					styleTag = "<style>" + pageStyle + "</style>"
				}
				out = fmt.Sprintf(`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0"><title>%s</title>%s</head><body>%s</body></html>`,
					html.EscapeString(title), styleTag, out)
			}
			if slideAssets := frontmatter.ParseListField(fm["slide_assets"]); len(slideAssets) > 0 {
				assetsOut := filepath.Join(b.paths.Public, "slides", outSlug+"-assets")
				_ = os.MkdirAll(assetsOut, 0o755)
				for _, assetRel := range slideAssets {
					src := filepath.Join(b.paths.Pages, filepath.FromSlash(assetRel))
					if _, err := os.Stat(src); err == nil {
						_ = copyFile(src, filepath.Join(assetsOut, filepath.Base(assetRel)))
					}
				}
			}
			if err := b.writePublic(outRel, []byte(out)); err != nil {
				return Stats{}, err
			}
			built++
			if opts.OnBuilt != nil {
				opts.OnBuilt(file, outRel)
			}
			continue
		}

		bodyHTML = syntax.TransformMath(bodyHTML)
		bodyHTML = syntax.ProcessLinks(bodyHTML, postMap, nil)
		bodyHTML = syntax.ProcessTermDefinitions(bodyHTML)
		numbered, err := syntax.ApplyNumbering(bodyHTML)
		if err != nil {
			return Stats{}, fmt.Errorf("%s: %w", sourcePath, err)
		}
		bodyHTML = chClassRe.ReplaceAllString(numbered, `<div class="ch"`)
		bodyHTML = chOpenRe.ReplaceAllString(bodyHTML, `<div class="ch fade-in"`)

		basename := filepath.Base(file)
		isIndex := !opts.ForceArticle && (basename == "index.md" || basename == "index.html")
		isAbout := !opts.ForceArticle && (basename == "about.md" || basename == "about.html")
		isArticle := !isIndex && !isAbout

		tocSidebar := ""
		tocToggle := ""
		if isArticle {
			var headings []syntax.Heading
			bodyHTML, headings = syntax.ProcessHeadings(bodyHTML)
			var initialPath []string
			catPaths := taxonomy.ExtractCategoryPaths(frontmatter.ParseListField(fm["aliases"]))
			if len(catPaths) > 0 {
				initialPath = catPaths[0]
			}
			tocSidebar, tocToggle = buildTOCSidebar(headings, opts.CategoryTreeSrc, initialPath)
		}

		var contentHTML string
		switch {
		case isIndex:
			contentHTML = buildHero(fm) + `<div class="main-content">` + bodyHTML + `</div>`
			recentCount := b.cfg.RecentPosts
			if recentCount > len(opts.AllPosts) {
				recentCount = len(opts.AllPosts)
			}
			contentHTML = strings.Replace(contentHTML, "{{RECENT_POSTS}}", renderPostList(opts.AllPosts[:recentCount]), 1)
		case isAbout:
			contentHTML = buildHero(fm) + `<div class="wrap">` + bodyHTML + `</div>`
		default:
			metaHTML := buildArticleMeta(fm, bodyHTML, opts.Taxonomy)
			paperHTML := buildPaperInfo(fm)
			footerHTML := buildArticleFooter(fm, opts.Taxonomy)
			trimmed := strings.TrimSpace(bodyHTML)
			if strings.HasPrefix(strings.ToLower(trimmed), `<div class="wrap">`) {
				withMeta := firstWrapDivRe.ReplaceAllString(bodyHTML, `<div class="wrap">`+metaHTML+paperHTML)
				if footerHTML != "" {
					if idx := strings.LastIndex(withMeta, "</div>"); idx >= 0 {
						withMeta = withMeta[:idx] + footerHTML + withMeta[idx:]
					}
				}
				contentHTML = buildHero(fm) + withMeta
			} else {
				contentHTML = buildHero(fm) + `<div class="wrap">` + metaHTML + paperHTML + bodyHTML + footerHTML + `</div>`
			}
		}

		pageTitle := frontmatter.StringField(fm, "title")
		if pageTitle == "" {
			pageTitle = b.cfg.Site.Title
		}
		pageDesc := frontmatter.StringField(fm, "description")
		if pageDesc == "" {
			pageDesc = b.cfg.Site.Description
		}
		page := b.assemblePage(contentHTML, b.baseContext(map[string]any{
			"title":       pageTitle,
			"description": pageDesc,
			"PAGE_STYLE":  frontmatter.StringField(fm, "page_style"),
			"audio_src":   frontmatter.StringField(fm, "audio_src"),
		}))
		page = strings.Replace(page, "<!-- INJECT toc_sidebar -->", tocSidebar, 1)
		page = strings.Replace(page, "<!-- INJECT toc_toggle -->", tocToggle, 1)

		deps := syntax.DetectAssets(page, shortcodeDeps)
		var headExtras []string
		if deps.HasCode {
			headExtras = append(headExtras,
				`<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/prismjs@1.29.0/themes/prism-tomorrow.min.css">`,
				`<script defer src="https://cdn.jsdelivr.net/npm/prismjs@1.29.0/prism.min.js"></script>`,
				`<script defer src="https://cdn.jsdelivr.net/npm/prismjs@1.29.0/plugins/autoloader/prism-autoloader.min.js"></script>`,
			)
		}
		if isEnabledFlag(fm["mathjax"]) && deps.HasMath {
			headExtras = append(headExtras,
				`<script>window.MathJax = {loader: {paths: {mathjax: 'assets/js/mathjax'}}, tex: {inlineMath: [['$', '$'], ['\\(', '\\)']], displayMath: [['$$', '$$'], ['\\[', '\\]']], packages: {'[+]': ['ams']}}, svg: {displayAlign: 'center'}, options: {enableMenu: false}};</script>`,
				`<script defer src="assets/js/mathjax/tex-svg.js"></script>`,
			)
		}
		if len(headExtras) > 0 {
			if loc := headEndRe.FindStringIndex(page); loc != nil {
				page = page[:loc[0]] + strings.Join(headExtras, "\n") + "\n" + page[loc[0]:]
			}
		}

		themeCSSTag := `<link rel="stylesheet" href="assets/css/hugo-theme.css">`
		var cssExtras []string
		for _, m := range frontmatter.ParseListField(fm["css_modules"]) {
			cssExtras = append(cssExtras, fmt.Sprintf(`<link rel="stylesheet" href="assets/css/modules/%s.css">`, html.EscapeString(m)))
		}
		for _, c := range deps.CSS {
			tag := fmt.Sprintf(`<link rel="stylesheet" href="assets/%s">`, html.EscapeString(c))
			if !strings.Contains(page, tag) {
				cssExtras = append(cssExtras, tag)
			}
		}
		if len(cssExtras) > 0 {
			page = strings.Replace(page, themeCSSTag, themeCSSTag+"\n"+strings.Join(cssExtras, "\n"), 1)
		}

		var jsTags []string
		for _, u := range deps.CDN {
			jsTags = append(jsTags, fmt.Sprintf(`<script src="%s"></script>`, html.EscapeString(u)))
		}
		for _, j := range deps.JS {
			jsTags = append(jsTags, fmt.Sprintf(`<script src="assets/%s"></script>`, html.EscapeString(j)))
		}
		if len(jsTags) > 0 {
			if idx := strings.LastIndex(page, "</body>"); idx >= 0 {
				page = page[:idx] + strings.Join(jsTags, "\n") + "\n" + page[idx:]
			}
		}

		audioTag := ""
		if audioSrc := frontmatter.StringField(fm, "audio_src"); audioSrc != "" {
			audioTag = fmt.Sprintf(`<audio id="bgm" src="%s" autoplay loop preload="auto"></audio>`, html.EscapeString(audioSrc))
		}
		page = strings.Replace(page, "<!-- INJECT audio -->", audioTag, 1)

		mRes, err := render.TransformHTML(context.Background(), page, b.mermaid)
		if err != nil {
			return Stats{}, fmt.Errorf("mermaid render %q: %w", sourcePath, err)
		}
		page = mRes.HTML
		b.summary.MermaidHits += mRes.CacheHits
		b.summary.MermaidRender += mRes.Rendered
		b.summary.MermaidMiss += len(mRes.Uncached)

		if err := b.writePublic(outRel, []byte(page)); err != nil {
			return Stats{}, err
		}
		built++
		if opts.OnBuilt != nil {
			opts.OnBuilt(file, outRel)
		}
	}

	reused := opts.TotalFiles - built
	if reused < 0 {
		reused = 0
	}
	return Stats{Built: built, Reused: reused, Total: opts.TotalFiles}, nil
}

func buildHero(fm map[string]any) string {
	title := frontmatter.StringField(fm, "hero_title")
	if title == "" {
		title = frontmatter.StringField(fm, "title")
	}
	if title == "" {
		return ""
	}
	sub := frontmatter.StringField(fm, "hero_sub")
	tagline := frontmatter.StringField(fm, "hero_tagline")
	var b strings.Builder
	b.WriteString(`<div class="hero"><div class="hero-inner"><h1>`)
	b.WriteString(title)
	b.WriteString(`</h1>`)
	if sub != "" {
		b.WriteString(`<div class="sub">` + sub + `</div>`)
	}
	if tagline != "" {
		b.WriteString(`<div class="tagline">` + tagline + `</div>`)
	}
	b.WriteString(`</div></div>`)
	return b.String()
}

func buildPaperInfo(fm map[string]any) string {
	title := frontmatter.StringField(fm, "paper_title")
	authors := frontmatter.StringField(fm, "paper_authors")
	affil := frontmatter.StringField(fm, "paper_affiliation")
	venue := frontmatter.StringField(fm, "paper_venue")
	doi := frontmatter.StringField(fm, "paper_doi")
	paperURL := frontmatter.StringField(fm, "paper_url")
	code := frontmatter.StringField(fm, "paper_code")
	if title == "" && authors == "" && affil == "" && venue == "" && doi == "" && paperURL == "" && code == "" {
		return ""
	}
	var rows []string
	if title != "" {
		t := title
		if paperURL != "" {
			t = fmt.Sprintf(`<a href="%s" target="_blank">%s</a>`, html.EscapeString(paperURL), title)
		}
		rows = append(rows, "<li><strong>标题</strong>："+t+"</li>")
	}
	if authors != "" {
		rows = append(rows, "<li><strong>作者</strong>："+joinMaybeList(fm["paper_authors"], ", ")+"</li>")
	}
	if affil != "" {
		rows = append(rows, "<li><strong>单位</strong>："+joinMaybeList(fm["paper_affiliation"], "；")+"</li>")
	}
	if venue != "" {
		rows = append(rows, "<li><strong>发表</strong>："+venue+"</li>")
	}
	if doi != "" {
		doiURL := doi
		if !strings.HasPrefix(strings.ToLower(doi), "http") {
			doiURL = "https://doi.org/" + doi
		}
		doiText := strings.TrimPrefix(strings.TrimPrefix(doi, "https://doi.org/"), "http://doi.org/")
		rows = append(rows, fmt.Sprintf(`<li><strong>DOI</strong>：<a href="%s" target="_blank">%s</a></li>`, html.EscapeString(doiURL), html.EscapeString(doiText)))
	}
	if code != "" {
		c := code
		if strings.HasPrefix(strings.ToLower(code), "http") {
			c = fmt.Sprintf(`<a href="%s" target="_blank">%s</a>`, html.EscapeString(code), html.EscapeString(code))
		}
		rows = append(rows, "<li><strong>开源</strong>："+c+"</li>")
	}
	return `<div class="info-box paper-info"><h2>论文信息</h2><ul>` + strings.Join(rows, "") + `</ul></div>`
}

func joinMaybeList(val any, sep string) string {
	s := strings.TrimSpace(fmt.Sprint(val))
	if strings.HasPrefix(s, "[") {
		return strings.Join(frontmatter.ParseListField(val), sep)
	}
	return s
}

func formatDateTime(val string) string {
	if val == "" {
		return ""
	}
	if len(val) < 10 {
		return strings.ReplaceAll(val, "-", "/")
	}
	out := strings.ReplaceAll(val[:10], "-", "/")
	if len(val) > 10 {
		end := len(val)
		if end > 19 {
			end = 19
		}
		if t := val[11:end]; t != "" {
			out += " " + t
		}
	}
	return out
}

func estimateReadingTime(bodyHTML string) string {
	plain := stripHTMLTagRe.ReplaceAllString(bodyHTML, " ")
	runes := utf8.RuneCountInString(strings.Join(strings.Fields(plain), ""))
	mins := runes / 400
	if mins < 1 {
		mins = 1
	}
	return fmt.Sprintf("%d 分钟阅读", mins)
}

func formatResourceURL(raw string) string {
	if m := arxivURLRe.FindStringSubmatch(raw); m != nil {
		return "arXiv:" + m[1]
	}
	if m := githubURLRe.FindStringSubmatch(raw); m != nil {
		return strings.TrimSuffix(m[1], ".git")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return raw
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

func buildArticleMeta(fm map[string]any, bodyHTML string, tax *taxonomy.Resolver) string {
	tags := frontmatter.ParseListField(fm["tags"])
	catPaths := taxonomy.ExtractCategoryPaths(frontmatter.ParseListField(fm["aliases"]))
	if len(catPaths) == 0 && len(tags) == 0 && bodyHTML == "" {
		return ""
	}
	var out strings.Builder
	out.WriteString(`<div class="article-meta">`)
	created := frontmatter.StringField(fm, "created_at")
	updated := frontmatter.StringField(fm, "updated_at")
	hasUpdated := updated != "" && (len(updated) < 10 || len(created) < 10 || updated[:10] != created[:10])
	if created != "" || hasUpdated {
		out.WriteString(`<div class="meta-primary">`)
		if created != "" {
			fmt.Fprintf(&out, `<span class="meta-item"><span class="date">%s</span></span>`, html.EscapeString(formatDateTime(created)))
		}
		if hasUpdated {
			if created != "" {
				out.WriteString(`<span class="meta-sep">·</span>`)
			}
			fmt.Fprintf(&out, `<span class="meta-item"><span class="date updated">%s</span></span>`, html.EscapeString(formatDateTime(updated)))
		}
		out.WriteString(`</div>`)
	}
	if len(catPaths) > 0 || bodyHTML != "" {
		out.WriteString(`<div class="meta-primary">`)
		if len(catPaths) > 0 {
			out.WriteString(`<span class="meta-item">`)
			for i, path := range catPaths {
				if i > 0 {
					out.WriteString(`<span class="meta-sep">·</span>`)
				}
				for j, seg := range path {
					if j > 0 {
						out.WriteString(`<span class="meta-breadcrumb-sep">/</span>`)
					}
					fmt.Fprintf(&out, `<a class="meta-tag" data-cat="%s" href="%s">%s</a>`,
						html.EscapeString(seg), html.EscapeString(tax.PathURL(path[:j+1])), html.EscapeString(seg))
				}
			}
			out.WriteString(`</span>`)
		}
		if bodyHTML != "" {
			if len(catPaths) > 0 {
				out.WriteString(`<span class="meta-sep">·</span>`)
			}
			fmt.Fprintf(&out, `<span class="meta-item"><span class="reading-time">%s</span></span>`, estimateReadingTime(bodyHTML))
		}
		out.WriteString(`</div>`)
	}
	if len(tags) > 0 {
		out.WriteString(`<div class="meta-tags-row">`)
		for _, t := range tags {
			fmt.Fprintf(&out, `<a class="meta-tag" href="%s">%s</a>`, html.EscapeString(tax.TagURL(t)), html.EscapeString(t))
		}
		out.WriteString(`</div>`)
	}
	if papers := frontmatter.ParseListField(fm["papers"]); len(papers) > 0 {
		out.WriteString(`<div class="meta-primary"><span class="meta-item">`)
		for _, u := range papers {
			fmt.Fprintf(&out, `<a class="meta-tag" href="%s" target="_blank" rel="noopener">%s</a>`, html.EscapeString(u), html.EscapeString(formatResourceURL(u)))
		}
		out.WriteString(`</span></div>`)
	}
	if repos := frontmatter.ParseListField(fm["repos"]); len(repos) > 0 {
		out.WriteString(`<div class="meta-primary"><span class="meta-item">`)
		for _, u := range repos {
			fmt.Fprintf(&out, `<a class="meta-tag" href="%s" target="_blank" rel="noopener">%s</a>`, html.EscapeString(u), html.EscapeString(formatResourceURL(u)))
		}
		out.WriteString(`</span></div>`)
	}
	out.WriteString(`</div>`)
	return out.String()
}

func buildArticleFooter(fm map[string]any, tax *taxonomy.Resolver) string {
	tags := frontmatter.ParseListField(fm["tags"])
	catPaths := taxonomy.ExtractCategoryPaths(frontmatter.ParseListField(fm["aliases"]))
	papers := frontmatter.ParseListField(fm["papers"])
	repos := frontmatter.ParseListField(fm["repos"])
	if len(tags) == 0 && len(catPaths) == 0 && len(papers) == 0 && len(repos) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString(`<hr><div class="article-footer">`)
	if len(catPaths) > 0 {
		out.WriteString(`<div class="footer-row"><span class="footer-label">Categories:</span>`)
		for i, path := range catPaths {
			if i > 0 {
				out.WriteString(`<span class="sep"> · </span>`)
			}
			for j, seg := range path {
				if j > 0 {
					out.WriteString(`<span class="sep"> / </span>`)
				}
				fmt.Fprintf(&out, `<a href="%s" data-cat="%s">%s</a>`,
					html.EscapeString(tax.PathURL(path[:j+1])), html.EscapeString(seg), html.EscapeString(seg))
			}
		}
		out.WriteString(`</div>`)
	}
	if len(tags) > 0 {
		out.WriteString(`<div class="footer-row"><span class="footer-label">Tags:</span>`)
		for i, t := range tags {
			if i > 0 {
				out.WriteString(`<span class="sep">, </span>`)
			}
			fmt.Fprintf(&out, `<a href="%s">%s</a>`, html.EscapeString(tax.TagURL(t)), html.EscapeString(t))
		}
		out.WriteString(`</div>`)
	}
	if len(papers) > 0 {
		out.WriteString(`<div class="footer-row"><span class="footer-label">Papers:</span>`)
		for i, u := range papers {
			if i > 0 {
				out.WriteString(`<span class="sep">, </span>`)
			}
			fmt.Fprintf(&out, `<a href="%s" target="_blank" rel="noopener">%s</a>`, html.EscapeString(u), html.EscapeString(formatResourceURL(u)))
		}
		out.WriteString(`</div>`)
	}
	if len(repos) > 0 {
		out.WriteString(`<div class="footer-row"><span class="footer-label">Repos:</span>`)
		for i, u := range repos {
			if i > 0 {
				out.WriteString(`<span class="sep">, </span>`)
			}
			fmt.Fprintf(&out, `<a href="%s" target="_blank" rel="noopener">%s</a>`, html.EscapeString(u), html.EscapeString(formatResourceURL(u)))
		}
		out.WriteString(`</div>`)
	}
	out.WriteString(`</div>`)
	return out.String()
}

func buildTOCSidebar(headings []syntax.Heading, categoryTreeSrc string, initialPath []string) (sidebar, toggle string) {
	tocHTML := syntax.RenderTOCHTML(headings)
	catBlock := ""
	if categoryTreeSrc != "" {
		if initialPath == nil {
			initialPath = []string{}
		}
		pathJSON, _ := json.Marshal(initialPath)
		catBlock = fmt.Sprintf(
			`<nav id="category-nav" class="toc-tree category-nav category-browser" data-initial-path="%s" data-src="%s">`+
				`<div class="category-browser-bar"><button class="category-back" type="button" disabled>← 返回</button><div class="category-breadcrumb">Categories</div></div>`+
				`<div class="category-browser-list"></div>`+
				`<noscript><div class="category-browser-note"><a href="./categories/index.html">查看分类索引</a></div></noscript>`+
				`</nav>`,
			html.EscapeString(string(pathJSON)),
			html.EscapeString(categoryTreeSrc),
		)
	}
	if tocHTML == "" && catBlock == "" {
		return "", ""
	}
	var sb strings.Builder
	sb.WriteString("\n<aside id=\"toc-sidebar\" class=\"toc-sidebar toc-collapsed\">\n")
	if tocHTML != "" {
		sb.WriteString(`  <div class="toc-section toc-main-section"><div class="toc-header"><span class="toc-title">目录</span></div><div class="toc-content toc-section-content">`)
		sb.WriteString(tocHTML)
		sb.WriteString("</div></div>\n")
	}
	if tocHTML != "" && catBlock != "" {
		sb.WriteString("  <div class=\"toc-split-handle\" title=\"拖动调整目录与 Categories 高度\" role=\"separator\" aria-orientation=\"horizontal\"></div>\n")
	}
	if catBlock != "" {
		sb.WriteString(`  <div class="toc-section categories-section"><div class="toc-header categories-header"><span class="toc-title">Categories</span></div><div class="toc-content toc-section-content categories-content">`)
		sb.WriteString(catBlock)
		sb.WriteString("</div></div>\n")
	}
	sb.WriteString("  <div class=\"toc-resize-handle\" title=\"拖动调整宽度\" role=\"separator\" aria-orientation=\"vertical\"></div>\n")
	sb.WriteString("</aside>\n")

	toggle = "\n<button id=\"toc-toggle-btn\" class=\"toc-toggle-btn\" type=\"button\" aria-controls=\"toc-sidebar\" aria-expanded=\"false\" aria-label=\"展开目录\">\n" +
		`  <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><polyline points="15 18 9 12 15 6"></polyline></svg>` + "\n</button>"
	return sb.String(), toggle
}

func maskMarkdownMath(src string) (string, []string) {
	var codeSaved []string
	noCode := mdCodeSpanRe.ReplaceAllStringFunc(src, func(m string) string {
		tok := fmt.Sprintf("@@MDCODE_%d@@", len(codeSaved))
		codeSaved = append(codeSaved, m)
		return tok
	})
	var mathSaved []string
	masked := mdMathRe.ReplaceAllStringFunc(noCode, func(m string) string {
		tok := fmt.Sprintf("@@MDMATH_%d@@", len(mathSaved))
		mathSaved = append(mathSaved, m)
		return tok
	})
	for i, c := range codeSaved {
		masked = strings.ReplaceAll(masked, fmt.Sprintf("@@MDCODE_%d@@", i), c)
	}
	return masked, mathSaved
}

func unmaskMarkdownMath(rendered string, mathSaved []string) string {
	for i, m := range mathSaved {
		rendered = strings.ReplaceAll(rendered, fmt.Sprintf("@@MDMATH_%d@@", i), m)
	}
	return rendered
}

var _ = config.DefaultRecentPosts
