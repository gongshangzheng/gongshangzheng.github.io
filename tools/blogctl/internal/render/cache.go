package render

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Theme string

const (
	ThemeLight Theme = "light"
	ThemeDark  Theme = "dark"
)

type DualSVG struct {
	Light string
	Dark  string
}

func HashSource(src string) string {
	normalized := strings.ReplaceAll(src, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	normalized = strings.TrimSpace(normalized)
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

type Cache struct {
	dir string
}

func NewCache(dir string) *Cache {
	return &Cache{dir: dir}
}

func (c *Cache) Dir() string {
	return c.dir
}

func (c *Cache) paths(hash string) (lightPath, darkPath string) {
	return filepath.Join(c.dir, hash+".light.svg"), filepath.Join(c.dir, hash+".dark.svg")
}

func (c *Cache) Get(hash string) (DualSVG, bool, error) {
	if c == nil || c.dir == "" {
		return DualSVG{}, false, nil
	}
	lightPath, darkPath := c.paths(hash)
	lightBytes, err := os.ReadFile(lightPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DualSVG{}, false, nil
		}
		return DualSVG{}, false, fmt.Errorf("read cached light svg %s: %w", lightPath, err)
	}
	darkBytes, err := os.ReadFile(darkPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DualSVG{}, false, nil
		}
		return DualSVG{}, false, fmt.Errorf("read cached dark svg %s: %w", darkPath, err)
	}
	return DualSVG{
		Light: string(lightBytes),
		Dark:  string(darkBytes),
	}, true, nil
}

func (c *Cache) Put(hash string, svg DualSVG) error {
	if c == nil || c.dir == "" {
		return errors.New("render cache directory is not configured")
	}
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return fmt.Errorf("create render cache dir %s: %w", c.dir, err)
	}
	lightPath, darkPath := c.paths(hash)
	if err := writeFileAtomic(lightPath, []byte(svg.Light)); err != nil {
		return fmt.Errorf("write cached light svg %s: %w", lightPath, err)
	}
	if err := writeFileAtomic(darkPath, []byte(svg.Dark)); err != nil {
		return fmt.Errorf("write cached dark svg %s: %w", darkPath, err)
	}
	return nil
}

func writeFileAtomic(target string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(target), ".tmp-*.svg")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}
