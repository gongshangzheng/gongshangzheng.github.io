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
	Root string
	Addr string
}

func NewHandler(root string) (http.Handler, error) {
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
		if ct, ok := mimeTypes[strings.ToLower(filepath.Ext(target))]; ok {
			w.Header().Set("Content-Type", ct)
		}
		http.ServeFile(w, r, target)
	})
	return mux, nil
}

func Start(ctx context.Context, cfg Config) (string, <-chan error, error) {
	handler, err := NewHandler(cfg.Root)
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
	done := make(chan error, 1)
	go func() {
		<-ctx.Done()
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
