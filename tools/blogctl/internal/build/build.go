package build

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gongshangzheng.github.io/tools/blogctl/internal/cache"
	"gongshangzheng.github.io/tools/blogctl/internal/config"
	"gongshangzheng.github.io/tools/blogctl/internal/graph"
	"gongshangzheng.github.io/tools/blogctl/internal/lint"
	"gongshangzheng.github.io/tools/blogctl/internal/render"
	"gongshangzheng.github.io/tools/blogctl/internal/taxonomy"
)

type Options struct {
	Root    string
	Full    bool
	Verbose bool
}

type Stats struct {
	Built   int `json:"built"`
	Reused  int `json:"reused"`
	Copied  int `json:"copied"`
	Skipped int `json:"skipped"`
	Removed int `json:"removed"`
	Total   int `json:"total"`
}

type Summary struct {
	Assets        Stats `json:"assets"`
	Media         Stats `json:"media"`
	CSS           Stats `json:"css"`
	RuntimeBundle Stats `json:"runtime_bundle"`
	Posts         int   `json:"posts"`
	Articles      Stats `json:"articles"`
	Reports       Stats `json:"reports"`
	Slides        int   `json:"slides"`
	Presentations Stats `json:"presentations"`
	PostsPage     Stats `json:"posts_page"`
	Taxonomy      Stats `json:"taxonomy"`
	Search        Stats `json:"search"`
	PostIndex     Stats `json:"post_index"`
	RSS           Stats `json:"rss"`
	PostGraph     Stats `json:"post_graph"`
	MermaidHits   int   `json:"mermaid_hits"`
	MermaidRender int   `json:"mermaid_rendered"`
	MermaidMiss   int   `json:"mermaid_uncached"`
	LintErrors    int   `json:"lint_errors"`
	LintWarnings  int   `json:"lint_warnings"`
	Pruned        int   `json:"pruned"`
}

type builder struct {
	cfg     *config.Config
	paths   config.Paths
	opts    Options
	cache   *cache.BuildCache
	written map[string]bool
	tmpls   templateSet
	mermaid render.TransformOptions
	summary Summary
}

type pageCacheEntry struct {
	SourceHash  string   `json:"sourceHash"`
	Output      string   `json:"output"`
	Size        int64    `json:"size,omitempty"`
	ModTimeNano int64    `json:"modTimeNano,omitempty"`
	Excluded    bool     `json:"excluded,omitempty"`
	Skipped     bool     `json:"skipped,omitempty"`
	MediaRefs   []string `json:"mediaRefs,omitempty"`
	Meta        *Post    `json:"meta,omitempty"`
}

var runtimeBundleSources = []string{
	"runtime/table-wrap.js",
	"runtime/math-wrap.js",
	"runtime/img-zoom.js",
	"runtime/nav.js",
	"runtime/theme.js",
	"runtime/music.js",
	"runtime/heading-collapse.js",
	"runtime/toc.js",
	"runtime/mobile-toc.js",
	"runtime/search.js",
	"code-tabs.js",
	"citation.js",
}

var (
	mediaRefRe       = regexp.MustCompile(`media/[^\s"'<>()]+`)
	variantWebPRe    = regexp.MustCompile(`\.w\d+\.webp$`)
	originalsPathRe  = regexp.MustCompile(`[\\/]originals[\\/]`)
)

func Run(opts Options) (Summary, error) {
	if opts.Root == "" {
		opts.Root = "."
	}
	cfg, paths, err := config.Load(opts.Root)
	if err != nil {
		return Summary{}, err
	}
	tmpls, err := loadTemplates(paths.Templates)
	if err != nil {
		return Summary{}, err
	}
	if err := os.MkdirAll(paths.Public, 0o755); err != nil {
		return Summary{}, fmt.Errorf("create public dir %q: %w", paths.Public, err)
	}

	b := &builder{
		cfg:     cfg,
		paths:   paths,
		opts:    opts,
		cache:   cache.Open(filepath.Join(paths.Root, ".cache", "build-manifest.json"), paths.Root),
		written: make(map[string]bool),
		tmpls:   tmpls,
		mermaid: render.TransformOptions{
			Cache: render.NewCache(filepath.Join(paths.Root, ".cache", "mermaid")),
		},
	}
	if os.Getenv("BLOGCTL_MERMAID_RENDER") == "1" {
		if _, err := exec.LookPath("mmdc"); err == nil {
			b.mermaid.Renderer = render.NewMMDCRenderer(render.MMDCConfig{Binary: "mmdc"})
		}
	}

	assetStats, err := copyDir(paths.Assets, filepath.Join(paths.Public, "assets"), func(srcPath string) bool {
		rel, relErr := filepath.Rel(paths.Assets, srcPath)
		if relErr != nil {
			return false
		}
		slash := filepath.ToSlash(rel)
		if slash == "css/hugo-theme.css" || slash == "css/css-manifest.json" || strings.HasPrefix(slash, "css/modules/") {
			return false
		}
		return true
	}, nil)
	if err != nil {
		return Summary{}, fmt.Errorf("copy assets: %w", err)
	}
	b.summary.Assets = assetStats

	cssStats, err := b.buildCSS()
	if err != nil {
		return Summary{}, fmt.Errorf("build css: %w", err)
	}
	b.summary.CSS = cssStats

	bundleStats, err := b.buildRuntimeBundle()
	if err != nil {
		return Summary{}, fmt.Errorf("build runtime bundle: %w", err)
	}
	b.summary.RuntimeBundle = bundleStats

	rawByFile := make(map[string]string)
	pageHashes := make(map[string]string)
	mediaRefs := make(map[string]bool)
	pendingMeta := make(map[string]pageCacheEntry)
	allPosts, pageFiles, err := b.collectPosts(rawByFile, pageHashes, mediaRefs, pendingMeta)
	if err != nil {
		return Summary{}, fmt.Errorf("collect posts: %w", err)
	}
	b.summary.Posts = len(allPosts)

	for _, f := range walkDirSorted(filepath.Join(paths.Root, "src", "reports")) {
		ext := strings.ToLower(filepath.Ext(f))
		if ext != ".html" && ext != ".md" {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		content := string(data)
		if !strings.Contains(content, "media/") {
			continue
		}
		for _, m := range mediaRefRe.FindAllString(content, -1) {
			mediaRefs[strings.TrimRight(m, `.,;:)`)] = true
		}
	}
	for _, keep := range readMediaKeepList(paths.Root) {
		mediaRefs[keep] = true
	}
	mediaRefList := make([]string, 0, len(mediaRefs))
	for r := range mediaRefs {
		mediaRefList = append(mediaRefList, r)
	}
	sort.Strings(mediaRefList)
	mediaRefsHash := cache.SHA1(strings.Join(mediaRefList, "\n"))
	var prevMediaRefsHash string
	_, _ = b.cache.GetGlobal("mediaRefsHash", &prevMediaRefsHash)
	if opts.Full || prevMediaRefsHash != mediaRefsHash {
		mediaStats, err := copyDir(paths.Media, filepath.Join(paths.Public, "media"), func(srcPath string) bool {
			if originalsPathRe.MatchString(srcPath) {
				return false
			}
			rel, relErr := filepath.Rel(paths.Media, srcPath)
			if relErr != nil {
				return false
			}
			return mediaRefs["media/"+filepath.ToSlash(rel)]
		}, func(destPath string) bool {
			return variantWebPRe.MatchString(destPath)
		})
		if err != nil {
			return Summary{}, fmt.Errorf("copy media: %w", err)
		}
		b.summary.Media = mediaStats
		_ = b.cache.SetGlobal("mediaRefsHash", mediaRefsHash)
	}

	taxInputs := make([]taxonomy.PostInput, len(allPosts))
	for i, p := range allPosts {
		taxInputs[i] = taxonomy.PostInput{
			Tags:          p.Tags,
			CategoryPaths: p.CategoryPaths,
		}
	}
	taxResolver, err := taxonomy.EnsureTaxonomyRegistry(
		filepath.Join(paths.Root, "data", "taxonomy-slugs.json"),
		filepath.Join(paths.Root, "data", "category-names.json"),
		taxInputs,
	)
	if err != nil {
		return Summary{}, fmt.Errorf("ensure taxonomy registry: %w", err)
	}

	catTree, err := b.buildCategoryTreeData(allPosts, taxResolver)
	if err != nil {
		return Summary{}, fmt.Errorf("build category tree: %w", err)
	}

	graphInputs := make([]graph.PostInput, len(allPosts))
	sourceContents := make(map[string]string, len(allPosts))
	sourceHashes := make(map[string]string, len(allPosts))
	for i, p := range allPosts {
		graphInputs[i] = graph.PostInput{
			Slug:          p.Slug,
			SourcePath:    p.SourcePath,
			Title:         p.Title,
			URL:           p.URL,
			Tags:          p.Tags,
			CategoryPaths: p.CategoryPaths,
			CreatedAt:     p.CreatedAt,
			UpdatedAt:     p.UpdatedAt,
			Aliases:       p.Aliases,
		}
		raw := rawByFile[p.File]
		if raw != "" {
			sourceContents[p.SourcePath] = raw
		}
		sourceHashes[p.SourcePath] = pageHashes[p.File]
	}
	graphDBPath := filepath.Join(paths.Root, ".cache", "post-graph-db.json")
	graphDB, graphStats := graph.Update(graph.Load(graphDBPath), graphInputs, graph.UpdateOptions{
		Force:          opts.Full,
		SourceContents: sourceContents,
		SourceHashes:   sourceHashes,
	})
	if err := graph.Save(graphDBPath, graphDB); err != nil {
		return Summary{}, fmt.Errorf("save post graph db: %w", err)
	}
	graphIndex := graph.ExportIndex(graphDB)
	graphJSON, err := json.MarshalIndent(graphIndex, "", "  ")
	if err != nil {
		return Summary{}, fmt.Errorf("marshal post graph index: %w", err)
	}
	graphHash := cache.SHA1(string(graphJSON))
	var prevGraphHash string
	_, _ = b.cache.GetGlobal("postGraphHash", &prevGraphHash)
	graphChanged := opts.Full || prevGraphHash != graphHash
	if err := b.writePublic("post-graph-index.json", graphJSON); err != nil {
		return Summary{}, fmt.Errorf("write post-graph-index.json: %w", err)
	}
	b.summary.PostGraph = Stats{
		Built:   graphStats.Updated,
		Reused:  graphStats.Reused,
		Removed: graphStats.Removed,
		Total:   graphStats.Total,
	}

	var prevGlobals string
	hasPrevGlobals, _ := b.cache.GetGlobal("globalFingerprint", &prevGlobals)
	firstBuild := !hasPrevGlobals || prevGlobals == ""
	globals := cache.BuildGlobalsFingerprint(paths.Root, paths.Templates)
	combinedGlobals := cache.SHA1(globals.Combined + "|" + catTree.Version)
	globalChanged := opts.Full || firstBuild || prevGlobals != combinedGlobals

	postsBySource := make(map[string]Post, len(allPosts))
	for _, p := range allPosts {
		postsBySource[p.SourcePath] = p
	}

	currentPages := make(map[string]bool, len(pageFiles))
	for _, f := range pageFiles {
		currentPages[relSlash(paths.Root, f)] = true
	}
	for key, rawEntry := range b.cache.Data().Pages {
		if !strings.HasPrefix(key, "src/pages/") || currentPages[key] {
			continue
		}
		var entry pageCacheEntry
		if err := json.Unmarshal(rawEntry, &entry); err == nil && entry.Output != "" {
			_ = os.Remove(filepath.Join(paths.Public, filepath.FromSlash(entry.Output)))
		}
		b.cache.DeletePage(filepath.Join(paths.Root, filepath.FromSlash(key)))
	}

	var changedPages []string
	for _, f := range pageFiles {
		ext := strings.ToLower(filepath.Ext(f))
		if ext != ".md" && ext != ".html" {
			continue
		}
		hash := pageHashes[f]
		raw, hasRaw := rawByFile[f]

		sourcePath := relSlash(paths.Root, f)
		outSlug := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
		if p, exists := postsBySource[sourcePath]; exists && p.Slug != "" {
			outSlug = p.Slug
		}
		outPath := filepath.Join(paths.Public, outSlug+".html")

		var prev pageCacheEntry
		hasPrev, _ := b.cache.GetPage(f, &prev)
		usesGraph := hasRaw && strings.Contains(raw, "{{< graph")
		_, statErr := os.Stat(outPath)
		if globalChanged || opts.Full || !hasPrev || prev.SourceHash != hash || prev.Output == "" || statErr != nil || (graphChanged && usesGraph) {
			if !hasRaw {
				data, err := os.ReadFile(f)
				if err != nil {
					return Summary{}, fmt.Errorf("read page %q: %w", f, err)
				}
				rawByFile[f] = string(data)
			}
			changedPages = append(changedPages, f)
		}
	}

	articleStats, err := b.buildArticles(articleBuildOptions{
		Files:           changedPages,
		TotalFiles:      countPageFiles(pageFiles),
		AllPosts:        allPosts,
		PostsBySource:   postsBySource,
		Taxonomy:        taxResolver,
		CategoryTreeSrc: catTree.Src,
		RawByFile:       rawByFile,
		OnBuilt: func(file, outRel string) {
			if entry, ok := pendingMeta[file]; ok {
				entry.Output = outRel
				pendingMeta[file] = entry
			}
		},
	})
	if err != nil {
		return Summary{}, err
	}
	for file, entry := range pendingMeta {
		_ = b.cache.SetPage(file, entry)
	}
	b.summary.Articles = articleStats

	slidesCount, err := b.buildSlides()
	if err != nil {
		return Summary{}, fmt.Errorf("build slides: %w", err)
	}
	b.summary.Slides = slidesCount

	presStats, err := b.buildPresentations()
	if err != nil {
		return Summary{}, fmt.Errorf("build presentations: %w", err)
	}
	b.summary.Presentations = presStats

	reportStats, err := b.buildReports(allPosts, taxResolver, catTree.Src)
	if err != nil {
		return Summary{}, fmt.Errorf("build reports: %w", err)
	}
	b.summary.Reports = reportStats

	allPostsHash := postsFingerprint(allPosts)
	derivedBaseHash := cache.SHA1(allPostsHash + "|" + combinedGlobals)

	postsPageHash := cache.SHA1(fmt.Sprintf("posts-page|%s|%d", derivedBaseHash, cfg.RecentPosts))
	if b.canReuseGlobal("postsPageHash", postsPageHash, filepath.Join(paths.Public, "posts", "index.html"), firstBuild) {
		b.summary.PostsPage = Stats{Reused: 1, Total: 1}
	} else {
		if err := b.buildPostsPage(allPosts); err != nil {
			return Summary{}, fmt.Errorf("build posts page: %w", err)
		}
		_ = b.cache.SetGlobal("postsPageHash", postsPageHash)
		b.summary.PostsPage = Stats{Built: 1, Total: 1}
	}

	taxonomyHash := cache.SHA1("taxonomy|" + derivedBaseHash)
	if b.canReuseGlobal("taxonomyHash", taxonomyHash, filepath.Join(paths.Public, "tags", "index.html"), firstBuild) {
		var prevTotal int
		_, _ = b.cache.GetGlobal("taxonomyTotal", &prevTotal)
		b.summary.Taxonomy = Stats{Reused: prevTotal, Total: prevTotal}
	} else {
		taxStats, err := b.buildTaxonomyPages(allPosts, taxResolver)
		if err != nil {
			return Summary{}, fmt.Errorf("build taxonomy pages: %w", err)
		}
		_ = b.cache.SetGlobal("taxonomyHash", taxonomyHash)
		_ = b.cache.SetGlobal("taxonomyTotal", taxStats.Total)
		b.summary.Taxonomy = taxStats
	}

	searchHash := cache.SHA1("search|" + derivedBaseHash)
	if b.canReuseGlobal("searchHash", searchHash, filepath.Join(paths.Public, "search-index.json"), firstBuild) {
		var prevCount int
		_, _ = b.cache.GetGlobal("searchCount", &prevCount)
		b.summary.Search = Stats{Reused: prevCount, Total: prevCount}
	} else {
		n, err := b.buildSearchIndex(allPosts)
		if err != nil {
			return Summary{}, fmt.Errorf("build search index: %w", err)
		}
		_ = b.cache.SetGlobal("searchHash", searchHash)
		_ = b.cache.SetGlobal("searchCount", n)
		b.summary.Search = Stats{Built: n, Total: n}
	}

	indexHash := cache.SHA1("post-index|" + derivedBaseHash)
	if b.canReuseGlobal("postIndexHash", indexHash, filepath.Join(paths.Public, "post-index.json"), firstBuild) {
		var prevCount int
		_, _ = b.cache.GetGlobal("postIndexCount", &prevCount)
		b.summary.PostIndex = Stats{Reused: prevCount, Total: prevCount}
	} else {
		n, err := b.buildPostIndex(allPosts)
		if err != nil {
			return Summary{}, fmt.Errorf("build post index: %w", err)
		}
		_ = b.cache.SetGlobal("postIndexHash", indexHash)
		_ = b.cache.SetGlobal("postIndexCount", n)
		b.summary.PostIndex = Stats{Built: n, Total: n}
	}

	rssHash := cache.SHA1("rss|" + derivedBaseHash)
	if b.canReuseGlobal("rssHash", rssHash, filepath.Join(paths.Public, "rss.xml"), firstBuild) {
		var prevCount int
		_, _ = b.cache.GetGlobal("rssCount", &prevCount)
		b.summary.RSS = Stats{Reused: prevCount, Total: prevCount}
	} else {
		n, err := b.buildRSS(allPosts)
		if err != nil {
			return Summary{}, fmt.Errorf("build rss: %w", err)
		}
		_ = b.cache.SetGlobal("rssHash", rssHash)
		_ = b.cache.SetGlobal("rssCount", n)
		b.summary.RSS = Stats{Built: n, Total: n}
	}

	_ = b.cache.SetGlobal("globalFingerprint", combinedGlobals)
	_ = b.cache.SetGlobal("postGraphHash", graphHash)
	if err := b.cache.Save(); err != nil {
		return Summary{}, fmt.Errorf("save build cache: %w", err)
	}

	if opts.Full || firstBuild {
		pruned := b.pruneStaleHTML()
		b.summary.Pruned = pruned
	}

	b.runPostBuildLint(changedPages, opts.Full || firstBuild)
	return b.summary, nil
}

func (b *builder) canReuseGlobal(hashKey, currentHash, outPath string, firstBuild bool) bool {
	if b.opts.Full || firstBuild {
		return false
	}
	var prevHash string
	ok, _ := b.cache.GetGlobal(hashKey, &prevHash)
	if !ok || prevHash != currentHash {
		return false
	}
	_, err := os.Stat(outPath)
	return err == nil
}

func (b *builder) writePublic(rel string, data []byte) error {
	clean := filepath.ToSlash(filepath.Clean(rel))
	target := filepath.Join(b.paths.Public, filepath.FromSlash(clean))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return err
	}
	b.written[clean] = true
	return nil
}

func (b *builder) pruneStaleHTML() int {
	pruned := 0
	for _, f := range walkDirSorted(b.paths.Public) {
		if !strings.HasSuffix(strings.ToLower(f), ".html") {
			continue
		}
		rel := relSlash(b.paths.Public, f)
		if strings.HasPrefix(rel, "assets/") || strings.HasPrefix(rel, "slides/") || strings.HasPrefix(rel, "presentations/") {
			continue
		}
		if b.written[rel] {
			continue
		}
		if err := os.Remove(f); err == nil {
			pruned++
		}
	}
	return pruned
}

func (b *builder) runPostBuildLint(changedPages []string, full bool) {
	if !full && len(changedPages) == 0 {
		var prevErrs, prevWarns int
		_, _ = b.cache.GetGlobal("lintErrors", &prevErrs)
		_, _ = b.cache.GetGlobal("lintWarnings", &prevWarns)
		b.summary.LintErrors = prevErrs
		b.summary.LintWarnings = prevWarns
		return
	}
	var targets []string
	if full {
		matches, err := filepath.Glob(filepath.Join(b.paths.Pages, "*.html"))
		if err != nil {
			return
		}
		targets = matches
	} else {
		for _, f := range changedPages {
			if strings.EqualFold(filepath.Ext(f), ".html") {
				targets = append(targets, f)
			}
		}
	}
	for _, file := range targets {
		findings, err := lint.CheckHTMLFile(file)
		if err != nil {
			continue
		}
		for _, f := range findings {
			if f.Severity == lint.SeverityError {
				b.summary.LintErrors++
			} else {
				b.summary.LintWarnings++
			}
		}
	}
	if full {
		_ = b.cache.SetGlobal("lintErrors", b.summary.LintErrors)
		_ = b.cache.SetGlobal("lintWarnings", b.summary.LintWarnings)
		_ = b.cache.Save()
	}
}

type cssManifest struct {
	Always   []string          `json:"always"`
	Optional map[string]string `json:"optional"`
}

func (b *builder) buildCSS() (Stats, error) {
	cssDir := filepath.Join(b.paths.Assets, "css")
	manifestPath := filepath.Join(cssDir, "css-manifest.json")
	rawManifest, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return Stats{}, nil
		}
		return Stats{}, err
	}
	var manifest cssManifest
	if err := json.Unmarshal(rawManifest, &manifest); err != nil {
		return Stats{}, err
	}
	modulesDir := filepath.Join(cssDir, "modules")
	publicCSSDir := filepath.Join(b.paths.Public, "assets", "css")

	hashParts := []string{string(rawManifest)}
	for _, name := range manifest.Always {
		data, _ := os.ReadFile(filepath.Join(modulesDir, name+".css"))
		hashParts = append(hashParts, string(data))
	}
	optNames := make([]string, 0, len(manifest.Optional))
	for name := range manifest.Optional {
		optNames = append(optNames, name)
	}
	sort.Strings(optNames)
	for _, name := range optNames {
		data, _ := os.ReadFile(filepath.Join(modulesDir, name+".css"))
		hashParts = append(hashParts, string(data))
	}
	sourceHash := cache.SHA1(strings.Join(hashParts, "\n/* split */\n"))
	total := len(manifest.Always) + len(optNames)

	var prevHash string
	_, _ = b.cache.GetGlobal("cssHash", &prevHash)
	if !b.opts.Full && prevHash == sourceHash {
		if _, err := os.Stat(filepath.Join(publicCSSDir, "hugo-theme.css")); err == nil {
			return Stats{Reused: total, Total: total}, nil
		}
	}

	if err := os.MkdirAll(publicCSSDir, 0o755); err != nil {
		return Stats{}, err
	}
	var merged strings.Builder
	merged.WriteString("/* Auto-generated from modules — edit modules/*.css instead */\n\n")
	for _, mod := range manifest.Always {
		data, err := os.ReadFile(filepath.Join(modulesDir, mod+".css"))
		if err != nil {
			continue
		}
		merged.Write(data)
		merged.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.Join(publicCSSDir, "hugo-theme.css"), []byte(merged.String()), 0o644); err != nil {
		return Stats{}, err
	}

	optDir := filepath.Join(publicCSSDir, "modules")
	_ = os.RemoveAll(optDir)
	if err := os.MkdirAll(optDir, 0o755); err != nil {
		return Stats{}, err
	}
	for _, name := range optNames {
		data, err := os.ReadFile(filepath.Join(modulesDir, name+".css"))
		if err != nil {
			continue
		}
		if err := os.WriteFile(filepath.Join(optDir, name+".css"), data, 0o644); err != nil {
			return Stats{}, err
		}
	}
	_ = b.cache.SetGlobal("cssHash", sourceHash)
	return Stats{Built: total, Total: total}, nil
}

func (b *builder) buildRuntimeBundle() (Stats, error) {
	jsDir := filepath.Join(b.paths.Assets, "js")
	outPath := filepath.Join(b.paths.Public, "assets", "js", "runtime.bundle.js")
	var parts []string
	for _, rel := range runtimeBundleSources {
		data, err := os.ReadFile(filepath.Join(jsDir, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		parts = append(parts, "/* ---- "+rel+" ---- */\n"+string(data))
	}
	content := "/* Auto-generated runtime bundle — do not edit. */\n" + strings.Join(parts, "\n")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return Stats{}, err
	}
	if prev, err := os.ReadFile(outPath); err == nil && string(prev) == content {
		return Stats{Reused: 1, Total: len(parts)}, nil
	}
	if err := os.WriteFile(outPath, []byte(content), 0o644); err != nil {
		return Stats{}, err
	}
	return Stats{Built: 1, Total: len(parts)}, nil
}

func scanReferencedMediaFromMap(rawByFile map[string]string, reportsDir string) map[string]bool {
	refs := make(map[string]bool)
	for _, content := range rawByFile {
		if !strings.Contains(content, "media/") {
			continue
		}
		for _, m := range mediaRefRe.FindAllString(content, -1) {
			refs[strings.TrimRight(m, `.,;:)`)] = true
		}
	}
	for _, f := range walkDirSorted(reportsDir) {
		ext := strings.ToLower(filepath.Ext(f))
		if ext != ".html" && ext != ".md" {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		content := string(data)
		if !strings.Contains(content, "media/") {
			continue
		}
		for _, m := range mediaRefRe.FindAllString(content, -1) {
			refs[strings.TrimRight(m, `.,;:)`)] = true
		}
	}
	return refs
}

func readMediaKeepList(root string) []string {
	data, err := os.ReadFile(filepath.Join(root, "data", "media-keep.txt"))
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		if idx := strings.IndexByte(line, '#'); idx >= 0 {
			line = line[:idx]
		}
		trimmed := strings.TrimPrefix(strings.TrimSpace(line), "./")
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func copyDir(src, dst string, filter, keepDest func(path string) bool) (Stats, error) {
	var stats Stats
	if _, err := os.Stat(src); err != nil {
		if os.IsNotExist(err) {
			return stats, nil
		}
		return stats, err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return stats, err
	}
	expected := make(map[string]bool)
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		if filter != nil && !filter(p) {
			stats.Skipped++
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		dest := filepath.Join(dst, rel)
		expected[dest] = true

		srcInfo, err := d.Info()
		if err != nil {
			return err
		}
		if dstInfo, err := os.Stat(dest); err == nil && dstInfo.Size() == srcInfo.Size() && !dstInfo.ModTime().Before(srcInfo.ModTime()) {
			stats.Reused++
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := copyFile(p, dest); err != nil {
			return err
		}
		stats.Copied++
		return nil
	})
	if err != nil {
		return stats, err
	}

	_ = filepath.WalkDir(dst, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		if expected[p] {
			return nil
		}
		if keepDest != nil && keepDest(p) {
			return nil
		}
		if err := os.Remove(p); err == nil {
			stats.Removed++
		}
		return nil
	})
	stats.Total = stats.Copied + stats.Reused
	return stats, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func walkDirSorted(root string) []string {
	var files []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		files = append(files, p)
		return nil
	})
	sort.Strings(files)
	return files
}

func relSlash(root, target string) string {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return filepath.ToSlash(target)
	}
	return filepath.ToSlash(rel)
}

func countPageFiles(files []string) int {
	n := 0
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f))
		if ext == ".md" || ext == ".html" {
			n++
		}
	}
	return n
}

func sha1Hex(data []byte) string {
	sum := sha1.Sum(data)
	return hex.EncodeToString(sum[:])
}

func postsFingerprint(posts []Post) string {
	type fpItem struct {
		Slug          string     `json:"slug"`
		Title         string     `json:"title"`
		Description   string     `json:"description"`
		Tags          []string   `json:"tags"`
		CategoryPath  []string   `json:"categoryPath"`
		CategoryPaths [][]string `json:"categoryPaths"`
		Aliases       []string   `json:"aliases"`
		Pin           bool       `json:"pin"`
		CreatedAt     string     `json:"created_at"`
		UpdatedAt     string     `json:"updated_at"`
		URL           string     `json:"url"`
	}
	items := make([]fpItem, len(posts))
	for i, p := range posts {
		items[i] = fpItem{
			Slug:          p.Slug,
			Title:         p.Title,
			Description:   p.Description,
			Tags:          p.Tags,
			CategoryPath:  p.CategoryPath,
			CategoryPaths: p.CategoryPaths,
			Aliases:       p.Aliases,
			Pin:           p.Pin,
			CreatedAt:     p.CreatedAt,
			UpdatedAt:     p.UpdatedAt,
			URL:           p.URL,
		}
	}
	raw, _ := json.Marshal(items)
	return sha1Hex(raw)
}
