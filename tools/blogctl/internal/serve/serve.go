package serve

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var mimeTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".js":    "application/javascript; charset=utf-8",
	".json":  "application/json; charset=utf-8",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".svg":   "image/svg+xml",
	".mp3":   "audio/mpeg",
	".mp4":   "video/mp4",
	".ico":   "image/x-icon",
	".pdf":   "application/pdf",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".ttf":   "font/ttf",
	".webp":  "image/webp",
	".webm":  "video/webm",
	".xml":   "application/xml",
}

type Config struct {
	Root      string
	Addr      string
	Watch     bool
	WatchDirs []string
	OnChange  func(ctx context.Context) error
}

const reloadScript = `<script>(() => { const es = new EventSource('/__events'); es.onmessage = () => location.reload(); })();</script>`

func NewHandler(root string) (http.Handler, error) {
	return newHandler(root, nil)
}

func newHandler(root string, broker *eventBroker) (http.Handler, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve root %s: %w", root, err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("stat root %s: %w", absRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("root %s is not a directory", absRoot)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/__health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	if broker != nil {
		mux.HandleFunc("/__events", func(w http.ResponseWriter, r *http.Request) {
			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "streaming unsupported", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Connection", "keep-alive")
			ch, unsubscribe := broker.subscribe()
			defer unsubscribe()

			_, _ = fmt.Fprint(w, ": connected\n\n")
			flusher.Flush()

			for {
				select {
				case <-r.Context().Done():
					return
				case msg, ok := <-ch:
					if !ok {
						return
					}
					_, _ = fmt.Fprintf(w, "data: %s\n\n", msg)
					flusher.Flush()
				}
			}
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		cleanURLPath := filepath.Clean("/" + r.URL.Path)
		target := filepath.Join(absRoot, filepath.FromSlash(strings.TrimPrefix(cleanURLPath, "/")))
		if !isWithinRoot(absRoot, target) {
			writeNotFound(w, absRoot)
			return
		}
		st, err := os.Stat(target)
		if err == nil && st.IsDir() {
			target = filepath.Join(target, "index.html")
			st, err = os.Stat(target)
		}
		if err != nil || st.IsDir() {
			writeNotFound(w, absRoot)
			return
		}
		ext := strings.ToLower(filepath.Ext(target))
		if ct, ok := mimeTypes[ext]; ok {
			w.Header().Set("Content-Type", ct)
		}
		if broker != nil && ext == ".html" {
			data, err := os.ReadFile(target)
			if err != nil {
				writeNotFound(w, absRoot)
				return
			}
			injected := injectReloadScript(data)
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(injected)))
			w.WriteHeader(http.StatusOK)
			if r.Method == http.MethodGet {
				_, _ = w.Write(injected)
			}
			return
		}
		http.ServeFile(w, r, target)
	})
	return mux, nil
}

func Start(ctx context.Context, cfg Config) (string, <-chan error, error) {
	var broker *eventBroker
	if cfg.Watch {
		broker = newEventBroker()
	}
	handler, err := newHandler(cfg.Root, broker)
	if err != nil {
		return "", nil, err
	}
	addr := cfg.Addr
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", nil, fmt.Errorf("listen %s: %w", addr, err)
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if broker != nil && len(cfg.WatchDirs) > 0 {
		go watchLoop(ctx, cfg.WatchDirs, defaultPollInterval, defaultDebounce, cfg.OnChange, broker)
	}
	done := make(chan error, 1)
	go func() {
		<-ctx.Done()
		if broker != nil {
			broker.close()
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			done <- nil
			return
		}
		done <- err
	}()
	return ln.Addr().String(), done, nil
}

func ListenAndServe(ctx context.Context, cfg Config) error {
	_, done, err := Start(ctx, cfg)
	if err != nil {
		return err
	}
	return <-done
}

func isWithinRoot(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func writeNotFound(w http.ResponseWriter, root string) {
	notFoundPage := filepath.Join(root, "404.html")
	if data, err := os.ReadFile(notFoundPage); err == nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(data)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("404 Not Found\n"))
}

func injectReloadScript(body []byte) []byte {
	const needle = "</body>"
	idx := lastIndexASCIIFold(body, needle)
	if idx < 0 {
		out := make([]byte, 0, len(body)+1+len(reloadScript))
		out = append(out, body...)
		out = append(out, '\n')
		out = append(out, reloadScript...)
		return out
	}
	out := make([]byte, 0, len(body)+len(reloadScript)+1)
	out = append(out, body[:idx]...)
	out = append(out, reloadScript...)
	out = append(out, '\n')
	out = append(out, body[idx:]...)
	return out
}

func lastIndexASCIIFold(data []byte, needle string) int {
	n := len(needle)
	if n == 0 || len(data) < n {
		return -1
	}
	for i := len(data) - n; i >= 0; i-- {
		match := true
		for j := 0; j < n; j++ {
			b := data[i+j]
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
			if b != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
