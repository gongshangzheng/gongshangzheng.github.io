package ops

import (
	"fmt"
	"strings"
	"time"

	"gongshangzheng.github.io/tools/blogctl/internal/lint"
	"gongshangzheng.github.io/tools/blogctl/internal/sm"
	"gongshangzheng.github.io/tools/blogctl/internal/store"
)

const (
	StatusOK    = "ok"
	StatusError = "error"
)

type StageTiming struct {
	Name       string `json:"name"`
	DurationMs int64  `json:"duration_ms"`
	Status     string `json:"status"`
}

type StageTimer struct {
	timings []StageTiming
}

func NewStageTimer() *StageTimer {
	return &StageTimer{}
}

func (t *StageTimer) Run(name string, fn func() error) error {
	start := time.Now()
	err := fn()
	dur := time.Since(start).Milliseconds()
	status := StatusOK
	if err != nil {
		status = StatusError
	}
	t.timings = append(t.timings, StageTiming{
		Name:       name,
		DurationMs: dur,
		Status:     status,
	})
	return err
}

func (t *StageTimer) Timings() []StageTiming {
	out := make([]StageTiming, len(t.timings))
	copy(out, t.timings)
	return out
}

func (t *StageTimer) TotalMs() int64 {
	var total int64
	for _, st := range t.timings {
		total += st.DurationMs
	}
	return total
}

func CreateDraft(s *store.Store, title string) (sm.Entity, error) {
	if s == nil {
		return sm.Entity{}, fmt.Errorf("store is required")
	}
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return sm.Entity{}, fmt.Errorf("draft title is required")
	}
	return s.Create(sm.KindDraft, trimmed)
}

type LintOptions struct {
	PagesDir    string
	RepoRoot    string
	HomeDir     string
	StaticRoots []string
	SubIDStep   int
}

func RunLint(opts LintOptions) ([]lint.Finding, error) {
	var findings []lint.Finding
	if opts.PagesDir != "" {
		step := opts.SubIDStep
		if step <= 0 {
			step = lint.DefaultSubIDStep
		}
		fmFindings, err := lint.CheckFrontmatter(opts.PagesDir, step)
		if err != nil {
			return nil, fmt.Errorf("check frontmatter: %w", err)
		}
		findings = append(findings, fmFindings...)

		linkFindings, err := lint.CheckInternalLinks(opts.PagesDir, opts.StaticRoots)
		if err != nil {
			return nil, fmt.Errorf("check internal links: %w", err)
		}
		findings = append(findings, linkFindings...)
	}
	if opts.RepoRoot != "" && opts.HomeDir != "" {
		skillFindings, _, err := lint.CheckSkillPaths(opts.RepoRoot, opts.HomeDir)
		if err != nil {
			return nil, fmt.Errorf("check skill paths: %w", err)
		}
		findings = append(findings, skillFindings...)
	}
	if opts.RepoRoot != "" {
		findings = append(findings, lint.CheckAgentText(opts.RepoRoot)...)
	}
	return findings, nil
}
