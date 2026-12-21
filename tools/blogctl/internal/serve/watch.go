package serve

import (
	"context"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	defaultPollInterval = 150 * time.Millisecond
	defaultDebounce     = 200 * time.Millisecond
)

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	".cache":       true,
	"public":       true,
}

type fileStamp struct {
	modTime time.Time
	size    int64
}

type eventBroker struct {
	mu      sync.Mutex
	clients map[chan string]struct{}
	closed  bool
}

func newEventBroker() *eventBroker {
	return &eventBroker{
		clients: make(map[chan string]struct{}),
	}
}

func (b *eventBroker) subscribe() (chan string, func()) {
	ch := make(chan string, 1)
	b.mu.Lock()
	if b.closed {
		close(ch)
		b.mu.Unlock()
		return ch, func() {}
	}
	b.clients[ch] = struct{}{}
	b.mu.Unlock()

	return ch, func() {
		b.mu.Lock()
		if _, ok := b.clients[ch]; ok {
			delete(b.clients, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
}

func (b *eventBroker) broadcast(event string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	for ch := range b.clients {
		select {
		case ch <- event:
		default:
		}
	}
}

func (b *eventBroker) close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	for ch := range b.clients {
		delete(b.clients, ch)
		close(ch)
	}
}

func snapshotFiles(dirs []string) map[string]fileStamp {
	stamps := make(map[string]fileStamp)
	for _, root := range dirs {
		info, err := os.Stat(root)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			stamps[root] = fileStamp{modTime: info.ModTime(), size: info.Size()}
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if path != root && skipDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				return nil
			}
			stamps[path] = fileStamp{modTime: fi.ModTime(), size: fi.Size()}
			return nil
		})
	}
	return stamps
}

func stampsEqual(a, b map[string]fileStamp) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || va.size != vb.size || !va.modTime.Equal(vb.modTime) {
			return false
		}
	}
	return true
}

func watchLoop(
	ctx context.Context,
	dirs []string,
	pollInterval time.Duration,
	debounce time.Duration,
	onChange func(context.Context) error,
	broker *eventBroker,
) {
	prev := snapshotFiles(dirs)
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var timer *time.Timer
	var timerCh <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cur := snapshotFiles(dirs)
			if stampsEqual(prev, cur) {
				continue
			}
			prev = cur
			if timer != nil {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(debounce)
			} else {
				timer = time.NewTimer(debounce)
				timerCh = timer.C
			}
		case <-timerCh:
			timerCh = nil
			timer = nil
			if onChange != nil {
				if err := onChange(ctx); err != nil {
					log.Printf("watch rebuild error: %v", err)
					continue
				}
			}
			if broker != nil {
				broker.broadcast("reload")
			}
		}
	}
}
