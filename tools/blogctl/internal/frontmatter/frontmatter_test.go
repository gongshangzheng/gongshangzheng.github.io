package frontmatter

import (
	"reflect"
	"testing"
)

func TestParseYAMLWithMultilineAndInts(t *testing.T) {
	input := "---\r\ntitle: \"Hello World\"\r\n# comment\r\nsub_id: 3\r\norder: 12\r\ndescription: |\r\n  line one\r\n  line two\r\naliases: [categories/AI/LLM, old-slug]\r\n---\r\n<p>Body</p>\r\n"
	res := Parse(input)
	if res.Data["title"] != "Hello World" {
		t.Fatalf("unexpected title: %v", res.Data["title"])
	}
	if subID, ok := IntField(res.Data, "sub_id"); !ok || subID != 3 {
		t.Fatalf("expected sub_id 3, got %v (ok=%v)", res.Data["sub_id"], ok)
	}
	if order, ok := IntField(res.Data, "order"); !ok || order != 12 {
		t.Fatalf("expected order 12, got %v (ok=%v)", res.Data["order"], ok)
	}
	if res.Data["description"] != "line one\nline two" {
		t.Fatalf("unexpected description: %q", res.Data["description"])
	}
	gotList := ParseListField(res.Data["aliases"])
	wantList := []string{"categories/AI/LLM", "old-slug"}
	if !reflect.DeepEqual(gotList, wantList) {
		t.Fatalf("got aliases %v, want %v", gotList, wantList)
	}
	if res.Content != "<p>Body</p>\n" {
		t.Fatalf("unexpected body: %q", res.Content)
	}
}

func TestParseTOMLVariants(t *testing.T) {
	single := "+++ title = \"Single\" slug = 's1' +++\nBody"
	res := Parse(single)
	if res.Data["title"] != "Single" || res.Data["slug"] != "s1" || res.Content != "Body" {
		t.Fatalf("unexpected single-line TOML result: %+v", res)
	}

	multi := "+++\ntitle = \"Multi\"\n# ignore\ntags = [a, b]\n+++\nContent"
	res = Parse(multi)
	if res.Data["title"] != "Multi" || res.Content != "Content" {
		t.Fatalf("unexpected multi-line TOML result: %+v", res)
	}
	if got := ParseListField(res.Data["tags"]); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("unexpected tags: %v", got)
	}

	empty := "+++\n+++\nOnlyBody"
	res = Parse(empty)
	if len(res.Data) != 0 || res.Content != "OnlyBody" {
		t.Fatalf("unexpected empty TOML result: %+v", res)
	}
}

func TestRenderTemplate(t *testing.T) {
	tmpl := "<h1>{{title}}</h1>{{#nav}}<a href=\"{{url}}\">{{name}}</a>{{/nav}}{{#flag}}YES{{/flag}}{{missing}}"
	out := Render(tmpl, map[string]any{
		"title": "Home",
		"nav": []map[string]any{
			{"name": "Posts", "link": "./posts/index.html"},
		},
		"flag": true,
	})
	want := `<h1>Home</h1><a href="./posts/index.html">Posts</a>YES{{missing}}`
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}
