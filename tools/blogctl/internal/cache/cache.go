package cache

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const CacheVersion = 1

type RegistryInput struct {
	Key string
	Rel string
}

var DataRegistries = []RegistryInput{
	{Key: "taxonomyRegistryHash", Rel: "data/taxonomy-slugs.json"},
	{Key: "articleRegistryHash", Rel: "data/article-slugs.json"},
	{Key: "variantManifestHash", Rel: "data/media-variants.json"},
	{Key: "dimsManifestHash", Rel: "data/media-dims.json"},
}

type FileSignatures struct {
	Files      []string
	Hash       string
	Signatures []string
}

type CacheData struct {
	Version int                        `json:"version"`
	Pages   map[string]json.RawMessage `json:"pages"`
	Global  map[string]json.RawMessage `json:"global"`
}

type BuildCache struct {
	path string
	root string
	data CacheData
}

type GlobalsFingerprint struct {
	TemplatesHash        string `json:"templatesHash"`
	LibHash              string `json:"libHash"`
	ConfigHash           string `json:"configHash"`
	TaxonomyRegistryHash string `json:"taxonomyRegistryHash"`
	ArticleRegistryHash  string `json:"articleRegistryHash"`
	VariantManifestHash  string `json:"variantManifestHash"`
	DimsManifestHash     string `json:"dimsManifestHash"`
	Combined             string `json:"combined"`
}

func SHA1(text string) string {
	sum := sha1.Sum([]byte(text))
	return hex.EncodeToString(sum[:])
}

func HashFile(filePath string) string {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	sum := sha1.Sum(raw)
	return hex.EncodeToString(sum[:])
}

func HashFileIfExists(root, rel string) string {
	return HashFile(filepath.Join(root, filepath.FromSlash(rel)))
}

func StatSignature(filePath string) string {
	info, err := os.Stat(filePath)
	if err != nil {
		return "missing"
	}
	return fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixMilli())
}

func CollectFileSignatures(rootDir string, predicate func(path string) bool) FileSignatures {
	var files []string
	_ = filepath.WalkDir(rootDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if predicate == nil || predicate(p) {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)

	signatures := make([]string, 0, len(files))
	for _, f := range files {
		rel, err := filepath.Rel(rootDir, f)
		if err != nil {
			rel = f
		}
		signatures = append(signatures, fmt.Sprintf("%s:%s", rel, StatSignature(f)))
	}
	return FileSignatures{
		Files:      files,
		Hash:       SHA1(strings.Join(signatures, "|")),
		Signatures: signatures,
	}
}

func Open(cachePath, rootDir string) *BuildCache {
	data := CacheData{
		Version: CacheVersion,
		Pages:   make(map[string]json.RawMessage),
		Global:  make(map[string]json.RawMessage),
	}
	if raw, err := os.ReadFile(cachePath); err == nil {
		var parsed CacheData
		if err := json.Unmarshal(raw, &parsed); err == nil {
			if parsed.Pages == nil {
				parsed.Pages = make(map[string]json.RawMessage)
			}
			if parsed.Global == nil {
				parsed.Global = make(map[string]json.RawMessage)
			}
			data = parsed
		}
	}
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		absRoot = rootDir
	}
	return &BuildCache{
		path: cachePath,
		root: absRoot,
		data: data,
	}
}

func (c *BuildCache) pageKey(filePath string) string {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	rel, err := filepath.Rel(c.root, absPath)
	if err != nil {
		return filepath.ToSlash(absPath)
	}
	return filepath.ToSlash(rel)
}

func (c *BuildCache) Data() CacheData {
	return c.data
}

func (c *BuildCache) GetPageRaw(filePath string) (json.RawMessage, bool) {
	val, ok := c.data.Pages[c.pageKey(filePath)]
	return val, ok
}

func (c *BuildCache) GetPage(filePath string, out any) (bool, error) {
	raw, ok := c.GetPageRaw(filePath)
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return false, err
	}
	return true, nil
}

func (c *BuildCache) SetPage(filePath string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	c.data.Pages[c.pageKey(filePath)] = raw
	return nil
}

func (c *BuildCache) DeletePage(filePath string) {
	delete(c.data.Pages, c.pageKey(filePath))
}

func (c *BuildCache) GetGlobalRaw(key string) (json.RawMessage, bool) {
	val, ok := c.data.Global[key]
	return val, ok
}

func (c *BuildCache) GetGlobal(key string, out any) (bool, error) {
	raw, ok := c.GetGlobalRaw(key)
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return false, err
	}
	return true, nil
}

func (c *BuildCache) SetGlobal(key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	c.data.Global[key] = raw
	return nil
}

func (c *BuildCache) Save() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(c.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, raw, 0o644)
}

func BuildGlobalsFingerprint(root, templatesDir string) GlobalsFingerprint {
	if templatesDir == "" {
		templatesDir = filepath.Join(root, "src", "templates")
	}
	templatesSig := CollectFileSignatures(templatesDir, nil)
	libSig := CollectFileSignatures(filepath.Join(root, "lib"), func(p string) bool {
		return strings.HasSuffix(p, ".js")
	})
	configHash := HashFileIfExists(root, "config.json")

	regHashes := make(map[string]string, len(DataRegistries))
	for _, r := range DataRegistries {
		regHashes[r.Key] = HashFileIfExists(root, r.Rel)
	}

	fp := GlobalsFingerprint{
		TemplatesHash:        templatesSig.Hash,
		LibHash:              libSig.Hash,
		ConfigHash:           configHash,
		TaxonomyRegistryHash: regHashes["taxonomyRegistryHash"],
		ArticleRegistryHash:  regHashes["articleRegistryHash"],
		VariantManifestHash:  regHashes["variantManifestHash"],
		DimsManifestHash:     regHashes["dimsManifestHash"],
	}
	fp.Combined = SHA1(strings.Join([]string{
		fp.TemplatesHash,
		fp.LibHash,
		fp.ConfigHash,
		fp.TaxonomyRegistryHash,
		fp.ArticleRegistryHash,
		fp.VariantManifestHash,
		fp.DimsManifestHash,
	}, "|"))
	return fp
}
