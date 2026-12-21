package sm

import "fmt"

type ErrorCode string

const (
	ErrInvalidInput      ErrorCode = "invalid_input"
	ErrInvalidEvent      ErrorCode = "invalid_event"
	ErrActorDenied       ErrorCode = "actor_denied"
	ErrGuardFailed       ErrorCode = "guard_failed"
	ErrDecisionPending   ErrorCode = "decision_pending"
	ErrNoPendingDecision ErrorCode = "no_pending_decision"
	ErrInvalidOption     ErrorCode = "invalid_option"
)

type TransitionError struct {
	Code          ErrorCode `json:"code"`
	CurrentState  State     `json:"current_state,omitempty"`
	Event         Event     `json:"event,omitempty"`
	RequiredActor Actor     `json:"required_actor,omitempty"`
	AllowedEvents []string  `json:"allowed_events,omitempty"`
	Reason        string    `json:"reason"`
}

func (e *TransitionError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Reason)
}

type Facts struct {
	HasSources          bool
	HasHeadings         bool
	HasReason           bool
	FileExists          bool
	ZeroErrors          bool
	ZeroErrorsAndHTTP200 bool
	PublishJobPushed    bool
	NoMissingAssets     bool
	TestsAndPerfOK      bool
	EncodeOK            bool
	DimsJSONUpdated     bool
}

type Rule struct {
	Kind      EntityKind
	From      State
	Event     Event
	To        State
	Actor     Actor
	GuardDesc string
	Check     func(Facts) bool
}

type TransitionResult struct {
	From            State           `json:"from"`
	To              State           `json:"to"`
	Event           Event           `json:"event,omitempty"`
	Actor           Actor           `json:"actor"`
	NextActor       Actor           `json:"next_actor,omitempty"`
	PendingDecision *DecisionPrompt `json:"pending_decision,omitempty"`
	GuidePath       string          `json:"guide_path,omitempty"`
}

var rules = []Rule{
	{Kind: KindDraft, From: DraftIdea, Event: EventSubmitResearch, To: DraftOutlining, Actor: ActorAgent, GuardDesc: "has_sources", Check: func(f Facts) bool { return f.HasSources }},
	{Kind: KindDraft, From: DraftOutlining, Event: EventSubmitOutline, To: DraftOutlineWait, Actor: ActorAgent, GuardDesc: "has_headings", Check: func(f Facts) bool { return f.HasHeadings }},
	{Kind: KindDraft, From: DraftOutlineWait, Event: EventApproveOutline, To: DraftDrafting, Actor: ActorHuman, GuardDesc: "always", Check: always},
	{Kind: KindDraft, From: DraftOutlineWait, Event: EventRejectOutline, To: DraftOutlining, Actor: ActorHuman, GuardDesc: "has_reason", Check: func(f Facts) bool { return f.HasReason }},
	{Kind: KindDraft, From: DraftDrafting, Event: EventSubmitDraft, To: DraftChecking, Actor: ActorAgent, GuardDesc: "file_exists", Check: func(f Facts) bool { return f.FileExists }},
	{Kind: KindDraft, From: DraftChecking, Event: EventLintPassed, To: DraftReady, Actor: ActorMachine, GuardDesc: "zero_errors", Check: func(f Facts) bool { return f.ZeroErrors }},
	{Kind: KindDraft, From: DraftChecking, Event: EventLintFailed, To: DraftDecision, Actor: ActorMachine, GuardDesc: "has_errors", Check: func(f Facts) bool { return !f.ZeroErrors }},
	{Kind: KindDraft, From: DraftReady, Event: EventPublishCommitted, To: DraftPublished, Actor: ActorMachine, GuardDesc: "publish_job_pushed", Check: func(f Facts) bool { return f.PublishJobPushed }},
	{Kind: KindDraft, From: DraftIdea, Event: EventArchive, To: DraftArchived, Actor: ActorHuman, GuardDesc: "always", Check: always},
	{Kind: KindDraft, From: DraftOutlining, Event: EventArchive, To: DraftArchived, Actor: ActorHuman, GuardDesc: "always", Check: always},
	{Kind: KindDraft, From: DraftDrafting, Event: EventArchive, To: DraftArchived, Actor: ActorHuman, GuardDesc: "always", Check: always},

	{Kind: KindReport, From: ReportEditing, Event: EventSubmitReport, To: ReportAuto, Actor: ActorAgent, GuardDesc: "file_exists", Check: func(f Facts) bool { return f.FileExists }},
	{Kind: KindReport, From: ReportAuto, Event: EventAutoPassed, To: ReportReviewWait, Actor: ActorMachine, GuardDesc: "zero_errors_and_http_200", Check: func(f Facts) bool { return f.ZeroErrorsAndHTTP200 }},
	{Kind: KindReport, From: ReportAuto, Event: EventAutoFailed, To: ReportDecision, Actor: ActorMachine, GuardDesc: "has_errors", Check: func(f Facts) bool { return !f.ZeroErrorsAndHTTP200 }},
	{Kind: KindReport, From: ReportReviewWait, Event: EventApproveVisual, To: ReportVerified, Actor: ActorHuman, GuardDesc: "always", Check: always},
	{Kind: KindReport, From: ReportReviewWait, Event: EventRequestRevision, To: ReportEditing, Actor: ActorHuman, GuardDesc: "has_reason", Check: func(f Facts) bool { return f.HasReason }},
	{Kind: KindReport, From: ReportVerified, Event: EventPublishCommitted, To: ReportPublished, Actor: ActorMachine, GuardDesc: "publish_job_pushed", Check: func(f Facts) bool { return f.PublishJobPushed }},

	{Kind: KindPublishJob, From: PublishPreflight, Event: EventPreflightOK, To: PublishTesting, Actor: ActorMachine, GuardDesc: "no_missing_assets", Check: func(f Facts) bool { return f.NoMissingAssets }},
	{Kind: KindPublishJob, From: PublishPreflight, Event: EventPreflightFailed, To: PublishAborted, Actor: ActorMachine, GuardDesc: "missing_assets", Check: func(f Facts) bool { return !f.NoMissingAssets }},
	{Kind: KindPublishJob, From: PublishTesting, Event: EventChecksPassed, To: PublishAuthWait, Actor: ActorMachine, GuardDesc: "tests_and_perf_ok", Check: func(f Facts) bool { return f.TestsAndPerfOK }},
	{Kind: KindPublishJob, From: PublishTesting, Event: EventChecksFailed, To: PublishAborted, Actor: ActorMachine, GuardDesc: "tests_or_perf_failed", Check: func(f Facts) bool { return !f.TestsAndPerfOK }},
	{Kind: KindPublishJob, From: PublishAuthWait, Event: EventApprovePush, To: PublishPushed, Actor: ActorHuman, GuardDesc: "always", Check: always},
	{Kind: KindPublishJob, From: PublishAuthWait, Event: EventRejectPush, To: PublishAborted, Actor: ActorHuman, GuardDesc: "always", Check: always},

	{Kind: KindMediaAsset, From: MediaRaw, Event: EventEncodeOK, To: MediaEncoded, Actor: ActorMachine, GuardDesc: "encode_ok", Check: func(f Facts) bool { return f.EncodeOK }},
	{Kind: KindMediaAsset, From: MediaRaw, Event: EventEncodeFailed, To: MediaRejected, Actor: ActorMachine, GuardDesc: "encode_failed", Check: func(f Facts) bool { return !f.EncodeOK }},
	{Kind: KindMediaAsset, From: MediaEncoded, Event: EventDimsRecorded, To: MediaRegistered, Actor: ActorMachine, GuardDesc: "dims_json_updated", Check: func(f Facts) bool { return f.DimsJSONUpdated }},
}

func always(Facts) bool { return true }

func actorAllowed(required Actor, actual Actor) bool {
	return required == actual
}

func AllowedTransitions(entity Entity) []Rule {
	if entity.PendingDecision != nil {
		return nil
	}
	var out []Rule
	for _, r := range rules {
		if r.Kind == entity.Kind && r.From == entity.State {
			out = append(out, r)
		}
	}
	return out
}

func allowedEventNames(entity Entity) []string {
	allowed := AllowedTransitions(entity)
	names := make([]string, 0, len(allowed))
	for _, r := range allowed {
		names = append(names, string(r.Event))
	}
	return names
}

func nextActorFor(state State) Actor {
	switch state {
	case DraftChecking, DraftReady, ReportAuto, ReportVerified, PublishPreflight, PublishTesting, MediaRaw, MediaEncoded:
		return ActorMachine
	case DraftOutlineWait, ReportReviewWait, PublishAuthWait:
		return ActorHuman
	case DraftIdea, DraftOutlining, DraftDrafting, DraftDecision, ReportEditing, ReportDecision:
		return ActorAgent
	default:
		return ""
	}
}

func NextMachineEvent(entity Entity, facts Facts) (Event, bool) {
	if entity.PendingDecision != nil {
		return "", false
	}
	for _, r := range rules {
		if r.Kind == entity.Kind && r.From == entity.State && r.Actor == ActorMachine && r.Check(facts) {
			return r.Event, true
		}
	}
	return "", false
}

func GuideFor(entity Entity) string {
	switch entity.State {
	case DraftIdea:
		return ".agents/skills/blog-rules/references/pre-generation-search.md"
	case DraftOutlining, DraftOutlineWait:
		return ".agents/skills/blog-rules/references/title-style.md"
	case DraftDrafting:
		return ".agents/skills/html-blog/references/tutorial-writing.md"
	case ReportEditing, ReportReviewWait:
		return ".agents/skills/site-report/references/writing.md"
	case DraftDecision, ReportDecision:
		return ".agents/skills/site-report/references/visualization.md"
	default:
		return ""
	}
}

func Transition(entity Entity, actor Actor, event Event, facts Facts) (Entity, TransitionResult, error) {
	if entity.PendingDecision != nil {
		return Entity{}, TransitionResult{}, &TransitionError{
			Code:          ErrDecisionPending,
			CurrentState:  entity.State,
			Event:         event,
			RequiredActor: entity.PendingDecision.Actor,
			Reason:        entity.PendingDecision.FormatLine(),
		}
	}
	for _, r := range rules {
		if r.Kind != entity.Kind || r.From != entity.State || r.Event != event {
			continue
		}
		if !actorAllowed(r.Actor, actor) {
			return Entity{}, TransitionResult{}, &TransitionError{
				Code:          ErrActorDenied,
				CurrentState:  entity.State,
				Event:         event,
				RequiredActor: r.Actor,
				Reason:        fmt.Sprintf("event %q requires actor %q, got %q", event, r.Actor, actor),
			}
		}
		if !r.Check(facts) {
			return Entity{}, TransitionResult{}, &TransitionError{
				Code:         ErrGuardFailed,
				CurrentState: entity.State,
				Event:        event,
				Reason:       fmt.Sprintf("guard %q not satisfied for event %q", r.GuardDesc, event),
			}
		}
		next := entity
		next.State = r.To
		next.Revision++
		next.PendingDecision = defaultDecisionFor(next, next.State)
		return next, TransitionResult{
			From:            entity.State,
			To:              next.State,
			Event:           event,
			Actor:           actor,
			NextActor:       nextActorFor(next.State),
			PendingDecision: next.PendingDecision,
			GuidePath:       GuideFor(next),
		}, nil
	}
	return Entity{}, TransitionResult{}, &TransitionError{
		Code:          ErrInvalidEvent,
		CurrentState:  entity.State,
		Event:         event,
		AllowedEvents: allowedEventNames(entity),
		Reason:        fmt.Sprintf("event %q is not allowed from state %q", event, entity.State),
	}
}
