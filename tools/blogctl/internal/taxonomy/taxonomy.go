package taxonomy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mozillazg/go-pinyin"
)

const DefaultRegistryVersion = 2

type Registry struct {
	Version       int               `json:"version"`
	Tags          map[string]string `json:"tags"`
	CategorySlugs map[string]string `json:"categorySlugs"`
}

type PostInput struct {
	Tags          []string
	CategoryPaths [][]string
}

type Resolver struct {
	Registry      *Registry
	CategoryNames map[string]string
	RegistryPath  string
}

var (
	nonSlugCharRe = regexp.MustCompile(`[^a-z0-9-]`)
	nonSlugBaseRe = regexp.MustCompile(`[^a-z0-9\s-]`)
	multiDashRe   = regexp.MustCompile(`-+`)
	sepRunRe      = regexp.MustCompile(`[\s_-]+`)
)

func newDefaultRegistry() *Registry {
	return &Registry{
		Version:       DefaultRegistryVersion,
		Tags:          make(map[string]string),
		CategorySlugs: make(map[string]string),
	}
}

func ensureRegistryMaps(reg *Registry) *Registry {
	if reg == nil {
		return newDefaultRegistry()
	}
	if reg.Version == 0 {
		reg.Version = DefaultRegistryVersion
	}
	if reg.Tags == nil {
		reg.Tags = make(map[string]string)
	}
	if reg.CategorySlugs == nil {
		reg.CategorySlugs = make(map[string]string)
	}
	return reg
}

func LoadCategoryNames(namesPath string) (map[string]string, error) {
	if namesPath == "" {
		return make(map[string]string), nil
	}
	raw, err := os.ReadFile(namesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]string), nil
		}
		return nil, fmt.Errorf("read category names %q: %w", namesPath, err)
	}
	names := make(map[string]string)
	if err := json.Unmarshal(raw, &names); err != nil {
		return nil, fmt.Errorf("parse category names %q: %w", namesPath, err)
	}
	return names, nil
}

func LoadRegistry(registryPath string) (*Registry, error) {
	if registryPath == "" {
		return newDefaultRegistry(), nil
	}
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		if os.IsNotExist(err) {
			return newDefaultRegistry(), nil
		}
		return nil, fmt.Errorf("read taxonomy registry %q: %w", registryPath, err)
	}
	var reg Registry
	if err := json.Unmarshal(raw, &reg); err != nil {
		return nil, fmt.Errorf("parse taxonomy registry %q: %w", registryPath, err)
	}
	return ensureRegistryMaps(&reg), nil
}

func SaveRegistry(registryPath string, registry *Registry) error {
	if err := os.MkdirAll(filepath.Dir(registryPath), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(ensureRegistryMaps(registry), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(registryPath, append(raw, '\n'), 0o644)
}

func HasCJK(text string) bool {
	for _, r := range text {
		if (r >= 0x3400 && r <= 0x9FFF) || (r >= 0xF900 && r <= 0xFAFF) {
			return true
		}
	}
	return false
}

func sanitizeTranslatedSlug(val string) string {
	s := strings.ToLower(strings.TrimSpace(val))
	s = nonSlugCharRe.ReplaceAllString(s, "-")
	s = multiDashRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func ToASCIIBase(text string, categoryNames map[string]string) string {
	raw := strings.TrimSpace(text)
	if raw == "" {
		return "item"
	}
	if categoryNames != nil {
		if translated, ok := categoryNames[raw]; ok && strings.TrimSpace(translated) != "" {
			if slug := sanitizeTranslatedSlug(translated); slug != "" {
				return slug
			}
			return "item"
		}
	}

	normalized := raw
	if HasCJK(raw) {
		args := pinyin.NewArgs()
		args.Style = pinyin.Normal
		var tokens []string
		var asciiBuf strings.Builder
		flushASCII := func() {
			if asciiBuf.Len() > 0 {
				tokens = append(tokens, asciiBuf.String())
				asciiBuf.Reset()
			}
		}
		for _, r := range raw {
			if py := pinyin.SinglePinyin(r, args); len(py) > 0 {
				flushASCII()
				tokens = append(tokens, py[0])
			} else {
				asciiBuf.WriteRune(r)
			}
		}
		flushASCII()
		normalized = strings.Join(tokens, " ")
	}

	slug := strings.ToLower(normalized)
	slug = nonSlugBaseRe.ReplaceAllString(slug, " ")
	slug = sepRunRe.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return "item"
	}
	return slug
}

func nextAvailableSlug(baseSlug string, used map[string]bool) string {
	if !used[baseSlug] {
		return baseSlug
	}
	for counter := 2; ; counter++ {
		candidate := fmt.Sprintf("%s-%d", baseSlug, counter)
		if !used[candidate] {
			return candidate
		}
	}
}

func EnsureEntry(m map[string]string, key string, categoryNames map[string]string) string {
	if categoryNames != nil {
		if raw, ok := categoryNames[key]; ok && strings.TrimSpace(raw) != "" {
			translated := sanitizeTranslatedSlug(raw)
			if translated != "" {
				if m[key] == translated {
					return translated
				}
				claimedBy := ""
				for k, v := range m {
					if v == translated {
						claimedBy = k
						break
					}
				}
				if claimedBy == "" || claimedBy == key {
					m[key] = translated
					return translated
				}
			}
		}
	}
	if existing := strings.TrimSpace(m[key]); existing != "" {
		return existing
	}
	used := make(map[string]bool, len(m))
	for _, v := range m {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			used[trimmed] = true
		}
	}
	slug := nextAvailableSlug(ToASCIIBase(key, categoryNames), used)
	m[key] = slug
	return slug
}

func ParseCategoryAlias(alias string) []string {
	raw := strings.Trim(strings.TrimSpace(alias), "/")
	if !strings.HasPrefix(raw, "categories/") {
		return nil
	}
	rest := strings.TrimPrefix(raw, "categories/")
	if rest == "index" || strings.HasSuffix(rest, "/index") {
		return nil
	}
	var segments []string
	for _, part := range strings.Split(rest, "/") {
		if part != "" {
			segments = append(segments, part)
		}
	}
	return segments
}

func IsHubAlias(alias string) bool {
	raw := strings.Trim(strings.TrimSpace(alias), "/")
	return raw == "categories/index" || (strings.HasPrefix(raw, "categories/") && strings.HasSuffix(raw, "/index"))
}

func ExtractCategoryPaths(aliases []string) [][]string {
	seen := make(map[string]bool)
	var paths [][]string
	for _, alias := range aliases {
		segs := ParseCategoryAlias(alias)
		if len(segs) == 0 {
			continue
		}
		keyBytes, _ := json.Marshal(segs)
		key := string(keyBytes)
		if seen[key] {
			continue
		}
		seen[key] = true
		paths = append(paths, segs)
	}
	return paths
}

func MatchesCategoryPrefix(paths [][]string, prefix []string) bool {
	for _, p := range paths {
		if len(p) < len(prefix) {
			continue
		}
		matched := true
		for i, seg := range prefix {
			if p[i] != seg {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func NewResolver(registry *Registry, categoryNames map[string]string, registryPath string) *Resolver {
	if categoryNames == nil {
		categoryNames = make(map[string]string)
	}
	return &Resolver{
		Registry:      ensureRegistryMaps(registry),
		CategoryNames: categoryNames,
		RegistryPath:  registryPath,
	}
}

func EnsureTaxonomyRegistry(registryPath, namesPath string, posts []PostInput) (*Resolver, error) {
	registry, err := LoadRegistry(registryPath)
	if err != nil {
		return nil, err
	}
	categoryNames, err := LoadCategoryNames(namesPath)
	if err != nil {
		return nil, err
	}

	mutated := false
	for _, post := range posts {
		for _, tag := range post.Tags {
			prev := registry.Tags[tag]
			next := EnsureEntry(registry.Tags, tag, categoryNames)
			if next != prev {
				mutated = true
			}
		}
		for _, catPath := range post.CategoryPaths {
			for _, seg := range catPath {
				prev := registry.CategorySlugs[seg]
				next := EnsureEntry(registry.CategorySlugs, seg, categoryNames)
				if next != prev {
					mutated = true
				}
			}
		}
	}

	_, statErr := os.Stat(registryPath)
	if registryPath != "" && (mutated || os.IsNotExist(statErr)) {
		if err := SaveRegistry(registryPath, registry); err != nil {
			return nil, err
		}
	}
	return NewResolver(registry, categoryNames, registryPath), nil
}

func (r *Resolver) GetNameSlug(name string) string {
	return EnsureEntry(r.Registry.CategorySlugs, name, r.CategoryNames)
}

func (r *Resolver) GetPathSlugs(segments []string) []string {
	slugs := make([]string, 0, len(segments))
	for _, seg := range segments {
		slugs = append(slugs, r.GetNameSlug(seg))
	}
	return slugs
}

func (r *Resolver) PathURL(segments []string) string {
	slugs := r.GetPathSlugs(segments)
	if len(slugs) == 0 {
		return "./categories/index.html"
	}
	return "./categories/" + strings.Join(slugs, "/") + "/index.html"
}

func (r *Resolver) GetTagSlug(tag string) string {
	return EnsureEntry(r.Registry.Tags, tag, r.CategoryNames)
}

func (r *Resolver) TagURL(tag string) string {
	return "./tags/" + r.GetTagSlug(tag) + "/index.html"
}

func (r *Resolver) NormalizeHubAlias(alias string) string {
	raw := strings.Trim(strings.TrimSpace(alias), "/")
	var parts []string
	for _, p := range strings.Split(raw, "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 || parts[0] != "categories" || parts[len(parts)-1] != "index" {
		return raw
	}
	if len(parts) == 2 {
		return "categories/index"
	}
	slugParts := r.GetPathSlugs(parts[1 : len(parts)-1])
	return "categories/" + strings.Join(slugParts, "/") + "/index"
}

func (r *Resolver) Save() error {
	return SaveRegistry(r.RegistryPath, r.Registry)
}
