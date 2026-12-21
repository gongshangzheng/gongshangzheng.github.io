package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const DefaultRecentPosts = 10

type SiteConfig struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Author      string `json:"author"`
	URL         string `json:"url"`
	BaseURL     string `json:"base_url"`
}

type ShortcodeDep struct {
	ID     string   `json:"id"`
	Detect []string `json:"detect"`
	CSS    []string `json:"css,omitempty"`
	JS     []string `json:"js,omitempty"`
	CDN    []string `json:"cdn,omitempty"`
}

type NavItem struct {
	Name string `json:"name"`
	Link string `json:"link"`
}

type Config struct {
	Site          SiteConfig     `json:"site"`
	RecentPosts   int            `json:"recent_posts"`
	ShortcodeDeps []ShortcodeDep `json:"shortcode_deps"`
	Nav           []NavItem      `json:"nav"`
}

type Paths struct {
	Root          string
	Src           string
	Templates     string
	Pages         string
	Slides        string
	Presentations string
	Assets        string
	Media         string
	Public        string
}

func NewPaths(root string) (Paths, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Paths{}, fmt.Errorf("resolve root %q: %w", root, err)
	}
	src := filepath.Join(absRoot, "src")
	return Paths{
		Root:          absRoot,
		Src:           src,
		Templates:     filepath.Join(src, "templates"),
		Pages:         filepath.Join(src, "pages"),
		Slides:        filepath.Join(src, "slides"),
		Presentations: filepath.Join(src, "presentations"),
		Assets:        filepath.Join(absRoot, "assets"),
		Media:         filepath.Join(absRoot, "media"),
		Public:        filepath.Join(absRoot, "public"),
	}, nil
}

func Load(root string) (*Config, Paths, error) {
	paths, err := NewPaths(root)
	if err != nil {
		return nil, Paths{}, err
	}
	cfgPath := filepath.Join(paths.Root, "config.json")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, Paths{}, fmt.Errorf("read config %q: %w", cfgPath, err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, Paths{}, fmt.Errorf("parse config %q: %w", cfgPath, err)
	}
	if cfg.RecentPosts <= 0 {
		cfg.RecentPosts = DefaultRecentPosts
	}
	return &cfg, paths, nil
}
