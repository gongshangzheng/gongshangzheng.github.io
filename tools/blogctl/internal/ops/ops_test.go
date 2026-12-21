package ops

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gongshangzheng.github.io/tools/blogctl/internal/sm"
	"gongshangzheng.github.io/tools/blogctl/internal/store"
)

func TestStageTimer(t *testing.T) {
	timer := NewStageTimer()
	if err := timer.Run("ok-stage", func() error {
		time.Sleep(5 * time.Millisecond)
		return nil
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sentinel := errors.New("boom")
	if err := timer.Run("err-stage", func() error {
		return sentinel
	}); !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}

	got := timer.Timings()
	if len(got) != 2 {
		t.Fatalf("got %d timings, want 2", len(got))
	}
	if got[0].Name != "ok-stage" || got[0].Status != StatusOK || got[0].DurationMs < 0 {
		t.Fatalf("unexpected ok stage: %+v", got[0])
	}
	if got[1].Name != "err-stage" || got[1].Status != StatusError {
		t.Fatalf("unexpected err stage: %+v", got[1])
	}
	if timer.TotalMs() < got[0].DurationMs {
		t.Fatalf("total %d less than first stage %d", timer.TotalMs(), got[0].DurationMs)
	}
}

func TestCreateDraft(t *testing.T) {
	dir := t.TempDir()
	s := store.New(filepath.Join(dir, "state.json"))

	if _, err := CreateDraft(nil, "x"); err == nil {
		t.Fatal("expected error for nil store")
	}
	if _, err := CreateDraft(s, "   "); err == nil {
		t.Fatal("expected error for empty title")
	}

	entity, err := CreateDraft(s, "Plan A Media Ingest")
	if err != nil {
		t.Fatalf("CreateDraft failed: %v", err)
	}
	if entity.UUID == "" || entity.Kind != sm.KindDraft || entity.State != sm.DraftIdea || entity.Title != "Plan A Media Ingest" {
		t.Fatalf("unexpected draft entity: %+v", entity)
	}

	loaded, err := s.Get(entity.UUID)
	if err != nil {
		t.Fatalf("store.Get failed: %v", err)
	}
	if loaded.UUID != entity.UUID {
		t.Fatalf("loaded UUID %s != %s", loaded.UUID, entity.UUID)
	}
}

func TestRunLintInProcess(t *testing.T) {
	dir := t.TempDir()
	pagesDir := filepath.Join(dir, "src", "pages")
	if err := os.MkdirAll(pagesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	page := `---
title: "Broken Link Test"
sub_id: 10
aliases: [categories/AI/Test]
---
<a href="missing-page.html">bad</a>
`
	if err := os.WriteFile(filepath.Join(pagesDir, "a.html"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}

	findings, err := RunLint(LintOptions{
		PagesDir:    pagesDir,
		StaticRoots: []string{dir},
		SubIDStep:   10,
	})
	if err != nil {
		t.Fatalf("RunLint failed: %v", err)
	}
	if len(findings) == 0 {
		t.Fatal("expected at least one finding for broken internal link")
	}
}
