package filequery

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gongshangzheng.github.io/tools/blogctl/internal/search"
)

func setupRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	pagesDir := filepath.Join(root, "src", "pages")
	draftsDir := filepath.Join(root, "drafts")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(draftsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	page := `---
title: KV Cache Guide
slug: kv-cache-guide
---
## 前置知识

Number formats decide cache size.

### 常见缩写

KV means key-value.

## 工作原理

The FIFO queue evicts oldest first.

## 9. 参考文献

External papers.
`
	org := `#+TITLE: Motar Draft
#+SLUG: motar-2026

* Motar Draft
* 1. 先看全局
Body one.
* 2. 方法拆解
** 2.1 解耦空间
Nested body.
** 2.2 蒸馏目标
More body.
* 3. 训练过程
Final body.
`
	if err := os.WriteFile(filepath.Join(pagesDir, "kv-cache-guide.md"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(draftsDir, "motar-2026.org"), []byte(org), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestListFiltersByScope(t *testing.T) {
	root := setupRepo(t)

	all, err := List(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(all), all)
	}

	drafts, err := List(root, []string{search.SourceDraft})
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 1 || drafts[0].Slug != "motar-2026" || drafts[0].Source != search.SourceDraft {
		t.Fatalf("unexpected draft list: %+v", drafts)
	}
}

func TestTreeRendersDirectories(t *testing.T) {
	root := setupRepo(t)
	out, err := Tree(root, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "drafts/") || !strings.Contains(out, "src/") {
		t.Fatalf("unexpected tree:\n%s", out)
	}

	limited, err := Tree(root, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	// depth 1 caps directory nesting at one level but still lists the files
	if strings.Contains(limited, "pages/") {
		t.Fatalf("depth limit failed (directory too deep):\n%s", limited)
	}
	if !strings.Contains(limited, "Motar Draft") || !strings.Contains(limited, "KV Cache Guide") {
		t.Fatalf("depth limit must keep files visible:\n%s", limited)
	}
}

func TestShowSectionsAndChapter(t *testing.T) {
	root := setupRepo(t)

	headings, entry, err := Sections(root, "motar-2026", nil)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Slug != "motar-2026" {
		t.Fatalf("unexpected entry: %+v", entry)
	}
	want := []struct {
		num  string
		text string
	}{
		{"1. ", "先看全局"},
		{"2. ", "方法拆解"},
		{"2.1 ", "解耦空间"},
		{"2.2 ", "蒸馏目标"},
		{"3. ", "训练过程"},
	}
	if len(headings) != len(want) {
		t.Fatalf("got %d headings, want %d: %+v", len(headings), len(want), headings)
	}
	for i, w := range want {
		if headings[i].Number != w.num || headings[i].Text != w.text {
			t.Fatalf("heading %d = %q %q, want %q %q", i, headings[i].Number, headings[i].Text, w.num, w.text)
		}
	}

	section, entry, err := ShowSection(root, "motar-2026", "2.1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if entry == nil || entry.Path != "drafts/motar-2026.org" {
		t.Fatalf("unexpected entry: %+v", entry)
	}
	if !strings.Contains(section, "Nested body.") || strings.Contains(section, "蒸馏目标") || strings.Contains(section, "PROPERTIES") {
		t.Fatalf("unexpected section body:\n%s", section)
	}

	// literal numbers already in the heading text are stripped; numbers are
	// recomputed positionally like the published pipeline does
	mdHeadings, _, secErr := Sections(root, "kv-cache-guide", nil)
	if secErr != nil {
		t.Fatal(secErr)
	}
	wantMD := []struct {
		num  string
		text string
	}{
		{"1. ", "前置知识"},
		{"1.1 ", "常见缩写"},
		{"2. ", "工作原理"},
		{"3. ", "参考文献"},
	}
	if len(mdHeadings) != len(wantMD) {
		t.Fatalf("got %d md headings, want %d: %+v", len(mdHeadings), len(wantMD), mdHeadings)
	}
	for i, w := range wantMD {
		if mdHeadings[i].Number != w.num || mdHeadings[i].Text != w.text {
			t.Fatalf("md heading %d = %q %q, want %q %q", i, mdHeadings[i].Number, mdHeadings[i].Text, w.num, w.text)
		}
	}

	mdSection, _, secErr := ShowSection(root, "kv-cache-guide", "2", nil)
	if secErr != nil {
		t.Fatal(secErr)
	}
	if !strings.Contains(mdSection, "FIFO queue") || strings.Contains(mdSection, "参考文献") {
		t.Fatalf("unexpected md section:\n%s", mdSection)
	}

	if _, _, err := ShowSection(root, "motar-2026", "9.9", nil); err == nil {
		t.Fatal("expected error for missing chapter")
	}
}

func TestFindAmbiguityAndScope(t *testing.T) {
	root := setupRepo(t)

	if _, err := Find(root, []string{search.SourceSlide}, "motar-2026"); err == nil {
		t.Fatal("expected error when scope excludes the file")
	}
	if _, err := Find(root, nil, "no-such-file"); err == nil {
		t.Fatal("expected error for unknown ref")
	}

	extra := filepath.Join(root, "drafts", "motar-2026.md")
	if err := os.WriteFile(extra, []byte("---\ntitle: Motar Draft\n---\nDup.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Find(root, nil, "motar-2026"); err == nil {
		t.Fatal("expected ambiguity error")
	}
	resolved, err := Find(root, []string{search.SourceDraft, search.SourceDraft}, "motar-2026")
	if err == nil {
		t.Fatalf("expected ambiguity within same scope, got %+v", resolved)
	}
	resolved, err = Find(root, []string{search.SourcePage}, "motar-2026")
	if err == nil || resolved != nil {
		t.Fatalf("page scope should not match draft, got %+v err=%v", resolved, err)
	}
}

func TestMatchChapterNumericToken(t *testing.T) {
	cases := []struct {
		num     string
		text    string
		chapter string
		want    bool
	}{
		{"2.1 ", "解耦空间", "2.1", true},
		{"2.1 ", "解耦空间", "2.1 解耦空间", true},
		{"3. ", "工作原理", "3", true},
		{"3. ", "工作原理", "4", false},
		{"2. ", "方法拆解", "2.1", false},
		{"", "参考文献", "参考文献", true},
	}
	for _, c := range cases {
		got := matchChapter(Heading{Number: c.num, Text: c.text}, c.chapter)
		if got != c.want {
			t.Fatalf("matchChapter(%q %q, %q) = %v, want %v", c.num, c.text, c.chapter, got, c.want)
		}
	}
}
