package serve

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestHandlerHealthStaticMIMEsAnd404(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<h1>Home</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "app.css"), []byte("body{color:#000}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "404.html"), []byte("<h1>Custom 404</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}

	h, err := NewHandler(root)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/__health")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"ok"`) {
		t.Fatalf("unexpected health response: %d %s", resp.StatusCode, string(body))
	}

	resp, err = http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "<h1>Home</h1>") {
		t.Fatalf("unexpected index response: %d %s", resp.StatusCode, string(body))
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("unexpected html Content-Type: %q", ct)
	}

	resp, err = http.Get(ts.URL + "/app.css")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Fatalf("unexpected css Content-Type: %q", ct)
	}

	resp, err = http.Get(ts.URL + "/missing.html")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(body), "Custom 404") {
		t.Fatalf("unexpected 404 response: %d %s", resp.StatusCode, string(body))
	}

	resp, err = http.Get(ts.URL + "/../../etc/passwd")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for traversal path, got %d", resp.StatusCode)
	}
}

func TestStartGracefulShutdown(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	addr, done, err := Start(ctx, Config{Root: root, Addr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.Get("http://" + addr + "/__health")
	if err != nil {
		cancel()
		t.Fatalf("health check failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server did not shut down within 3s")
	}
}

func TestWatchModeInjectsReloadScriptAndBroadcastsSSE(t *testing.T) {
	root := t.TempDir()
	watchDir := filepath.Join(root, "src")
	if err := os.MkdirAll(watchDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Ignored directory should not trigger OnChange.
	gitDir := filepath.Join(watchDir, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<html><body><h1>Hi</h1></body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "style.css"), []byte("body{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	trackedFile := filepath.Join(watchDir, "post.md")
	if err := os.WriteFile(trackedFile, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}

	var calls atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	addr, done, err := Start(ctx, Config{
		Root:      root,
		Addr:      "127.0.0.1:0",
		Watch:     true,
		WatchDirs: []string{watchDir},
		OnChange: func(ctx context.Context) error {
			calls.Add(1)
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// HTML response gets reload script injected before </body>.
	resp, err := http.Get("http://" + addr + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	html := string(body)
	scriptIdx := strings.Index(html, "EventSource('/__events')")
	bodyEndIdx := strings.Index(html, "</body>")
	if scriptIdx < 0 || bodyEndIdx < 0 || scriptIdx > bodyEndIdx {
		t.Fatalf("expected reload script injected before </body>, got %q", html)
	}

	// Non-HTML response must not be modified.
	resp, err = http.Get("http://" + addr + "/style.css")
	if err != nil {
		t.Fatal(err)
	}
	cssBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(cssBody) != "body{}" {
		t.Fatalf("expected unmodified css, got %q", string(cssBody))
	}

	// Connect SSE client to /__events.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/__events", nil)
	if err != nil {
		t.Fatal(err)
	}
	sseResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer sseResp.Body.Close()
	if ct := sseResp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream, got %q", ct)
	}

	reader := bufio.NewReader(sseResp.Body)
	firstLine, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("reading initial SSE line failed: %v", err)
	}
	if !strings.HasPrefix(firstLine, ": connected") {
		t.Fatalf("unexpected initial SSE line: %q", firstLine)
	}

	// Modify a file inside .git (should be ignored).
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/main"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Modify tracked file to trigger debounced OnChange + SSE broadcast.
	if err := os.WriteFile(trackedFile, []byte("v2-longer"), 0o644); err != nil {
		t.Fatal(err)
	}

	eventCh := make(chan string, 1)
	go func() {
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(line, "data:") {
				eventCh <- strings.TrimSpace(line)
				return
			}
		}
	}()

	select {
	case ev := <-eventCh:
		if ev != "data: reload" {
			t.Fatalf("unexpected SSE event: %q", ev)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for SSE reload event")
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected OnChange to be called once, got %d", got)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown returned error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server with active SSE did not shut down within 3s")
	}
}

func TestInjectReloadScriptNoBodyTagAndUppercase(t *testing.T) {
	noBody := injectReloadScript([]byte("<p>fragment</p>"))
	if !strings.Contains(string(noBody), "EventSource('/__events')") {
		t.Fatalf("expected script appended when </body> absent, got %q", string(noBody))
	}
	upper := injectReloadScript([]byte("<HTML><BODY>hi</BODY></HTML>"))
	if strings.Index(string(upper), "EventSource('/__events')") > strings.Index(string(upper), "</BODY>") {
		t.Fatalf("expected script before </BODY>, got %q", string(upper))
	}
}
