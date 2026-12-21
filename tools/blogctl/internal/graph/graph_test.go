package graph

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestGraphUpdateReuseAndScopeFilter(t *testing.T) {
	posts := []PostInput{
		{
			Slug:          "a",
			SourcePath:    "src/pages/a.html",
			Title:         "Alpha",
			URL:           "./a.html",
			Tags:          []string{"ml"},
			CategoryPaths: [][]string{{"AI", "LLM"}},
			Aliases:       []string{"alias-a"},
		},
		{
			Slug:          "b",
			SourcePath:    "src/pages/b.html",
			Title:         "Beta",
			URL:           "./b.html",
			Tags:          []string{"viz"},
			CategoryPaths: [][]string{{"Graphics"}},
		},
	}
	opts := UpdateOptions{
		SourceContents: map[string]string{
			"src/pages/a.html": `See [[Beta#sec|B]] and <a href="./a.html">self</a>`,
			"src/pages/b.html": `Back to <a href="https://gongshangzheng.github.io/a.html?x=1#top">A</a>`,
		},
		SourceHashes: map[string]string{
			"src/pages/a.html": "h1",
			"src/pages/b.html": "h2",
		},
	}

	db, stats := Update(nil, posts, opts)
	if stats.Updated != 2 || stats.Reused != 0 || stats.Removed != 0 || stats.Edges != 2 {
		t.Fatalf("unexpected initial stats: %+v", stats)
	}
	if !reflect.DeepEqual(db.Posts["a"].Outgoing, []string{"b"}) {
		t.Fatalf("unexpected outgoing for a: %v", db.Posts["a"].Outgoing)
	}
	if !reflect.DeepEqual(db.Posts["a"].Incoming, []string{"b"}) {
		t.Fatalf("unexpected incoming for a: %v", db.Posts["a"].Incoming)
	}

	cachePath := filepath.Join(t.TempDir(), "graph.json")
	if err := Save(cachePath, db); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded := Load(cachePath)
	_, stats2 := Update(loaded, posts, opts)
	if stats2.Reused != 2 || stats2.Updated != 0 {
		t.Fatalf("expected full reuse on second update, got %+v", stats2)
	}

	idx := ExportIndex(loaded)
	scoped := FilterByScope(idx, "categories/AI/LLM", 0)
	if len(scoped.Nodes) != 1 || scoped.Nodes[0].ID != "a" || len(scoped.Edges) != 0 {
		t.Fatalf("unexpected depth=0 scoped graph: %+v", scoped)
	}
	scopedDepth1 := FilterByScope(idx, "categories/AI", 1)
	if len(scopedDepth1.Nodes) != 2 || len(scopedDepth1.Edges) != 2 {
		t.Fatalf("unexpected depth=1 scoped graph: %+v", scopedDepth1)
	}
}
