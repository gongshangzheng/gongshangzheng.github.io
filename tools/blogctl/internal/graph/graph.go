package graph

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const DBVersion = 1

type PostEntry struct {
	SourcePath    string     `json:"sourcePath"`
	SourceHash    string     `json:"sourceHash"`
	LookupHash    string     `json:"lookupHash"`
	Title         string     `json:"title"`
	URL           string     `json:"url"`
	Tags          []string   `json:"tags"`
	CategoryPaths [][]string `json:"categoryPaths"`
	CreatedAt     string     `json:"created_at"`
	UpdatedAt     string     `json:"updated_at"`
	Aliases       []string   `json:"aliases"`
	Outgoing      []string   `json:"outgoing"`
	Incoming      []string   `json:"incoming"`
}

type Edge struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Type   string `json:"type"`
	Weight int    `json:"weight"`
}

type DB struct {
	Version int                  `json:"version"`
	Posts   map[string]PostEntry `json:"posts"`
	Edges   map[string]Edge      `json:"edges"`
}

type Node struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	URL           string     `json:"url"`
	CreatedAt     string     `json:"created_at"`
	UpdatedAt     string     `json:"updated_at"`
	Tags          []string   `json:"tags"`
	CategoryPaths [][]string `json:"categoryPaths"`
	Degree        int        `json:"degree"`
}

type Index struct {
	Version int    `json:"version"`
	Nodes   []Node `json:"nodes"`
	Edges   []Edge `json:"edges"`
}

type PostInput struct {
	Slug          string
	SourcePath    string
	Title         string
	URL           string
	Tags          []string
	CategoryPaths [][]string
	CreatedAt     string
	UpdatedAt     string
	Aliases       []string
}

type UpdateOptions struct {
	Force          bool
	SourceContents map[string]string
	SourceHashes   map[string]string
}

type UpdateStats struct {
	Updated int
	Reused  int
	Removed int
	Total   int
	Edges   int
}

var (
	wikiLinkRe = regexp.MustCompile(`\[\[([^\]|#]+)(?:#[^\]|]+)?(?:\|[^\]]*)?\]\]`)
	anchorRe   = regexp.MustCompile(`(?i)<a\b[^>]*\bhref=["']([^"']+\.html(?:\?[^"'#]*)?(?:#[^"']*)?)["'][^>]*>`)
	siteURLRe  = regexp.MustCompile(`(?i)^https?://gongshangzheng\.github\.io/`)
	htmlSlugRe = regexp.MustCompile(`(?i)([^/]+)\.html$`)
)

func NewDB() *DB {
	return &DB{
		Version: DBVersion,
		Posts:   make(map[string]PostEntry),
		Edges:   make(map[string]Edge),
	}
}

func Load(cachePath string) *DB {
	if cachePath == "" {
		return NewDB()
	}
	raw, err := os.ReadFile(cachePath)
	if err != nil {
		return NewDB()
	}
	var db DB
	if err := json.Unmarshal(raw, &db); err != nil || db.Version != DBVersion || db.Posts == nil || db.Edges == nil {
		return NewDB()
	}
	return &db
}

func Save(cachePath string, db *DB) error {
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cachePath, raw, 0o644)
}

func normalizeHrefToSlug(href string) string {
	clean := strings.TrimSpace(href)
	clean = siteURLRe.ReplaceAllString(clean, "")
	clean = strings.TrimPrefix(clean, "./")
	clean = strings.TrimPrefix(clean, "/")
	clean = strings.TrimPrefix(clean, "../")
	if idx := strings.IndexByte(clean, '#'); idx >= 0 {
		clean = clean[:idx]
	}
	if idx := strings.IndexByte(clean, '?'); idx >= 0 {
		clean = clean[:idx]
	}
	m := htmlSlugRe.FindStringSubmatch(clean)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func BuildPostLookup(posts []PostInput) map[string]string {
	lookup := make(map[string]string, len(posts)*2)
	for _, post := range posts {
		lookup[post.Slug] = post.Slug
		lookup[post.Title] = post.Slug
		for _, alias := range post.Aliases {
			lookup[alias] = post.Slug
		}
	}
	return lookup
}

func ExtractPostLinks(content string, lookup map[string]string, currentSlug string) []string {
	targets := make(map[string]bool)
	for _, m := range wikiLinkRe.FindAllStringSubmatch(content, -1) {
		rawTarget := strings.TrimPrefix(strings.TrimSpace(m[1]), "@")
		if targetSlug, ok := lookup[rawTarget]; ok && targetSlug != "" && targetSlug != currentSlug {
			targets[targetSlug] = true
		}
	}
	for _, m := range anchorRe.FindAllStringSubmatch(content, -1) {
		normalized := normalizeHrefToSlug(m[1])
		if targetSlug, ok := lookup[normalized]; ok && targetSlug != "" && targetSlug != currentSlug {
			targets[targetSlug] = true
		}
	}
	out := make([]string, 0, len(targets))
	for target := range targets {
		out = append(out, target)
	}
	sort.Strings(out)
	return out
}

func edgeKey(sourceSlug, targetSlug string) string {
	return sourceSlug + "->" + targetSlug
}

func removeRelatedEdges(db *DB, slug string) {
	for k, e := range db.Edges {
		if e.Source == slug || e.Target == slug {
			delete(db.Edges, k)
		}
	}
}

func removeOutgoingEdges(db *DB, slug string) {
	for k, e := range db.Edges {
		if e.Source == slug {
			delete(db.Edges, k)
		}
	}
}

func rebuildIncoming(db *DB) {
	incoming := make(map[string]map[string]bool, len(db.Posts))
	for slug := range db.Posts {
		incoming[slug] = make(map[string]bool)
	}
	for _, e := range db.Edges {
		if _, exists := db.Posts[e.Target]; exists {
			incoming[e.Target][e.Source] = true
		}
	}
	for slug, entry := range db.Posts {
		list := make([]string, 0, len(incoming[slug]))
		for src := range incoming[slug] {
			list = append(list, src)
		}
		sort.Strings(list)
		entry.Incoming = list
		db.Posts[slug] = entry
	}
}

func metadataFingerprint(entry PostEntry) string {
	payload := struct {
		SourcePath    string     `json:"sourcePath"`
		SourceHash    string     `json:"sourceHash"`
		LookupHash    string     `json:"lookupHash"`
		Title         string     `json:"title"`
		URL           string     `json:"url"`
		Tags          []string   `json:"tags"`
		CategoryPaths [][]string `json:"categoryPaths"`
		CreatedAt     string     `json:"created_at"`
		UpdatedAt     string     `json:"updated_at"`
		Aliases       []string   `json:"aliases"`
	}{
		SourcePath:    entry.SourcePath,
		SourceHash:    entry.SourceHash,
		LookupHash:    entry.LookupHash,
		Title:         entry.Title,
		URL:           entry.URL,
		Tags:          nonNilStrings(entry.Tags),
		CategoryPaths: nonNilPaths(entry.CategoryPaths),
		CreatedAt:     entry.CreatedAt,
		UpdatedAt:     entry.UpdatedAt,
		Aliases:       nonNilStrings(entry.Aliases),
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func nonNilPaths(in [][]string) [][]string {
	if in == nil {
		return [][]string{}
	}
	return in
}

func Update(existing *DB, posts []PostInput, opts UpdateOptions) (*DB, UpdateStats) {
	lookup := BuildPostLookup(posts)
	type lookupItem struct {
		Slug    string   `json:"slug"`
		Title   string   `json:"title"`
		Aliases []string `json:"aliases"`
	}
	lookupInput := make([]lookupItem, len(posts))
	for i, p := range posts {
		lookupInput[i] = lookupItem{Slug: p.Slug, Title: p.Title, Aliases: nonNilStrings(p.Aliases)}
	}
	lookupJSON, _ := json.Marshal(lookupInput)
	sum := sha1.Sum(lookupJSON)
	lookupHash := hex.EncodeToString(sum[:])

	db := existing
	if opts.Force || db == nil {
		db = NewDB()
	}

	currentSlugs := make(map[string]bool, len(posts))
	for _, p := range posts {
		currentSlugs[p.Slug] = true
	}

	var stats UpdateStats
	stats.Total = len(posts)

	for slug := range db.Posts {
		if !currentSlugs[slug] {
			delete(db.Posts, slug)
			removeRelatedEdges(db, slug)
			stats.Removed++
		}
	}

	for _, p := range posts {
		nextEntry := PostEntry{
			SourcePath:    p.SourcePath,
			SourceHash:    opts.SourceHashes[p.SourcePath],
			LookupHash:    lookupHash,
			Title:         p.Title,
			URL:           p.URL,
			Tags:          nonNilStrings(p.Tags),
			CategoryPaths: nonNilPaths(p.CategoryPaths),
			CreatedAt:     p.CreatedAt,
			UpdatedAt:     p.UpdatedAt,
			Aliases:       nonNilStrings(p.Aliases),
		}
		if prev, ok := db.Posts[p.Slug]; ok && !opts.Force && metadataFingerprint(prev) == metadataFingerprint(nextEntry) {
			stats.Reused++
			continue
		}

		outgoing := ExtractPostLinks(opts.SourceContents[p.SourcePath], lookup, p.Slug)
		removeOutgoingEdges(db, p.Slug)
		nextEntry.Outgoing = outgoing
		nextEntry.Incoming = []string{}
		db.Posts[p.Slug] = nextEntry

		for _, targetSlug := range outgoing {
			if !currentSlugs[targetSlug] {
				continue
			}
			db.Edges[edgeKey(p.Slug, targetSlug)] = Edge{
				Source: p.Slug,
				Target: targetSlug,
				Type:   "link",
				Weight: 1,
			}
		}
		stats.Updated++
	}

	rebuildIncoming(db)
	stats.Edges = len(db.Edges)
	return db, stats
}

func ExportIndex(db *DB) Index {
	slugs := make([]string, 0, len(db.Posts))
	for slug := range db.Posts {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)

	nodes := make([]Node, 0, len(slugs))
	for _, slug := range slugs {
		p := db.Posts[slug]
		nodes = append(nodes, Node{
			ID:            slug,
			Title:         p.Title,
			URL:           p.URL,
			CreatedAt:     p.CreatedAt,
			UpdatedAt:     p.UpdatedAt,
			Tags:          nonNilStrings(p.Tags),
			CategoryPaths: nonNilPaths(p.CategoryPaths),
			Degree:        len(p.Outgoing) + len(p.Incoming),
		})
	}

	keys := make([]string, 0, len(db.Edges))
	for k := range db.Edges {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	edges := make([]Edge, 0, len(keys))
	for _, k := range keys {
		edges = append(edges, db.Edges[k])
	}

	version := db.Version
	if version == 0 {
		version = DBVersion
	}
	return Index{
		Version: version,
		Nodes:   nodes,
		Edges:   edges,
	}
}

func FilterByScope(idx Index, scope string, depth int) Index {
	var parts []string
	for _, part := range strings.Split(scope, "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	kind := ""
	value := ""
	if len(parts) >= 1 {
		kind = parts[0]
	}
	if len(parts) >= 2 {
		value = parts[1]
	}

	inScope := func(node Node) bool {
		if kind == "" || value == "" {
			return true
		}
		if kind == "tags" {
			for _, t := range node.Tags {
				if t == value {
					return true
				}
			}
			return false
		}
		if kind == "categories" {
			prefix := parts[1:]
			for _, p := range node.CategoryPaths {
				if len(p) < len(prefix) {
					continue
				}
				matched := true
				for i, seg := range prefix {
					if p[i] != seg {
						matched = false
						break
					}
				}
				if matched {
					return true
				}
			}
			return false
		}
		return true
	}

	nodeByID := make(map[string]Node, len(idx.Nodes))
	scopedIDs := make(map[string]bool)
	includedIDs := make(map[string]bool)
	for _, n := range idx.Nodes {
		nodeByID[n.ID] = n
		if inScope(n) {
			scopedIDs[n.ID] = true
			includedIDs[n.ID] = true
		}
	}

	edges := make([]Edge, 0, len(idx.Edges))
	for _, e := range idx.Edges {
		srcIn := scopedIDs[e.Source]
		dstIn := scopedIDs[e.Target]
		if depth > 0 && (srcIn || dstIn) {
			includedIDs[e.Source] = true
			includedIDs[e.Target] = true
			edges = append(edges, e)
		} else if srcIn && dstIn {
			edges = append(edges, e)
		}
	}

	nodeIDs := make([]string, 0, len(includedIDs))
	for id := range includedIDs {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Strings(nodeIDs)

	nodes := make([]Node, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		if n, ok := nodeByID[id]; ok {
			nodes = append(nodes, n)
		}
	}

	version := idx.Version
	if version == 0 {
		version = DBVersion
	}
	return Index{
		Version: version,
		Nodes:   nodes,
		Edges:   edges,
	}
}
