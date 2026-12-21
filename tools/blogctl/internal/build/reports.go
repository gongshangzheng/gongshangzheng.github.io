package build

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gongshangzheng.github.io/tools/blogctl/internal/cache"
	"gongshangzheng.github.io/tools/blogctl/internal/frontmatter"
	"gongshangzheng.github.io/tools/blogctl/internal/syntax"
	"gongshangzheng.github.io/tools/blogctl/internal/taxonomy"
)

const (
	reportsIndexIntro = "临时报告归档：只通过链接进入，不挂在站点导航与列表里"
	reportsIndexStyle = `.report-list{list-style:none;margin:1.5rem 0;padding:0;display:flex;flex-direction:column;gap:1rem}
.report-list li{background:var(--bg-card);border:1px solid var(--border-color);border-radius:8px;padding:1rem 1.25rem}
.report-list a{color:var(--text-heading);font-weight:600;text-decoration:none}
.report-list a:hover{color:var(--accent)}
.report-list time{color:var(--text-muted);font-size:.9em;margin-left:.75rem}
.report-list p{color:var(--text-muted);margin:.5rem 0 0}`
)

type reportMeta struct {
	slug        string
	title       string
	description string
	date        string
}

var dataCanvasAttrRe = regexp.MustCompile(`data-json-canvas="([^"]+)"`)

func (b *builder) buildReports(allPosts []Post, tax *taxonomy.Resolver, categoryTreeSrc string) (Stats, error) {
	reportsDir := filepath.Join(b.paths.Src, "reports")
	entries, err := os.ReadDir(reportsDir)
	if err != nil {
		if os.IsNotExist(err) {
			if err := b.buildReportsIndex(nil); err != nil {
				return Stats{}, err
			}
			return Stats{}, nil
		}
		return Stats{}, err
	}

	var files []string
	var metas []reportMeta
	copied := 0
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		slugDir := filepath.Join(reportsDir, entry.Name())
		indexFile := filepath.Join(slugDir, "index.html")
		raw, err := os.ReadFile(indexFile)
		if err != nil {
			continue
		}
		files = append(files, indexFile)
		fm := frontmatter.Parse(string(raw)).Data
		title := frontmatter.StringField(fm, "title")
		if title == "" {
			title = frontmatter.StringField(fm, "hero_title")
		}
		if title == "" {
			title = entry.Name()
		}
		desc := frontmatter.StringField(fm, "description")
		if desc == "" {
			desc = frontmatter.StringField(fm, "hero_sub")
		}
		date := frontmatter.StringField(fm, "date")
		if len(date) > 10 {
			date = date[:10]
		}
		metas = append(metas, reportMeta{
			slug:        entry.Name(),
			title:       title,
			description: desc,
			date:        date,
		})

		for _, file := range walkDirSorted(slugDir) {
			if file == indexFile {
				continue
			}
			rel := relSlash(reportsDir, file)
			target := filepath.Join(b.paths.Public, "reports", filepath.FromSlash(rel))
			srcInfo, statErr := os.Stat(file)
			needCopy := true
			if statErr == nil {
				if dstInfo, dstErr := os.Stat(target); dstErr == nil && dstInfo.Size() == srcInfo.Size() && !dstInfo.ModTime().Before(srcInfo.ModTime()) {
					needCopy = false
				}
			}
			if needCopy {
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					return Stats{}, err
				}
				if err := copyFile(file, target); err != nil {
					return Stats{}, err
				}
				copied++
			}

			if strings.HasSuffix(strings.ToLower(file), ".canvas") {
				svgRel := "reports/" + strings.TrimSuffix(rel, filepath.Ext(rel)) + ".svg"
				svgPath := filepath.Join(b.paths.Public, filepath.FromSlash(svgRel))
				needCanvas := true
				if statErr == nil {
					if svgInfo, svgErr := os.Stat(svgPath); svgErr == nil && !svgInfo.ModTime().Before(srcInfo.ModTime()) {
						needCanvas = false
					}
				}
				if needCanvas {
					data, err := os.ReadFile(file)
					if err == nil {
						if canvas, err := syntax.ParseCanvas(data); err == nil {
							if svg, err := syntax.RenderCanvasSVG(canvas); err == nil {
								_ = b.writePublic(svgRel, []byte(svg))
							}
						}
					}
				}
			}
		}
	}

	if len(files) == 0 {
		if err := b.buildReportsIndex(metas); err != nil {
			return Stats{}, err
		}
		return Stats{Copied: copied}, nil
	}

	var changedFiles []string
	rawByFile := make(map[string]string, len(files))
	reportHashes := make(map[string]string, len(files))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return Stats{}, err
		}
		raw := string(data)
		rawByFile[f] = raw
		hash := cache.SHA1(raw)
		reportHashes[f] = hash

		outRel := "reports/" + filepath.Base(filepath.Dir(f)) + "/index.html"
		outPath := filepath.Join(b.paths.Public, filepath.FromSlash(outRel))
		var prev pageCacheEntry
		hasPrev, _ := b.cache.GetPage(f, &prev)
		_, statErr := os.Stat(outPath)
		if b.opts.Full || !hasPrev || prev.SourceHash != hash || statErr != nil {
			changedFiles = append(changedFiles, f)
		}
	}

	stats, err := b.buildArticles(articleBuildOptions{
		Files:           changedFiles,
		TotalFiles:      len(files),
		AllPosts:        allPosts,
		PostsBySource:   make(map[string]Post),
		Taxonomy:        tax,
		CategoryTreeSrc: categoryTreeSrc,
		RawByFile:       rawByFile,
		ForceArticle:    true,
		OnOutputPath: func(file string) string {
			return "reports/" + filepath.Base(filepath.Dir(file)) + "/index.html"
		},
		OnBuilt: func(file, outRel string) {
			_ = b.cache.SetPage(file, pageCacheEntry{
				SourceHash: reportHashes[file],
				Output:     outRel,
			})
		},
	})
	if err != nil {
		return Stats{}, err
	}

	for _, f := range changedFiles {
		outRel := "reports/" + filepath.Base(filepath.Dir(f)) + "/index.html"
		if err := b.prerenderReportCanvases(outRel); err != nil {
			return Stats{}, err
		}
	}

	if err := b.buildReportsIndex(metas); err != nil {
		return Stats{}, err
	}
	stats.Copied = copied
	return stats, nil
}

func (b *builder) prerenderReportCanvases(outRel string) error {
	fullPath := filepath.Join(b.paths.Public, filepath.FromSlash(outRel))
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return err
	}
	content := string(raw)
	matches := dataCanvasAttrRe.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]bool)
	dirty := false
	for _, m := range matches {
		ref := m[1]
		if seen[ref] {
			continue
		}
		seen[ref] = true
		canvasPath := filepath.Join(b.paths.Public, filepath.FromSlash(ref))
		data, err := os.ReadFile(canvasPath)
		if err != nil {
			continue
		}
		canvas, err := syntax.ParseCanvas(data)
		if err != nil {
			continue
		}
		svg, err := syntax.RenderCanvasSVG(canvas)
		if err != nil {
			continue
		}
		outline := syntax.CanvasToOutline(canvas)
		injected := fmt.Sprintf(`<div class="json-canvas-static">%s</div><noscript><pre class="json-canvas-outline" style="white-space:pre-wrap;font-size:0.9em">%s</pre></noscript>`,
			svg, html.EscapeString(outline))
		attrRe := regexp.MustCompile(`(<[^>]*data-json-canvas="` + regexp.QuoteMeta(ref) + `"[^>]*>)`)
		content = attrRe.ReplaceAllString(content, "${1}"+injected)
		dirty = true
	}
	if dirty {
		return os.WriteFile(fullPath, []byte(content), 0o644)
	}
	return nil
}

func (b *builder) buildReportsIndex(reports []reportMeta) error {
	sorted := make([]reportMeta, len(reports))
	copy(sorted, reports)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].date != sorted[j].date {
			return sorted[i].date > sorted[j].date
		}
		return sorted[i].slug > sorted[j].slug
	})

	var listHTML string
	if len(sorted) == 0 {
		listHTML = "<p>暂无报告</p>"
	} else {
		var items strings.Builder
		items.WriteString(`<ul class="report-list">`)
		for _, r := range sorted {
			fmt.Fprintf(&items, `<li><a href="reports/%s/">%s</a> <time>%s</time> <p>%s</p></li>`,
				html.EscapeString(r.slug), html.EscapeString(r.title), html.EscapeString(r.date), html.EscapeString(r.description))
		}
		items.WriteString(`</ul>`)
		listHTML = items.String()
	}

	hero := buildHero(map[string]any{
		"title":      "Reports",
		"hero_title": "Reports",
		"hero_sub":   reportsIndexIntro,
	})
	content := hero + `<div class="wrap">` + listHTML + `</div>`
	page := b.assemblePage(content, b.baseContext(map[string]any{
		"title":       "Reports",
		"description": reportsIndexIntro,
		"PAGE_STYLE":  reportsIndexStyle,
	}))
	page = strings.Replace(page, "<!-- INJECT toc_sidebar -->", "", 1)
	page = strings.Replace(page, "<!-- INJECT toc_toggle -->", "", 1)
	return b.writePublic("reports/index.html", []byte(page))
}
