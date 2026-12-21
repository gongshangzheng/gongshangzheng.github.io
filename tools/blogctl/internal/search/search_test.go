package search

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanAndSearch(t *testing.T) {
	root := t.TempDir()
	pagesDir := filepath.Join(root, "src", "pages", "ai")
	reportsDir := filepath.Join(root, "src", "reports")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(reportsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	page1 := `---
title: "Avatar Forcing Notes"
tags: [diffusion, avatar]
aliases:
  - categories/AI/数字人/论文精读
description: Streaming talking-head diffusion model.
---
Body mentioning KV cache and FIFO scheduling.
`
	page2 := `---
title: "WebP Pipeline"
slug: webp-pipeline
tags:
  - perf
  - media
categories: [Engineering, Build]
---
Pure Go media ingest using cwebp.
`
	report1 := `<!doctype html><html><head><title>Four-Stream Eval Report</title></head><body><p>Measured 91 dyads on pet GPU.</p></body></html>`

	if err := os.WriteFile(filepath.Join(pagesDir, "avatar-forcing.md"), []byte(page1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "media.md"), []byte(page2), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reportsDir, "eval.html"), []byte(report1), 0o644); err != nil {
		t.Fatal(err)
	}

	all, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("got %d results, want 3: %+v", len(all), all)
	}

	byTag, err := Search(root, Query{Tag: "DIFFUSION"})
	if err != nil {
		t.Fatal(err)
	}
	if len(byTag) != 1 || byTag[0].Slug != "avatar-forcing" {
		t.Fatalf("unexpected tag search: %+v", byTag)
	}

	byCat, err := Search(root, Query{Category: "AI/数字人"})
	if err != nil {
		t.Fatal(err)
	}
	if len(byCat) != 1 || byCat[0].Title != "Avatar Forcing Notes" {
		t.Fatalf("unexpected category search: %+v", byCat)
	}

	byKW, err := Search(root, Query{Keyword: "91 dyads"})
	if err != nil {
		t.Fatal(err)
	}
	if len(byKW) != 1 || byKW[0].Source != SourceReport || byKW[0].Title != "Four-Stream Eval Report" {
		t.Fatalf("unexpected keyword search: %+v", byKW)
	}

	if _, err := Scan(filepath.Join(root, "does-not-exist")); err == nil {
		t.Fatal("expected error for missing repo root")
	}
}
