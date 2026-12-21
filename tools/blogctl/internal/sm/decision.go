package sm

import (
	"fmt"
	"strings"
)

type DecisionOption struct {
	Slug       string `json:"slug"`
	Target     State  `json:"target"`
	NextActor  Actor  `json:"next_actor"`
	Escalation bool   `json:"escalation,omitempty"`
}

type DecisionPrompt struct {
	Machine  string           `json:"machine"`
	Question string           `json:"question"`
	TargetID string           `json:"target_id"`
	Actor    Actor            `json:"actor"`
	Options  []DecisionOption `json:"options"`
}

func (p *DecisionPrompt) FormatLine() string {
	slugs := make([]string, 0, len(p.Options))
	for _, opt := range p.Options {
		slugs = append(slugs, opt.Slug)
	}
	return fmt.Sprintf(
		"decision pending: %s/%s | target=%s | actor=%s | options: %s",
		p.Machine,
		p.Question,
		p.TargetID,
		p.Actor,
		strings.Join(slugs, " | "),
	)
}

func defaultDecisionFor(entity Entity, state State) *DecisionPrompt {
	switch state {
	case DraftDecision:
		return &DecisionPrompt{
			Machine:  string(KindDraft),
			Question: "lint-repair",
			TargetID: entity.UUID,
			Actor:    ActorAgent,
			Options: []DecisionOption{
				{Slug: "fix-source", Target: DraftDrafting, NextActor: ActorAgent},
				{Slug: "escalate-human", Target: DraftOutlineWait, NextActor: ActorHuman, Escalation: true},
			},
		}
	case ReportDecision:
		return &DecisionPrompt{
			Machine:  string(KindReport),
			Question: "auto-repair",
			TargetID: entity.UUID,
			Actor:    ActorAgent,
			Options: []DecisionOption{
				{Slug: "fix-content", Target: ReportEditing, NextActor: ActorAgent},
				{Slug: "auto-fix-dims", Target: ReportAuto, NextActor: ActorMachine},
				{Slug: "escalate-human", Target: ReportReviewWait, NextActor: ActorHuman, Escalation: true},
			},
		}
	default:
		return nil
	}
}

func Answer(entity Entity, actor Actor, optionSlug string) (Entity, TransitionResult, error) {
	if entity.PendingDecision == nil {
		return Entity{}, TransitionResult{}, &TransitionError{
			Code:          ErrNoPendingDecision,
			CurrentState:  entity.State,
			AllowedEvents: allowedEventNames(entity),
			Reason:        "entity has no pending decision prompt",
		}
	}
	prompt := entity.PendingDecision
	if !actorAllowed(prompt.Actor, actor) {
		return Entity{}, TransitionResult{}, &TransitionError{
			Code:          ErrActorDenied,
			CurrentState:  entity.State,
			RequiredActor: prompt.Actor,
			Reason:        fmt.Sprintf("actor %q cannot answer decision owned by %q", actor, prompt.Actor),
		}
	}
	for _, opt := range prompt.Options {
		if opt.Slug != optionSlug {
			continue
		}
		next := entity
		next.State = opt.Target
		next.Revision++
		next.PendingDecision = nil
		return next, TransitionResult{
			From:      entity.State,
			To:        next.State,
			Actor:     actor,
			NextActor: nextActorFor(next.State),
			GuidePath: GuideFor(next),
		}, nil
	}
	allowed := make([]string, 0, len(prompt.Options))
	for _, opt := range prompt.Options {
		allowed = append(allowed, opt.Slug)
	}
	return Entity{}, TransitionResult{}, &TransitionError{
		Code:          ErrInvalidOption,
		CurrentState:  entity.State,
		AllowedEvents: allowed,
		Reason:        fmt.Sprintf("unknown decision option %q", optionSlug),
	}
}
