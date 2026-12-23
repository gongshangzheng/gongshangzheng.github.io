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
	slidesDir := filepath.Join(root, "src", "slides")
	draftsDir := filepath.Join(root, "drafts")
	for _, d := range []string{pagesDir, reportsDir, slidesDir, draftsDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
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
	// the empty-scope search below expects no page to contain the keyword "flow"
	report1 := `<!doctype html><html><head><title>Four-Stream Eval Report</title></head><body><p>Measured 91 dyads on pet GPU.</p></body></html>`
	slide1 := `<!doctype html><html><head><title>Thesis Proposal Deck</title></head><body><p>Motion latent z flows through the decoder.</p></body></html>`
	draftOrg := `#+TITLE: Motar Draft
#+SLUG: motar-2026
#+TAGS: [数字人, Self-Forcing]

* 1. 全局背景

Distributing self-forcing across the motion latent space.
`
	draftMd := `---
title: Flow Matching Notes
tags: [notes]
---
Draft body about flow matching ODEs.
`

	if err := os.WriteFile(filepath.Join(pagesDir, "avatar-forcing.md"), []byte(page1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "media.md"), []byte(page2), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reportsDir, "eval.html"), []byte(report1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slidesDir, "proposal.html"), []byte(slide1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(draftsDir, "motar-2026.org"), []byte(draftOrg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(draftsDir, "flow-matching.md"), []byte(draftMd), 0o644); err != nil {
		t.Fatal(err)
	}

	all, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(all) != 6 {
		t.Fatalf("got %d results, want 6: %+v", len(all), all)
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

	byDraftKW, err := Search(root, Query{Keyword: "motion latent space"})
	if err != nil {
		t.Fatal(err)
	}
	if len(byDraftKW) != 1 || byDraftKW[0].Source != SourceDraft || byDraftKW[0].Slug != "motar-2026" || byDraftKW[0].Title != "Motar Draft" {
		t.Fatalf("unexpected org draft search: %+v", byDraftKW)
	}

	bySlideKW, err := Search(root, Query{Keyword: "thesis proposal"})
	if err != nil {
		t.Fatal(err)
	}
	if len(bySlideKW) != 1 || bySlideKW[0].Source != SourceSlide {
		t.Fatalf("unexpected slide search: %+v", bySlideKW)
	}

	draftOnly, err := Search(root, Query{Keyword: "flow", Scopes: []string{SourceDraft}})
	if err != nil {
		t.Fatal(err)
	}
	if len(draftOnly) != 1 || draftOnly[0].Slug != "flow-matching" {
		t.Fatalf("unexpected draft-only search: %+v", draftOnly)
	}

	nonDraft, err := Search(root, Query{Keyword: "flow", Scopes: []string{SourcePage, SourceReport}})
	if err != nil {
		t.Fatal(err)
	}
	if len(nonDraft) != 0 {
		t.Fatalf("scope filter failed: %+v", nonDraft)
	}

	if _, err := ParseScopes([]string{"blog"}); err == nil {
		t.Fatal("expected error for unknown scope")
	}

	if _, err := Scan(filepath.Join(root, "does-not-exist")); err == nil {
		t.Fatal("expected error for missing repo root")
	}
}
