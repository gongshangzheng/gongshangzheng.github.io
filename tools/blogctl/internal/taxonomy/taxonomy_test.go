package taxonomy

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestToASCIIBaseWithNamesAndPinyin(t *testing.T) {
	names := map[string]string{
		"AI":   "ai",
		"动作识别": "action-recognition",
	}
	if got := ToASCIIBase("动作识别", names); got != "action-recognition" {
		t.Fatalf("expected action-recognition, got %q", got)
	}
	if got := ToASCIIBase("20260206113639ditokv10实验记录", names); got != "20260206113639ditokv10-shi-yan-ji-lu" {
		t.Fatalf("expected pinyin slug, got %q", got)
	}
	if got := ToASCIIBase("", names); got != "item" {
		t.Fatalf("expected item for empty input, got %q", got)
	}
}

func TestCategoryAliasParsingAndPrefixMatch(t *testing.T) {
	aliases := []string{
		"categories/AI/动作识别/宠物动作识别",
		"categories/AI/动作识别/index",
		"categories/AI/动作识别/宠物动作识别/",
		"old-slug",
	}
	paths := ExtractCategoryPaths(aliases)
	want := [][]string{{"AI", "动作识别", "宠物动作识别"}}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("got paths %v, want %v", paths, want)
	}
	if !IsHubAlias("categories/AI/动作识别/index") {
		t.Fatal("expected hub alias to be recognized")
	}
	if IsHubAlias("categories/AI/动作识别") {
		t.Fatal("expected non-hub alias to return false")
	}
	if !MatchesCategoryPrefix(paths, []string{"AI", "动作识别"}) {
		t.Fatal("expected prefix match to succeed")
	}
	if MatchesCategoryPrefix(paths, []string{"AI", "数字人"}) {
		t.Fatal("expected prefix match to fail")
	}
}

func TestEnsureTaxonomyRegistryAndUpgrade(t *testing.T) {
	dir := t.TempDir()
	regPath := filepath.Join(dir, "taxonomy-slugs.json")
	namesPath := filepath.Join(dir, "category-names.json")
	if err := os.WriteFile(namesPath, []byte(`{"动作识别":"action-recognition"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(regPath, []byte(`{"version":2,"tags":{},"categorySlugs":{"动作识别":"dong-zuo-shi-bie"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	resolver, err := EnsureTaxonomyRegistry(regPath, namesPath, []PostInput{
		{
			Tags:          []string{"注意力"},
			CategoryPaths: [][]string{{"AI", "动作识别"}},
		},
	})
	if err != nil {
		t.Fatalf("EnsureTaxonomyRegistry: %v", err)
	}
	if got := resolver.GetNameSlug("动作识别"); got != "action-recognition" {
		t.Fatalf("expected upgraded slug action-recognition, got %q", got)
	}
	if got := resolver.GetTagSlug("注意力"); got != "zhu-yi-li" {
		t.Fatalf("expected pinyin tag slug zhu-yi-li, got %q", got)
	}
	if got := resolver.NormalizeHubAlias("categories/AI/动作识别/index"); got != "categories/ai/action-recognition/index" {
		t.Fatalf("unexpected normalized hub alias: %q", got)
	}
}

func TestEnsureArticleSlugs(t *testing.T) {
	dir := t.TempDir()
	regPath := filepath.Join(dir, "article-slugs.json")
	namesPath := filepath.Join(dir, "category-names.json")

	reg, err := EnsureArticleSlugs(regPath, namesPath, []ArticleRecord{
		{SourcePath: "src/pages/hello.html", Title: "Hello"},
		{SourcePath: "src/pages/sub/hello.html", Title: "Hello 2"},
		{SourcePath: "src/pages/实验记录.html", Title: "实验记录"},
	})
	if err != nil {
		t.Fatalf("EnsureArticleSlugs: %v", err)
	}
	if got := GetArticleSlug(reg, "src/pages/hello.html"); got != "hello" {
		t.Fatalf("got %q, want hello", got)
	}
	if got := GetArticleSlug(reg, "src/pages/sub/hello.html"); got != "hello-2" {
		t.Fatalf("got %q, want hello-2", got)
	}
	if got := GetArticleSlug(reg, "src/pages/实验记录.html"); got != "shi-yan-ji-lu" {
		t.Fatalf("got %q, want shi-yan-ji-lu", got)
	}

	reg, err = EnsureArticleSlugs(regPath, namesPath, []ArticleRecord{
		{SourcePath: "src/pages/hello.html", Title: "Hello Updated"},
	})
	if err != nil {
		t.Fatalf("second EnsureArticleSlugs: %v", err)
	}
	if len(reg.Articles) != 1 || reg.Articles["src/pages/hello.html"].Title != "Hello Updated" {
		t.Fatalf("unexpected pruned registry: %+v", reg.Articles)
	}
}
