package disclosure

import (
	"fmt"
	"strings"

	"gongshangzheng.github.io/tools/blogctl/internal/sm"
)

type AllowedEvent struct {
	Event sm.Event `json:"event"`
	To    sm.State `json:"to"`
	Actor sm.Actor `json:"actor"`
	Guard string   `json:"guard"`
}

type InspectView struct {
	UUID            string             `json:"uuid"`
	Kind            sm.EntityKind      `json:"kind"`
	Title           string             `json:"title"`
	State           sm.State           `json:"state"`
	Revision        int                `json:"revision"`
	Terminal        bool               `json:"terminal"`
	PendingActor    sm.Actor           `json:"pending_actor,omitempty"`
	AllowedEvents   []AllowedEvent     `json:"allowed_events,omitempty"`
	PendingDecision *sm.DecisionPrompt `json:"pending_decision,omitempty"`
	DecisionLine    string             `json:"decision_line,omitempty"`
	GuidePath       string             `json:"guide_path,omitempty"`
}

func BuildInspect(entity sm.Entity) InspectView {
	view := InspectView{
		UUID:            entity.UUID,
		Kind:            entity.Kind,
		Title:           entity.Title,
		State:           entity.State,
		Revision:        entity.Revision,
		Terminal:        entity.State.IsTerminal(),
		PendingDecision: entity.PendingDecision,
		GuidePath:       sm.GuideFor(entity),
	}
	if entity.PendingDecision != nil {
		view.PendingActor = entity.PendingDecision.Actor
		view.DecisionLine = entity.PendingDecision.FormatLine()
		return view
	}
	rules := sm.AllowedTransitions(entity)
	if len(rules) > 0 {
		view.PendingActor = rules[0].Actor
		view.AllowedEvents = make([]AllowedEvent, 0, len(rules))
		for _, r := range rules {
			view.AllowedEvents = append(view.AllowedEvents, AllowedEvent{
				Event: r.Event,
				To:    r.To,
				Actor: r.Actor,
				Guard: r.GuardDesc,
			})
		}
	}
	return view
}

func FormatInspect(view InspectView) string {
	var b strings.Builder
	fmt.Fprintf(&b, "entity: %s (%s) %q\n", view.UUID, view.Kind, view.Title)
	fmt.Fprintf(&b, "state: %s (rev=%d", view.State, view.Revision)
	if view.Terminal {
		b.WriteString(", terminal")
	}
	b.WriteString(")\n")
	if view.DecisionLine != "" {
		b.WriteString(view.DecisionLine)
		b.WriteByte('\n')
	} else if len(view.AllowedEvents) > 0 {
		fmt.Fprintf(&b, "pending_actor: %s\n", view.PendingActor)
		b.WriteString("allowed_events:\n")
		for _, ev := range view.AllowedEvents {
			fmt.Fprintf(&b, "  - %s -> %s (actor=%s, guard=%s)\n", ev.Event, ev.To, ev.Actor, ev.Guard)
		}
	}
	if view.GuidePath != "" {
		fmt.Fprintf(&b, "guide: %s\n", view.GuidePath)
	}
	return b.String()
}

func SkillManual() string {
	return `blogctl — Blog state-machine operations CLI

Commands:
  blogctl --skill
  blogctl create --kind <draft|report|publish_job|media_asset> --title <title> [--store <path>] [--json]
  blogctl list [--store <path>] [--json]
  blogctl inspect <uuid> [--store <path>] [--json]
  blogctl transition <uuid> <event> --actor <machine|agent|human> [--fact key=true|false,...] [--store <path>] [--json]
  blogctl answer <uuid> <option-slug> --actor <agent|human> [--store <path>] [--json]
  blogctl draft create --title <title> [--store <path>] [--json]
  blogctl lint [--root <dir>] [--file <path>] [--perf] [--json]
  blogctl media ingest <src> --out-dir <dir> [--dims <path>] [--key <rel>] [--json]
  blogctl render mermaid <html-file> --cache-dir <dir> [--out <file>] [--mmdc <bin>] [--json]
  blogctl search [--root <dir>] [--query <q>] [--tag <t>] [--category <c>] [--json]
  blogctl serve [--dir <public>] [--addr <host:port>]

Contract:
- State decisions belong to the closed state machine; never edit state files by hand.
- Use inspect (read-only) before acting; it returns only the current state, pending actor, allowed events (or one decision pending line), and one guide path.
- Answer branch prompts only with an allowed option slug and the matching actor.
- Invalid states, actors, guards, and unknown options fail explicitly with non-zero exit status.
`
}
