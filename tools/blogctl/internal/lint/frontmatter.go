package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

type Finding struct {
	Severity Severity `json:"severity"`
	Rule     string   `json:"rule"`
	Path     string   `json:"path"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
}

const DefaultSubIDStep = 10

var (
	frontmatterBlockRe = regexp.MustCompile(`(?s)^---\n(.*?)\n---`)
	fmTitleRe          = regexp.MustCompile(`(?m)^title:\s*["']?(.+?)["']?\s*$`)
	fmSubIDRe          = regexp.MustCompile(`(?m)^sub_id:\s*(\d+)`)
	fmAliasesInlineRe  = regexp.MustCompile(`(?ms)^aliases:\s*\[(.*?)\]`)
	fmAliasesMultiRe   = regexp.MustCompile(`(?m)^aliases:\s*\n((?:\s+-\s+.*\n?)+)`)
	fmAliasItemRe      = regexp.MustCompile(`(?m)-\s+["']?(.*?)["']?\s*$`)
)

type Frontmatter struct {
	Title          string
	SubID          *int
	Aliases        []string
	HasFrontmatter bool
}

type PageEntry struct {
	SubID        *int
	Filename     string
	Path         string
	Title        string
	CategoryPath string
}

type SubIDConflict struct {
	CategoryPath string
	SubID        int
	Entries      []PageEntry
}

type StepViolation struct {
	CategoryPath string
	Prev         int
	Curr         int
	Diff         int
}

type Suggestion struct {
	CategoryPath string `json:"category_path"`
	NextSubID    int    `json:"next_sub_id"`
}

func ParseFrontmatter(content string) Frontmatter {
	blockMatch := frontmatterBlockRe.FindStringSubmatch(content)
	if blockMatch == nil {
		return Frontmatter{}
	}
	fm := blockMatch[1]
	parsed := Frontmatter{HasFrontmatter: true}

	if m := fmTitleRe.FindStringSubmatch(fm); m != nil {
		parsed.Title = strings.TrimSpace(m[1])
	}

	if m := fmSubIDRe.FindStringSubmatch(fm); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			parsed.SubID = &n
		}
	}

	if m := fmAliasesInlineRe.FindStringSubmatch(fm); m != nil {
		parts := strings.Split(m[1], ",")
		aliases := make([]string, 0, len(parts))
		for _, part := range parts {
			a := strings.Trim(strings.TrimSpace(part), `"'`)
			if a != "" {
				aliases = append(aliases, a)
			}
		}
		parsed.Aliases = aliases
	} else if m := fmAliasesMultiRe.FindStringSubmatch(fm); m != nil {
		items := fmAliasItemRe.FindAllStringSubmatch(m[1], -1)
		aliases := make([]string, 0, len(items))
		for _, item := range items {
			a := strings.TrimSpace(item[1])
			if a != "" {
				aliases = append(aliases, a)
			}
		}
		parsed.Aliases = aliases
	}

	return parsed
}

func ExtractCategoryPath(aliases []string) string {
	for _, alias := range aliases {
		if strings.HasPrefix(alias, "categories/") {
			return alias
		}
	}
	return ""
}

func ScanPages(pagesDir string) (map[string][]PageEntry, error) {
	matches, err := filepath.Glob(filepath.Join(pagesDir, "*.html"))
	if err != nil {
		return nil, fmt.Errorf("glob pages dir %s: %w", pagesDir, err)
	}
	sort.Strings(matches)

	result := make(map[string][]PageEntry)
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read page %s: %w", path, err)
		}
		fm := ParseFrontmatter(string(data))
		catPath := ExtractCategoryPath(fm.Aliases)
		if catPath == "" {
			continue
		}
		title := fm.Title
		if title == "" {
			title = "(no title)"
		}
		result[catPath] = append(result[catPath], PageEntry{
			SubID:        fm.SubID,
			Filename:     filepath.Base(path),
			Path:         path,
			Title:        title,
			CategoryPath: catPath,
		})
	}
	return result, nil
}

func FindNextSubID(entries []PageEntry, step int) int {
	hasID := false
	maxID := 0
	for _, e := range entries {
		if e.SubID == nil {
			continue
		}
		if !hasID || *e.SubID > maxID {
			maxID = *e.SubID
			hasID = true
		}
	}
	if !hasID {
		return step
	}
	return ((maxID / step) + 1) * step
}

func SuggestSubIDs(pagesDir, categoryFilter string, step int) ([]Suggestion, error) {
	if step <= 0 {
		return nil, fmt.Errorf("step must be positive, got %d", step)
	}
	all, err := ScanPages(pagesDir)
	if err != nil {
		return nil, err
	}

	cats := make([]string, 0, len(all))
	for cat := range all {
		if categoryFilter != "" && !strings.Contains(cat, categoryFilter) {
			continue
		}
		if strings.HasSuffix(cat, "/index") {
			continue
		}
		cats = append(cats, cat)
	}
	sort.Strings(cats)

	suggestions := make([]Suggestion, 0, len(cats))
	for _, cat := range cats {
		suggestions = append(suggestions, Suggestion{
			CategoryPath: cat,
			NextSubID:    FindNextSubID(all[cat], step),
		})
	}
	return suggestions, nil
}

func CheckSubIDConflicts(catPath string, entries []PageEntry) []SubIDConflict {
	byID := make(map[int][]PageEntry)
	order := make([]int, 0)
	for _, e := range entries {
		if e.SubID == nil {
			continue
		}
		id := *e.SubID
		if _, exists := byID[id]; !exists {
			order = append(order, id)
		}
		byID[id] = append(byID[id], e)
	}
	sort.Ints(order)

	var conflicts []SubIDConflict
	for _, id := range order {
		if len(byID[id]) > 1 {
			conflicts = append(conflicts, SubIDConflict{
				CategoryPath: catPath,
				SubID:        id,
				Entries:      byID[id],
			})
		}
	}
	return conflicts
}

func CheckStepViolations(catPath string, entries []PageEntry, step int) []StepViolation {
	var ids []int
	for _, e := range entries {
		if e.SubID != nil {
			ids = append(ids, *e.SubID)
		}
	}
	sort.Ints(ids)

	var violations []StepViolation
	for i := 1; i < len(ids); i++ {
		diff := ids[i] - ids[i-1]
		if diff != step && diff > 0 && diff%step != 0 {
			violations = append(violations, StepViolation{
				CategoryPath: catPath,
				Prev:         ids[i-1],
				Curr:         ids[i],
				Diff:         diff,
			})
		}
	}
	return violations
}

func CheckFrontmatter(pagesDir string, step int) ([]Finding, error) {
	if step <= 0 {
		return nil, fmt.Errorf("step must be positive, got %d", step)
	}
	all, err := ScanPages(pagesDir)
	if err != nil {
		return nil, err
	}

	cats := make([]string, 0, len(all))
	for cat := range all {
		cats = append(cats, cat)
	}
	sort.Strings(cats)

	var findings []Finding
	for _, cat := range cats {
		entries := all[cat]
		for _, e := range entries {
			if e.SubID == nil {
				findings = append(findings, Finding{
					Severity: SeverityWarning,
					Rule:     "sub-id-missing",
					Path:     e.Filename,
					Message:  fmt.Sprintf("%s has no sub_id", cat),
				})
			}
		}
		for _, c := range CheckSubIDConflicts(cat, entries) {
			names := make([]string, len(c.Entries))
			for i, e := range c.Entries {
				names[i] = e.Filename
			}
			findings = append(findings, Finding{
				Severity: SeverityError,
				Rule:     "sub-id-conflict",
				Path:     c.Entries[0].Filename,
				Message:  fmt.Sprintf("%s duplicate sub_id=%d: %s", cat, c.SubID, strings.Join(names, ", ")),
			})
		}
		for _, v := range CheckStepViolations(cat, entries, step) {
			findings = append(findings, Finding{
				Severity: SeverityWarning,
				Rule:     "sub-id-step",
				Path:     cat,
				Message:  fmt.Sprintf("%s step violation: %d -> %d (diff=%d, expected multiple of %d)", cat, v.Prev, v.Curr, v.Diff, step),
			})
		}
	}
	return findings, nil
}
