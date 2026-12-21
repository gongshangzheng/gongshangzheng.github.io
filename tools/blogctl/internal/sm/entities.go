package sm

import "fmt"

type EntityKind string

const (
	KindDraft      EntityKind = "draft"
	KindReport     EntityKind = "report"
	KindPublishJob EntityKind = "publish_job"
	KindMediaAsset EntityKind = "media_asset"
)

type Actor string

const (
	ActorMachine Actor = "machine"
	ActorAgent   Actor = "agent"
	ActorHuman   Actor = "human"
)

type State string

const (
	DraftIdea        State = "D_Idea"
	DraftOutlining   State = "D_Outlining"
	DraftOutlineWait State = "D_OutlineWait"
	DraftDrafting    State = "D_Drafting"
	DraftChecking    State = "D_Checking"
	DraftDecision    State = "D_Decision"
	DraftReady       State = "D_Ready"
	DraftPublished   State = "D_Published"
	DraftArchived    State = "D_Archived"

	ReportEditing    State = "R_Editing"
	ReportAuto       State = "R_Auto"
	ReportDecision   State = "R_Decision"
	ReportReviewWait State = "R_ReviewWait"
	ReportVerified   State = "R_Verified"
	ReportPublished  State = "R_Published"

	PublishPreflight State = "P_Preflight"
	PublishTesting   State = "P_Testing"
	PublishAuthWait  State = "P_AuthWait"
	PublishPushed    State = "P_Pushed"
	PublishAborted   State = "P_Aborted"

	MediaRaw        State = "M_Raw"
	MediaEncoded    State = "M_Encoded"
	MediaRegistered State = "M_Registered"
	MediaRejected   State = "M_Rejected"
)

type Event string

const (
	EventSubmitResearch     Event = "submit_research"
	EventSubmitOutline      Event = "submit_outline"
	EventApproveOutline     Event = "approve_outline"
	EventRejectOutline      Event = "reject_outline"
	EventSubmitDraft        Event = "submit_draft"
	EventLintPassed         Event = "lint_passed"
	EventLintFailed         Event = "lint_failed"
	EventPublishCommitted   Event = "publish_committed"
	EventArchive            Event = "archive"
	EventSubmitReport       Event = "submit_report"
	EventAutoPassed         Event = "auto_passed"
	EventAutoFailed         Event = "auto_failed"
	EventApproveVisual      Event = "approve_visual"
	EventRequestRevision    Event = "request_revision"
	EventPreflightOK        Event = "preflight_ok"
	EventPreflightFailed    Event = "preflight_failed"
	EventChecksPassed       Event = "checks_passed"
	EventChecksFailed       Event = "checks_failed"
	EventApprovePush        Event = "approve_push"
	EventRejectPush         Event = "reject_push"
	EventEncodeOK           Event = "encode_ok"
	EventEncodeFailed       Event = "encode_failed"
	EventDimsRecorded       Event = "dims_recorded"
)

type Entity struct {
	UUID            string          `json:"uuid"`
	Kind            EntityKind      `json:"kind"`
	Title           string          `json:"title"`
	State           State           `json:"state"`
	Revision        int             `json:"revision"`
	PendingDecision *DecisionPrompt `json:"pending_decision,omitempty"`
}

func initialStateFor(kind EntityKind) (State, error) {
	switch kind {
	case KindDraft:
		return DraftIdea, nil
	case KindReport:
		return ReportEditing, nil
	case KindPublishJob:
		return PublishPreflight, nil
	case KindMediaAsset:
		return MediaRaw, nil
	default:
		return "", &TransitionError{
			Code:   ErrInvalidInput,
			Reason: fmt.Sprintf("unknown entity kind %q", kind),
		}
	}
}

func NewEntity(uuid string, kind EntityKind, title string) (Entity, error) {
	if uuid == "" {
		return Entity{}, &TransitionError{Code: ErrInvalidInput, Reason: "uuid is required"}
	}
	if title == "" {
		return Entity{}, &TransitionError{Code: ErrInvalidInput, Reason: "title is required"}
	}
	state, err := initialStateFor(kind)
	if err != nil {
		return Entity{}, err
	}
	return Entity{
		UUID:     uuid,
		Kind:     kind,
		Title:    title,
		State:    state,
		Revision: 1,
	}, nil
}

func (s State) IsTerminal() bool {
	switch s {
	case DraftPublished, DraftArchived, ReportPublished, PublishPushed, PublishAborted, MediaRegistered, MediaRejected:
		return true
	default:
		return false
	}
}
