package sm

import (
	"errors"
	"strings"
	"testing"
)

func TestDraftHappyPathAndAutoChain(t *testing.T) {
	d, err := NewEntity("uuid-draft-1", KindDraft, "Flow Matching Notes")
	if err != nil {
		t.Fatalf("NewEntity: %v", err)
	}
	d, _, err = Transition(d, ActorAgent, EventSubmitResearch, Facts{HasSources: true})
	if err != nil || d.State != DraftOutlining {
		t.Fatalf("submit_research failed: state=%s err=%v", d.State, err)
	}
	d, _, err = Transition(d, ActorAgent, EventSubmitOutline, Facts{HasHeadings: true})
	if err != nil || d.State != DraftOutlineWait {
		t.Fatalf("submit_outline failed: state=%s err=%v", d.State, err)
	}
	if _, _, err := Transition(d, ActorAgent, EventApproveOutline, Facts{}); err == nil {
		t.Fatal("agent must not approve outline")
	}
	d, _, err = Transition(d, ActorHuman, EventApproveOutline, Facts{})
	if err != nil || d.State != DraftDrafting {
		t.Fatalf("approve_outline failed: state=%s err=%v", d.State, err)
	}
	d, _, err = Transition(d, ActorAgent, EventSubmitDraft, Facts{FileExists: true})
	if err != nil || d.State != DraftChecking {
		t.Fatalf("submit_draft failed: state=%s err=%v", d.State, err)
	}
	ev, ok := NextMachineEvent(d, Facts{ZeroErrors: true})
	if !ok || ev != EventLintPassed {
		t.Fatalf("expected machine event lint_passed, got ok=%v ev=%s", ok, ev)
	}
	d, _, err = Transition(d, ActorMachine, ev, Facts{ZeroErrors: true})
	if err != nil || d.State != DraftReady {
		t.Fatalf("lint_passed failed: state=%s err=%v", d.State, err)
	}
	d, _, err = Transition(d, ActorMachine, EventPublishCommitted, Facts{PublishJobPushed: true})
	if err != nil || d.State != DraftPublished || !d.State.IsTerminal() {
		t.Fatalf("publish_committed failed: state=%s err=%v", d.State, err)
	}
	if len(AllowedTransitions(d)) != 0 {
		t.Fatalf("terminal state must have no outgoing transitions")
	}
}

func TestUnallowedEventAndDuplicateTitles(t *testing.T) {
	a, err := NewEntity("uuid-1", KindDraft, "Same Title")
	if err != nil {
		t.Fatalf("NewEntity a: %v", err)
	}
	b, err := NewEntity("uuid-2", KindDraft, "Same Title")
	if err != nil {
		t.Fatalf("NewEntity b: %v", err)
	}
	if a.UUID == b.UUID {
		t.Fatal("entities must stay distinct by UUID")
	}
	a, _, err = Transition(a, ActorAgent, EventSubmitResearch, Facts{HasSources: true})
	if err != nil {
		t.Fatalf("submit_research: %v", err)
	}
	a, _, err = Transition(a, ActorAgent, EventSubmitOutline, Facts{HasHeadings: true})
	if err != nil {
		t.Fatalf("submit_outline: %v", err)
	}
	_, _, err = Transition(a, ActorMachine, EventPublishCommitted, Facts{PublishJobPushed: true})
	var te *TransitionError
	if !errors.As(err, &te) || te.Code != ErrInvalidEvent {
		t.Fatalf("expected invalid_event error, got %v", err)
	}
	if len(te.AllowedEvents) == 0 {
		t.Fatal("expected allowed events in rejection")
	}
}

func TestDecisionPromptAndAnswer(t *testing.T) {
	r, err := NewEntity("uuid-report-1", KindReport, "Stage C")
	if err != nil {
		t.Fatalf("NewEntity: %v", err)
	}
	r, _, err = Transition(r, ActorAgent, EventSubmitReport, Facts{FileExists: true})
	if err != nil {
		t.Fatalf("submit_report: %v", err)
	}
	r, res, err := Transition(r, ActorMachine, EventAutoFailed, Facts{ZeroErrorsAndHTTP200: false})
	if err != nil || r.State != ReportDecision || r.PendingDecision == nil {
		t.Fatalf("expected pending decision, state=%s err=%v", r.State, err)
	}
	line := res.PendingDecision.FormatLine()
	if !strings.HasPrefix(line, "decision pending: report/auto-repair | target=uuid-report-1 | actor=agent | options:") {
		t.Fatalf("unexpected prompt line: %s", line)
	}
	if _, _, err := Transition(r, ActorAgent, EventSubmitReport, Facts{FileExists: true}); err == nil {
		t.Fatal("transition must be blocked while decision is pending")
	}
	if _, _, err := Answer(r, ActorHuman, "fix-content"); err == nil {
		t.Fatal("wrong actor must be rejected for agent decision")
	}
	if _, _, err := Answer(r, ActorAgent, "unknown-opt"); err == nil {
		t.Fatal("unknown option must be rejected")
	}
	r, _, err = Answer(r, ActorAgent, "auto-fix-dims")
	if err != nil || r.State != ReportAuto || r.PendingDecision != nil {
		t.Fatalf("answer auto-fix-dims failed: state=%s err=%v", r.State, err)
	}
}

func TestPublishJobAndMediaAssetLifecycles(t *testing.T) {
	p, err := NewEntity("uuid-pub-1", KindPublishJob, "Release 1")
	if err != nil {
		t.Fatalf("NewEntity publish: %v", err)
	}
	p, _, err = Transition(p, ActorMachine, EventPreflightOK, Facts{NoMissingAssets: true})
	if err != nil || p.State != PublishTesting {
		t.Fatalf("preflight_ok failed: %s %v", p.State, err)
	}
	p, _, err = Transition(p, ActorMachine, EventChecksPassed, Facts{TestsAndPerfOK: true})
	if err != nil || p.State != PublishAuthWait {
		t.Fatalf("checks_passed failed: %s %v", p.State, err)
	}
	if _, _, err := Transition(p, ActorAgent, EventApprovePush, Facts{}); err == nil {
		t.Fatal("agent must not approve push")
	}
	p, _, err = Transition(p, ActorHuman, EventApprovePush, Facts{})
	if err != nil || p.State != PublishPushed {
		t.Fatalf("approve_push failed: %s %v", p.State, err)
	}

	m, err := NewEntity("uuid-media-1", KindMediaAsset, "fig1.webp")
	if err != nil {
		t.Fatalf("NewEntity media: %v", err)
	}
	m, _, err = Transition(m, ActorMachine, EventEncodeOK, Facts{EncodeOK: true})
	if err != nil || m.State != MediaEncoded {
		t.Fatalf("encode_ok failed: %s %v", m.State, err)
	}
	m, _, err = Transition(m, ActorMachine, EventDimsRecorded, Facts{DimsJSONUpdated: true})
	if err != nil || m.State != MediaRegistered {
		t.Fatalf("dims_recorded failed: %s %v", m.State, err)
	}
}

func TestFailFastInvalidInputs(t *testing.T) {
	if _, err := NewEntity("", KindDraft, "x"); err == nil {
		t.Fatal("empty uuid must fail")
	}
	if _, err := NewEntity("id", KindDraft, ""); err == nil {
		t.Fatal("empty title must fail")
	}
	if _, err := NewEntity("id", EntityKind("bad"), "x"); err == nil {
		t.Fatal("unknown kind must fail")
	}
}
