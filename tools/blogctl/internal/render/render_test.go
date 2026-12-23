package render

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type countingRenderer struct {
	calls int
}

func (r *countingRenderer) Render(_ context.Context, source string, theme Theme) (string, error) {
	r.calls++
	fill := "#f0ece6"
	if theme == ThemeDark {
		fill = "#2e2820"
	}
	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" data-theme="%s"><rect fill="%s"/><foreignObject><div style="color: rgb(0, 0, 0) !important; background: #fff !important; font-size: 12px">%s</div></foreignObject></svg>`,
		theme, fill, source,
	), nil
}

func TestTransformHTML_CacheHitMissAndInvalidation(t *testing.T) {
	cache := NewCache(t.TempDir())
	renderer := &countingRenderer{}
	ctx := context.Background()

	page1 := `<html><head></head><body>
<div class="mermaid-wrap"><pre class="mermaid">graph LR
  A --&gt; B</pre></div>
<script src="../assets/js/mermaid.min.js"></script>
<script src="../assets/js/mermaid-init.js"></script>
</body></html>`

	res1, err := TransformHTML(ctx, page1, TransformOptions{Cache: cache, Renderer: renderer})
	if err != nil {
		t.Fatalf("first transform failed: %v", err)
	}
	if res1.Total != 1 || res1.Rendered != 1 || res1.CacheHits != 0 {
		t.Fatalf("unexpected first stats: %+v", res1)
	}
	if renderer.calls != 2 {
		t.Fatalf("expected 2 render calls (light+dark), got %d", renderer.calls)
	}
	if res1.ScriptsRemoved != 1 {
		t.Fatalf("expected 1 script removed, got %d", res1.ScriptsRemoved)
	}
	if strings.Contains(res1.HTML, "mermaid.min.js") {
		t.Fatalf("expected mermaid.min.js script to be removed, got:\n%s", res1.HTML)
	}
	if !strings.Contains(res1.HTML, "mermaid-init.js") {
		t.Fatalf("expected unrelated scripts to be preserved")
	}

	// Theme compatibility checks.
	expectedHash := HashSource("graph LR\n  A --> B")
	for _, want := range []string{
		`class="mermaid-dual"`,
		`data-mermaid-hash="` + expectedHash + `"`,
		`class="mermaid-d"`,
		`class="mermaid-d mermaid-d--dark"`,
		`data-theme="light"`,
		`data-theme="dark"`,
		`fill="#f0ece6"`,
		`fill="#2e2820"`,
		`font-size: 12px`,
	} {
		if !strings.Contains(res1.HTML, want) {
			t.Errorf("expected transformed HTML to contain %q, got:\n%s", want, res1.HTML)
		}
	}
	if strings.Contains(res1.HTML, "!important") {
		t.Errorf("expected !important inline styles to be cleaned, got:\n%s", res1.HTML)
	}

	// Second run with identical content must hit cache without calling renderer.
	res2, err := TransformHTML(ctx, page1, TransformOptions{Cache: cache, Renderer: renderer})
	if err != nil {
		t.Fatalf("second transform failed: %v", err)
	}
	if res2.Total != 1 || res2.CacheHits != 1 || res2.Rendered != 0 {
		t.Fatalf("unexpected cache-hit stats: %+v", res2)
	}
	if renderer.calls != 2 {
		t.Fatalf("expected renderer calls to remain 2 on cache hit, got %d", renderer.calls)
	}

	// Changing diagram source invalidates hash and triggers re-render.
	page2 := `<pre class="mermaid">graph TD
  A --> C</pre>`
	res3, err := TransformHTML(ctx, page2, TransformOptions{Cache: cache, Renderer: renderer})
	if err != nil {
		t.Fatalf("third transform failed: %v", err)
	}
	if res3.Total != 1 || res3.Rendered != 1 || res3.CacheHits != 0 {
		t.Fatalf("unexpected invalidated stats: %+v", res3)
	}
	if renderer.calls != 4 {
		t.Fatalf("expected 4 total renderer calls after invalidation, got %d", renderer.calls)
	}
	if newHash := HashSource("graph TD\n  A --> C"); !strings.Contains(res3.HTML, newHash) {
		t.Fatalf("expected new hash %s in HTML", newHash)
	}
}

func TestTransformHTML_UncachedWithoutRendererIsNonDestructive(t *testing.T) {
	cache := NewCache(t.TempDir())
	src := `<div class="mermaid" data-type="mermaid">graph LR
  X --> Y</div><script src="https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.min.js?v=1"></script>`

	res, err := TransformHTML(context.Background(), src, TransformOptions{Cache: cache})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Total != 1 || res.CacheHits != 0 || res.Rendered != 0 {
		t.Fatalf("unexpected stats: %+v", res)
	}
	if len(res.Uncached) != 1 {
		t.Fatalf("expected 1 uncached block, got %+v", res.Uncached)
	}
	if res.Uncached[0].Hash != HashSource("graph LR\n  X --> Y") {
		t.Fatalf("unexpected hash: %s", res.Uncached[0].Hash)
	}
	if !strings.Contains(res.HTML, `<div class="mermaid" data-type="mermaid">`) {
		t.Fatalf("expected original block to be preserved non-destructively, got:\n%s", res.HTML)
	}
	if strings.Contains(res.HTML, "mermaid.min.js") {
		t.Fatalf("expected mermaid.min.js script to be stripped, got:\n%s", res.HTML)
	}
}

func TestTransformHTML_AllBlockFormats(t *testing.T) {
	cache := NewCache(t.TempDir())
	renderer := &countingRenderer{}
	input := strings.Join([]string{
		`<div class="mermaid-wrap"><pre class="mermaid">graph LR; A-->B</pre></div>`,
		`<pre class="mermaid">graph LR; C-->D</pre>`,
		`<div class="mermaid" data-type="mermaid">graph LR; E-->F</div>`,
		`{{< mermaid >}}graph LR; G-->H{{< /mermaid >}}`,
	}, "\n")

	res, err := TransformHTML(context.Background(), input, TransformOptions{Cache: cache, Renderer: renderer})
	if err != nil {
		t.Fatalf("transform failed: %v", err)
	}
	if res.Total != 4 || res.Rendered != 4 {
		t.Fatalf("expected 4 rendered blocks, got %+v", res)
	}
	if got := strings.Count(res.HTML, `class="mermaid-dual"`); got != 4 {
		t.Fatalf("expected 4 mermaid-dual containers, got %d", got)
	}
}

func TestMMDCRenderer_ExecutesExternalBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake mmdc is a #! shell script; unix only")
	}
	tmp := t.TempDir()
	fakeBin := filepath.Join(tmp, "fake-mmdc")
	script := `#!/bin/sh
out=""
cfg=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -c) cfg="$2"; shift 2 ;;
    *) shift ;;
  esac
done
printf '<svg xmlns="http://www.w3.org/2000/svg" data-cfg="%s"></svg>\n' "$(grep -o '"primaryColor":"#[0-9a-f]\{6\}"' "$cfg")" > "$out"
`
	if err := os.WriteFile(fakeBin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake mmdc: %v", err)
	}

	r := NewMMDCRenderer(MMDCConfig{Binary: fakeBin})
	light, err := r.Render(context.Background(), "graph LR\n  A --> B", ThemeLight)
	if err != nil {
		t.Fatalf("light render failed: %v", err)
	}
	dark, err := r.Render(context.Background(), "graph LR\n  A --> B", ThemeDark)
	if err != nil {
		t.Fatalf("dark render failed: %v", err)
	}
	if !strings.Contains(light, "#f0ece6") {
		t.Fatalf("expected light theme variable in config, got: %s", light)
	}
	if !strings.Contains(dark, "#2e2820") {
		t.Fatalf("expected dark theme variable in config, got: %s", dark)
	}
}

func TestMMDCRenderer_MissingBinaryFailsClearly(t *testing.T) {
	r := NewMMDCRenderer(MMDCConfig{Binary: "nonexistent-mmdc-binary-xyz"})
	_, err := r.Render(context.Background(), "graph LR; A-->B", ThemeLight)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected clear not found error, got: %v", err)
	}
}
