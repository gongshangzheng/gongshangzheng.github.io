package build

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gongshangzheng.github.io/tools/blogctl/internal/taxonomy"
)

type categoryTreeData struct {
	Count   int
	Bytes   int
	Version string
	Src     string
}

type categoryTreeNodeJSON struct {
	Type     string                 `json:"type"`
	Text     string                 `json:"text"`
	Href     string                 `json:"href,omitempty"`
	Count    int                    `json:"count,omitempty"`
	Children []categoryTreeNodeJSON `json:"children,omitempty"`
}

type categoryNode struct {
	name         string
	posts        []Post
	children     map[string]*categoryNode
	depth        int
	pathSegments []string
}

var categoryVisuals = map[string]struct{ icon, tone, desc string }{
	"AI": {icon: "✦", tone: "blue", desc: "模型、系统、论文与工程实践"},
	"课程": {icon: "✧", tone: "green", desc: "课程笔记、公式推导与学习路径"},
	"数学": {icon: "◇", tone: "purple", desc: "代数、分析、概率与数学基础"},
	"历史": {icon: "◈", tone: "amber", desc: "编年叙事、文明演进与历史专题"},
	"编程": {icon: "⌁", tone: "cyan", desc: "前端、工具、算法与开发实践"},
	"杂识": {icon: "✺", tone: "rose", desc: "跨学科札记、工具与随笔"},
	"语言": {icon: "◌", tone: "teal", desc: "语言学习与二语习得材料"},
}

func buildCategoryTree(posts []Post) *categoryNode {
	root := &categoryNode{children: make(map[string]*categoryNode)}
	for _, p := range posts {
		for _, segs := range p.CategoryPaths {
			if len(segs) == 0 {
				continue
			}
			node := root
			for i, seg := range segs {
				child, ok := node.children[seg]
				if !ok {
					partial := make([]string, i+1)
					copy(partial, segs[:i+1])
					child = &categoryNode{
						name:         seg,
						children:     make(map[string]*categoryNode),
						depth:        i + 1,
						pathSegments: partial,
					}
					node.children[seg] = child
				}
				found := false
				for _, existing := range child.posts {
					if existing.Slug == p.Slug {
						found = true
						break
					}
				}
				if !found {
					child.posts = append(child.posts, p)
				}
				node = child
			}
		}
	}
	return root
}

func sortedChildNames(node *categoryNode) []string {
	names := make([]string, 0, len(node.children))
	for name := range node.children {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		ci := len(node.children[names[i]].posts)
		cj := len(node.children[names[j]].posts)
		if ci != cj {
			return ci > cj
		}
		return names[i] < names[j]
	})
	return names
}

func serializeCategoryTree(node *categoryNode, tax *taxonomy.Resolver) []categoryTreeNodeJSON {
	names := sortedChildNames(node)
	out := make([]categoryTreeNodeJSON, 0, len(names))
	for _, name := range names {
		child := node.children[name]
		children := serializeCategoryTree(child, tax)
		directPosts := make([]Post, 0)
		for _, p := range child.posts {
			isDirect := false
			for _, segs := range p.CategoryPaths {
				if len(segs) == len(child.pathSegments) {
					match := true
					for i := range segs {
						if segs[i] != child.pathSegments[i] {
							match = false
							break
						}
					}
					if match {
						isDirect = true
						break
					}
				}
			}
			if isDirect {
				directPosts = append(directPosts, p)
			}
		}
		for _, p := range sortPostsBySubID(directPosts) {
			children = append(children, categoryTreeNodeJSON{
				Type: "post",
				Text: p.Title,
				Href: "./" + p.Slug + ".html",
			})
		}
		out = append(out, categoryTreeNodeJSON{
			Type:     "folder",
			Text:     name,
			Href:     tax.PathURL(child.pathSegments),
			Count:    len(child.posts),
			Children: children,
		})
	}
	return out
}

func (b *builder) buildCategoryTreeData(posts []Post, tax *taxonomy.Resolver) (categoryTreeData, error) {
	tree := serializeCategoryTree(buildCategoryTree(posts), tax)
	raw, err := json.Marshal(tree)
	if err != nil {
		return categoryTreeData{}, err
	}
	version := sha1Hex(raw)[:10]
	if err := b.writePublic("assets/data/category-tree.json", raw); err != nil {
		return categoryTreeData{}, err
	}
	return categoryTreeData{
		Count:   len(tree),
		Bytes:   len(raw),
		Version: version,
		Src:     "assets/data/category-tree.json?v=" + version,
	}, nil
}

func sortPostsBySubID(posts []Post) []Post {
	out := make([]Post, len(posts))
	copy(out, posts)
	sort.SliceStable(out, func(i, j int) bool {
		ai, bi := out[i].SubID, out[j].SubID
		if ai != nil && bi != nil {
			return *ai < *bi
		}
		if ai != nil {
			return true
		}
		if bi != nil {
			return false
		}
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out
}

func renderPostList(posts []Post) string {
	sorted := sortPostsBySubID(posts)
	var out strings.Builder
	out.WriteString("<ul class=\"post-list\">\n")
	for _, p := range sorted {
		fmt.Fprintf(&out, "  <li><span class=\"date\">%s</span><a href=\"%s\">%s</a></li>\n",
			html.EscapeString(formatDateTime(p.CreatedAt)), html.EscapeString(p.URL), html.EscapeString(p.Title))
	}
	out.WriteString("</ul>")
	return out.String()
}

func renderSortableList(posts []Post, linkPrefix string, defaultSort string) string {
	type itemJSON struct {
		Title     string `json:"title"`
		Slug      string `json:"slug"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
		SubID     *int   `json:"sub_id"`
	}
	items := make([]itemJSON, len(posts))
	hasSubID := false
	for i, p := range posts {
		if p.SubID != nil {
			hasSubID = true
		}
		items[i] = itemJSON{
			Title:     p.Title,
			Slug:      p.Slug,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
			SubID:     p.SubID,
		}
	}
	if linkPrefix == "" {
		linkPrefix = "../"
	}
	seriesDefault := hasSubID && defaultSort == "sub_id"
	defaultField := "created_at"
	defaultDir := "desc"
	if seriesDefault {
		defaultField = "sub_id"
		defaultDir = "asc"
	}
	raw, _ := json.Marshal(items)
	id := "sortable-" + sha1Hex(raw)[:8]

	var out strings.Builder
	fmt.Fprintf(&out, `<div class="sortable-list" id="%s" data-default-field="%s" data-default-dir="%s" data-prefix="%s">`,
		id, defaultField, defaultDir, html.EscapeString(linkPrefix))
	out.WriteString(`<div class="sort-controls"><span class="label">排序：</span>`)
	if hasSubID {
		active := ""
		if seriesDefault {
			active = " active"
		}
		fmt.Fprintf(&out, `<button class="sort-btn%s" data-field="sub_id" data-dir="asc">系列顺序 ↑</button>`, active)
	}
	createdActive := " active"
	if seriesDefault {
		createdActive = ""
	}
	fmt.Fprintf(&out, `<button class="sort-btn%s" data-field="created_at" data-dir="desc">创建时间 ↓</button>`, createdActive)
	out.WriteString(`<button class="sort-btn" data-field="updated_at" data-dir="desc">更新时间 ↓</button>`)
	out.WriteString(`<button class="sort-btn" data-field="title" data-dir="asc">标题 ↑</button>`)
	out.WriteString(`</div>`)
	fmt.Fprintf(&out, `<div class="post-count">%d 篇文章</div>`, len(posts))
	out.WriteString(`<div class="post-list-container"><ul class="post-list">`)
	for _, p := range posts {
		d := p.CreatedAt
		if len(d) > 10 {
			d = d[:10]
		}
		fmt.Fprintf(&out, `<li><span class="date">%s</span><a href="%s%s.html">%s</a></li>`,
			html.EscapeString(d), html.EscapeString(linkPrefix), html.EscapeString(p.Slug), html.EscapeString(p.Title))
	}
	out.WriteString(`</ul></div></div>`)
	return out.String()
}

func (b *builder) buildPostsPage(posts []Post) error {
	content := `<div class="main-content"><div class="section"><h1 class="section-title" style="color:var(--h1-color);border-bottom:2px solid var(--accent);display:inline-block;padding-bottom:12px;margin-bottom:24px;">All Posts</h1>` +
		renderSortableList(posts, "../", "created_at") + `</div></div>`
	page := b.assemblePage(content, b.baseContext(map[string]any{
		"title":       "Posts",
		"description": "All articles",
	}))
	return b.writePublic("posts/index.html", []byte(page))
}

func resolveAliasTarget(outRel, targetHref string) string {
	target := strings.TrimSpace(targetHref)
	if target == "" {
		target = "./"
	}
	depth := strings.Count(outRel, "/")
	if depth == 0 {
		return target
	}
	if strings.HasPrefix(target, "/") || strings.HasPrefix(target, "../") || strings.Contains(target, "://") {
		return target
	}
	prefix := strings.Repeat("../", depth)
	return prefix + strings.TrimPrefix(target, "./")
}

func buildRedirectPage(targetHref, title string) string {
	escTarget := html.EscapeString(targetHref)
	jsTarget, _ := json.Marshal(targetHref)
	return fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="refresh" content="0; url=%s"><link rel="canonical" href="%s"><title>%s</title><script>location.replace(%s);</script></head><body><p>Redirecting to <a href="%s">%s</a>…</p></body></html>`,
		escTarget, escTarget, html.EscapeString(title), string(jsTarget), escTarget, escTarget)
}

func renderNestedChips(node *categoryNode, tax *taxonomy.Resolver) string {
	names := sortedChildNames(node)
	if len(names) == 0 {
		return ""
	}
	var out strings.Builder
	for _, name := range names {
		child := node.children[name]
		u := tax.PathURL(child.pathSegments)
		if child.depth == 1 {
			fmt.Fprintf(&out, `<a class="taxonomy-chip" href="%s"><span>%s</span><strong>%d</strong></a>`,
				html.EscapeString(u), html.EscapeString(name), len(child.posts))
		} else {
			fmt.Fprintf(&out, `<a class="taxonomy-chip taxonomy-chip-sm" href="%s"><span>%s</span><strong>%d</strong></a>`,
				html.EscapeString(u), html.EscapeString(name), len(child.posts))
		}
		if child.depth < 2 {
			if grand := renderNestedChips(child, tax); grand != "" {
				out.WriteString(`<div class="taxonomy-subgrid taxonomy-subgrid-nested">` + grand + `</div>`)
			}
		}
	}
	return out.String()
}

func (b *builder) buildTaxonomyPages(posts []Post, tax *taxonomy.Resolver) (Stats, error) {
	tagPages := 1
	catPages := 0
	aliasMap := make(map[string]Post)

	readBuiltPage := func(slug string) ([]byte, bool) {
		data, err := os.ReadFile(filepath.Join(b.paths.Public, slug+".html"))
		if err != nil {
			return nil, false
		}
		return data, true
	}

	for _, p := range posts {
		for _, alias := range p.Aliases {
			raw := strings.Trim(strings.TrimSpace(alias), "/")
			if raw == "" {
				continue
			}
			if taxonomy.IsHubAlias(raw) {
				aliasMap[tax.NormalizeHubAlias(raw)] = p
				aliasMap[raw] = p
				continue
			}
			if !strings.HasPrefix(raw, "categories/") && !strings.HasPrefix(raw, "tags/") {
				aliasMap[raw] = p
				norm := strings.TrimSuffix(strings.TrimLeft(raw, "/"), ".html")
				norm = strings.TrimRight(norm, "/")
				outRel := norm + "/index.html"
				if strings.HasSuffix(norm, "/index") {
					outRel = norm + ".html"
				}
				target := resolveAliasTarget(outRel, p.URL)
				if err := b.writePublic(outRel, []byte(buildRedirectPage(target, "Redirect: "+p.Title))); err != nil {
					return Stats{}, err
				}
			} else if strings.HasPrefix(raw, "tags/") {
				parts := strings.Split(raw, "/")
				if len(parts) >= 2 && parts[len(parts)-1] == "index" {
					tagSlug := tax.GetTagSlug(parts[1])
					aliasMap["tags/"+tagSlug+"/index"] = p
				}
			}
		}
	}

	tagMap := make(map[string][]Post)
	for _, p := range posts {
		for _, t := range p.Tags {
			tagMap[t] = append(tagMap[t], p)
		}
	}
	tagNames := make([]string, 0, len(tagMap))
	for t := range tagMap {
		tagNames = append(tagNames, t)
	}
	sort.Strings(tagNames)

	var tagLinks strings.Builder
	for _, t := range tagNames {
		fmt.Fprintf(&tagLinks, "<li><a href=\"%s\">%s</a> <span style=\"color:var(--text-muted);font-size:0.85rem\">(%d)</span></li>\n",
			html.EscapeString(tax.TagURL(t)), html.EscapeString(t), len(tagMap[t]))
	}
	tagIndexHTML := `<div class="main-content"><div class="section"><h1 class="section-title" style="color:var(--h1-color);border-bottom:2px solid var(--accent);display:inline-block;padding-bottom:12px;margin-bottom:24px;">Tags</h1><ul class="post-list">` +
		tagLinks.String() + `</ul></div></div>`
	if err := b.writePublic("tags/index.html", []byte(b.assemblePage(tagIndexHTML, b.baseContext(map[string]any{
		"title":       "Tags",
		"description": "All tags",
	})))); err != nil {
		return Stats{}, err
	}

	for _, tag := range tagNames {
		tagSlug := tax.GetTagSlug(tag)
		if tagSlug == "mamba" {
			continue
		}
		if aliasPost, ok := aliasMap["tags/"+tagSlug+"/index"]; ok {
			if hubData, found := readBuiltPage(aliasPost.Slug); found {
				if err := b.writePublic("tags/"+tagSlug+"/index.html", hubData); err != nil {
					return Stats{}, err
				}
				tagPages++
				continue
			}
		}
		content := `<div class="main-content"><div class="section"><h1 class="section-title" style="color:var(--h1-color);border-bottom:2px solid var(--accent);display:inline-block;padding-bottom:12px;margin-bottom:24px;">Tag: ` +
			html.EscapeString(tag) + `</h1>` + renderSortableList(tagMap[tag], "../", "created_at") +
			`<p style="margin-top:24px"><a href="./tags/index.html">&larr; All Tags</a></p></div></div>`
		page := b.assemblePage(content, b.baseContext(map[string]any{
			"title":       "Tag: " + tag,
			"description": fmt.Sprintf("Articles tagged %q", tag),
		}))
		if err := b.writePublic("tags/"+tagSlug+"/index.html", []byte(page)); err != nil {
			return Stats{}, err
		}
		tagPages++
	}

	tree := buildCategoryTree(posts)
	topNames := sortedChildNames(tree)
	totalPosts := 0
	totalSubcats := 0
	var catCards strings.Builder
	for _, name := range topNames {
		node := tree.children[name]
		totalPosts += len(node.posts)
		totalSubcats += len(node.children)
		slug := tax.GetNameSlug(name)
		visual, ok := categoryVisuals[name]
		if !ok {
			visual = struct{ icon, tone, desc string }{icon: "·", tone: "neutral", desc: "主题文章集合"}
		}
		subLinks := renderNestedChips(node, tax)
		if subLinks == "" {
			subLinks = `<span class="taxonomy-empty">暂无子分类</span>`
		}
		fmt.Fprintf(&catCards, `<article class="taxonomy-card taxonomy-tone-%s"><a class="taxonomy-card-head" href="./categories/%s/index.html"><span class="taxonomy-icon">%s</span><span class="taxonomy-title-wrap"><span class="taxonomy-title">%s</span><span class="taxonomy-desc">%s</span></span><span class="taxonomy-count"><strong>%d</strong><em>篇</em></span></a><div class="taxonomy-subgrid">%s</div></article>`+"\n",
			visual.tone, html.EscapeString(slug), visual.icon, html.EscapeString(name), visual.desc, len(node.posts), subLinks)
	}
	catIndexHTML := fmt.Sprintf(`<div class="main-content taxonomy-index"><section class="taxonomy-hero"><div><h1 class="section-title taxonomy-heading">分类</h1></div><div class="taxonomy-stats"><span><strong>%d</strong> 个分类</span><span><strong>%d</strong> 个子分类</span><span><strong>%d</strong> 篇文章</span></div></section><section class="taxonomy-grid">%s</section></div>`,
		len(topNames), totalSubcats, totalPosts, catCards.String())
	if err := b.writePublic("categories/index.html", []byte(b.assemblePage(catIndexHTML, b.baseContext(map[string]any{
		"title":       "Categories",
		"description": "All categories",
	})))); err != nil {
		return Stats{}, err
	}
	catPages++

	var buildNode func(node *categoryNode, slugPath, namePath []string) error
	buildNode = func(node *categoryNode, slugPath, namePath []string) error {
		depth := node.depth
		slugJoined := strings.Join(slugPath, "/")
		relPath := "categories/" + slugJoined + "/index.html"
		linkPrefix := strings.Repeat("../", depth+1)

		if aliasPost, ok := aliasMap["categories/"+slugJoined+"/index"]; ok {
			if hubData, found := readBuiltPage(aliasPost.Slug); found {
				if err := b.writePublic(relPath, hubData); err != nil {
					return err
				}
				catPages++
				for _, childName := range sortedChildNames(node) {
					child := node.children[childName]
					if err := buildNode(child, append(append([]string{}, slugPath...), tax.GetNameSlug(childName)), append(append([]string{}, namePath...), childName)); err != nil {
						return err
					}
				}
				return nil
			}
		}

		var direct []Post
		for _, p := range node.posts {
			for _, segs := range p.CategoryPaths {
				if len(segs) != depth {
					continue
				}
				match := true
				for i, seg := range node.pathSegments {
					if segs[i] != seg {
						match = false
						break
					}
				}
				if match {
					direct = append(direct, p)
					break
				}
			}
		}

		childNames := sortedChildNames(node)
		var grouped strings.Builder
		for _, childName := range childNames {
			child := node.children[childName]
			childSlugPath := append(append([]string{}, slugPath...), tax.GetNameSlug(childName))
			childURL := "./categories/" + strings.Join(childSlugPath, "/") + "/index.html"
			fmt.Fprintf(&grouped, `<div class="section"><a class="section-title subcat-heading" href="%s" style="font-size:1.2rem;margin-top:0;">%s <span style="font-size:0.75rem;opacity:0.6;">→</span></a>%s</div>`,
				html.EscapeString(childURL), html.EscapeString(childName), renderPostList(child.posts))
		}
		if len(direct) > 0 {
			if len(childNames) > 0 {
				grouped.WriteString(`<div class="section"><h2 class="section-title" style="font-size:1.05rem;color:var(--h2-color);margin-top:0;">系列文章</h2>` + renderPostList(direct) + `</div>`)
			} else {
				grouped.WriteString(renderSortableList(sortPostsBySubID(direct), linkPrefix, "sub_id"))
			}
		}
		if grouped.Len() == 0 {
			grouped.WriteString(renderSortableList(node.posts, linkPrefix, "sub_id"))
		}

		titlePath := strings.Join(namePath, " / ")
		var backLinks strings.Builder
		if depth > 1 {
			fmt.Fprintf(&backLinks, `<p style="margin-top:24px"><a href="../index.html">&larr; Back to %s</a></p>`, html.EscapeString(namePath[len(namePath)-2]))
		}
		margin := "24px"
		if depth > 1 {
			margin = "8px"
		}
		fmt.Fprintf(&backLinks, `<p style="margin-top:%s"><a href="%scategories/index.html">&larr; All Categories</a></p>`, margin, strings.Repeat("../", depth))

		content := fmt.Sprintf(`<div class="main-content"><div class="section"><h1 class="section-title" style="color:var(--h1-color);border-bottom:2px solid var(--accent);display:inline-block;padding-bottom:12px;margin-bottom:24px;">Category: %s</h1>%s%s</div></div>`,
			html.EscapeString(titlePath), backLinks.String(), grouped.String())
		page := b.assemblePage(content, b.baseContext(map[string]any{
			"title":       "Category: " + titlePath,
			"description": fmt.Sprintf("Articles in %q", titlePath),
		}))
		if err := b.writePublic(relPath, []byte(page)); err != nil {
			return err
		}
		catPages++

		for _, childName := range childNames {
			child := node.children[childName]
			if err := buildNode(child, append(append([]string{}, slugPath...), tax.GetNameSlug(childName)), append(append([]string{}, namePath...), childName)); err != nil {
				return err
			}
		}
		return nil
	}

	for _, name := range topNames {
		node := tree.children[name]
		if err := buildNode(node, []string{tax.GetNameSlug(name)}, []string{name}); err != nil {
			return Stats{}, err
		}
	}

	total := tagPages + catPages
	return Stats{Built: total, Total: total}, nil
}

func (b *builder) buildSearchIndex(posts []Post) (int, error) {
	type entry struct {
		Title         string     `json:"title"`
		Description   string     `json:"description"`
		CreatedAt     string     `json:"created_at"`
		Tags          []string   `json:"tags"`
		CategoryPath  []string   `json:"categoryPath"`
		CategoryPaths [][]string `json:"categoryPaths"`
		SubID         *int       `json:"sub_id"`
		Aliases       []string   `json:"aliases"`
		URL           string     `json:"url"`
	}
	items := make([]entry, len(posts))
	for i, p := range posts {
		catPath := p.CategoryPath
		if catPath == nil {
			catPath = []string{}
		}
		catPaths := p.CategoryPaths
		if catPaths == nil {
			catPaths = [][]string{}
		}
		tags := p.Tags
		if tags == nil {
			tags = []string{}
		}
		aliases := p.Aliases
		if aliases == nil {
			aliases = []string{}
		}
		items[i] = entry{
			Title:         p.Title,
			Description:   p.Description,
			CreatedAt:     p.CreatedAt,
			Tags:          tags,
			CategoryPath:  catPath,
			CategoryPaths: catPaths,
			SubID:         p.SubID,
			Aliases:       aliases,
			URL:           strings.TrimPrefix(p.URL, "./"),
		}
	}
	raw, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return 0, err
	}
	if err := b.writePublic("search-index.json", raw); err != nil {
		return 0, err
	}
	return len(items), nil
}

func djb2Hash(s string) int {
	h := 5381
	for i := 0; i < len(s); i++ {
		h = ((h << 5) + h) + int(s[i])
		h &= 0x7FFFFFFF
	}
	return h
}

func (b *builder) buildPostIndex(posts []Post) (int, error) {
	sorted := sortPostsBySubID(posts)
	type entry struct {
		ID        int    `json:"id"`
		Title     string `json:"title"`
		Slug      string `json:"slug"`
		SubID     *int   `json:"sub_id"`
		Pin       bool   `json:"pin"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}
	items := make([]entry, len(sorted))
	for i, p := range sorted {
		items[i] = entry{
			ID:        djb2Hash(p.Slug),
			Title:     p.Title,
			Slug:      p.Slug,
			SubID:     p.SubID,
			Pin:       p.Pin,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		}
	}
	raw, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return 0, err
	}
	if err := b.writePublic("post-index.json", raw); err != nil {
		return 0, err
	}
	return len(items), nil
}

func toRFC822(dateStr string) string {
	if dateStr == "" {
		return time.Now().UTC().Format(time.RFC1123Z)
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return t.UTC().Format(time.RFC1123Z)
		}
	}
	return time.Now().UTC().Format(time.RFC1123Z)
}

func escapeXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

func (b *builder) buildRSS(posts []Post) (int, error) {
	maxItems := 25
	if len(posts) < maxItems {
		maxItems = len(posts)
	}
	subset := posts[:maxItems]
	siteURL := strings.TrimRight(b.cfg.Site.URL, "/")

	var items strings.Builder
	for _, p := range subset {
		link := siteURL + "/" + p.Slug + ".html"
		items.WriteString("  <item>\n")
		fmt.Fprintf(&items, "    <title>%s</title>\n", escapeXML(p.Title))
		fmt.Fprintf(&items, "    <link>%s</link>\n", escapeXML(link))
		fmt.Fprintf(&items, "    <guid isPermaLink=\"true\">%s</guid>\n", escapeXML(link))
		if p.Description != "" {
			fmt.Fprintf(&items, "    <description>%s</description>\n", escapeXML(p.Description))
		}
		fmt.Fprintf(&items, "    <pubDate>%s</pubDate>\n", toRFC822(p.CreatedAt))
		fmt.Fprintf(&items, "    <author>%s</author>\n", escapeXML(b.cfg.Site.Author))
		for _, t := range p.Tags {
			fmt.Fprintf(&items, "    <category>%s</category>\n", escapeXML(t))
		}
		items.WriteString("  </item>\n")
	}

	rss := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>%s</title>
    <link>%s</link>
    <description>%s</description>
    <language>zh-CN</language>
    <managingEditor>%s</managingEditor>
    <webMaster>%s</webMaster>
    <lastBuildDate>%s</lastBuildDate>
    <generator>gongshangzheng.github.io</generator>
    <atom:link href="%s/rss.xml" rel="self" type="application/rss+xml"/>
%s  </channel>
</rss>`,
		escapeXML(b.cfg.Site.Title),
		escapeXML(siteURL),
		escapeXML(b.cfg.Site.Description),
		escapeXML(b.cfg.Site.Author),
		escapeXML(b.cfg.Site.Author),
		time.Now().UTC().Format(time.RFC1123Z),
		escapeXML(siteURL),
		items.String(),
	)

	if err := b.writePublic("rss.xml", []byte(rss)); err != nil {
		return 0, err
	}
	if err := b.writePublic("feed.xml", []byte(rss)); err != nil {
		return 0, err
	}
	return len(subset), nil
}
