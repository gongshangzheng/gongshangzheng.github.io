package store

import (
	"os"
	"path/filepath"
	"testing"

	"gongshangzheng.github.io/tools/blogctl/internal/sm"
)

func TestStoreLifecycleAndEvidence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := New(path)

	d1, err := s.Create(sm.KindDraft, "Same Title")
	if err != nil {
		t.Fatalf("Create d1: %v", err)
	}
	d2, err := s.Create(sm.KindDraft, "Same Title")
	if err != nil {
		t.Fatalf("Create d2: %v", err)
	}
	if d1.UUID == d2.UUID {
		t.Fatal("expected distinct UUIDs")
	}

	next, _, err := s.ApplyTransition(d1.UUID, sm.ActorAgent, sm.EventSubmitResearch, sm.Facts{HasSources: true})
	if err != nil || next.State != sm.DraftOutlining || next.Revision != 2 {
		t.Fatalf("ApplyTransition failed: state=%s rev=%d err=%v", next.State, next.Revision, err)
	}

	snap, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(snap.Evidence) != 1 || snap.Evidence[0].EntityUUID != d1.UUID {
		t.Fatalf("expected 1 evidence entry for d1, got %+v", snap.Evidence)
	}

	list, err := s.List()
	if err != nil || len(list) != 2 {
		t.Fatalf("List: len=%d err=%v", len(list), err)
	}

	if _, err := s.Get("missing-id"); err == nil {
		t.Fatal("expected error for missing entity")
	}
}

func TestStoreRejectsUnsupportedFormatVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"format_version":99,"entities":{},"evidence":[]}`), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := New(path).Load(); err == nil {
		t.Fatal("expected format_version error")
	}
}
