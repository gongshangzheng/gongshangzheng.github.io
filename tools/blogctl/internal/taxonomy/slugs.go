package taxonomy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const DefaultArticleRegistryVersion = 1

type ArticleSlugEntry struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

type ArticleRegistry struct {
	Version  int                         `json:"version"`
	Articles map[string]ArticleSlugEntry `json:"articles"`
}

type ArticleRecord struct {
	SourcePath string
	Title      string
}

func newDefaultArticleRegistry() *ArticleRegistry {
	return &ArticleRegistry{
		Version:  DefaultArticleRegistryVersion,
		Articles: make(map[string]ArticleSlugEntry),
	}
}

func LoadArticleRegistry(registryPath string) (*ArticleRegistry, error) {
	if registryPath == "" {
		return newDefaultArticleRegistry(), nil
	}
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		if os.IsNotExist(err) {
			return newDefaultArticleRegistry(), nil
		}
		return nil, fmt.Errorf("read article registry %q: %w", registryPath, err)
	}
	var reg ArticleRegistry
	if err := json.Unmarshal(raw, &reg); err != nil {
		return nil, fmt.Errorf("parse article registry %q: %w", registryPath, err)
	}
	if reg.Version == 0 {
		reg.Version = DefaultArticleRegistryVersion
	}
	if reg.Articles == nil {
		reg.Articles = make(map[string]ArticleSlugEntry)
	}
	return &reg, nil
}

func SaveArticleRegistry(registryPath string, registry *ArticleRegistry) error {
	if registry == nil {
		registry = newDefaultArticleRegistry()
	}
	if registry.Version == 0 {
		registry.Version = DefaultArticleRegistryVersion
	}
	if registry.Articles == nil {
		registry.Articles = make(map[string]ArticleSlugEntry)
	}
	if err := os.MkdirAll(filepath.Dir(registryPath), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(registryPath, append(raw, '\n'), 0o644)
}

func isPureASCII(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7E {
			return false
		}
	}
	return true
}

func EnsureArticleSlugs(registryPath, namesPath string, records []ArticleRecord) (*ArticleRegistry, error) {
	registry, err := LoadArticleRegistry(registryPath)
	if err != nil {
		return nil, err
	}
	categoryNames, err := LoadCategoryNames(namesPath)
	if err != nil {
		return nil, err
	}

	mutated := false
	active := make(map[string]bool, len(records))
	for _, rec := range records {
		if strings.TrimSpace(rec.SourcePath) != "" {
			active[rec.SourcePath] = true
		}
	}

	for sourcePath := range registry.Articles {
		if !active[sourcePath] {
			delete(registry.Articles, sourcePath)
			mutated = true
		}
	}

	used := make(map[string]bool, len(registry.Articles))
	for _, entry := range registry.Articles {
		if trimmed := strings.TrimSpace(entry.Slug); trimmed != "" {
			used[trimmed] = true
		}
	}

	for _, rec := range records {
		if rec.SourcePath == "" {
			continue
		}
		title := strings.TrimSpace(rec.Title)
		if title == "" {
			title = "untitled"
		}
		if existing, ok := registry.Articles[rec.SourcePath]; ok && strings.TrimSpace(existing.Slug) != "" {
			if existing.Title != title {
				existing.Title = title
				registry.Articles[rec.SourcePath] = existing
				mutated = true
			}
			continue
		}

		base := filepath.Base(rec.SourcePath)
		ext := filepath.Ext(base)
		baseName := strings.TrimSuffix(base, ext)
		slugBase := baseName
		if !isPureASCII(baseName) {
			slugBase = ToASCIIBase(baseName, categoryNames)
		}
		slug := nextAvailableSlug(slugBase, used)
		used[slug] = true
		registry.Articles[rec.SourcePath] = ArticleSlugEntry{
			Title: title,
			Slug:  slug,
		}
		mutated = true
	}

	_, statErr := os.Stat(registryPath)
	if registryPath != "" && (mutated || os.IsNotExist(statErr)) {
		if err := SaveArticleRegistry(registryPath, registry); err != nil {
			return nil, err
		}
	}
	return registry, nil
}

func GetArticleSlug(registry *ArticleRegistry, sourcePath string) string {
	if registry == nil || registry.Articles == nil {
		return ""
	}
	return registry.Articles[sourcePath].Slug
}
