package syntax

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"path/filepath"
	"regexp"
	"strings"
)

type Canvas struct {
	Nodes []CanvasNode `json:"nodes"`
	Edges []CanvasEdge `json:"edges"`
}

type CanvasNode struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Color  string  `json:"color,omitempty"`
	Text   string  `json:"text,omitempty"`
	Label  string  `json:"label,omitempty"`
	File   string  `json:"file,omitempty"`
	URL    string  `json:"url,omitempty"`
}

type CanvasEdge struct {
	ID       string `json:"id"`
	FromNode string `json:"fromNode"`
	FromSide string `json:"fromSide,omitempty"`
	ToNode   string `json:"toNode"`
	ToSide   string `json:"toSide,omitempty"`
	Label    string `json:"label,omitempty"`
	Color    string `json:"color,omitempty"`
}

const (
	canvasNodeStroke = "#8b7355"
	canvasTextColor  = "#2c2418"
	canvasEdgeStroke = "#8b7355"
	canvasGroupFill  = "rgba(139,115,85,0.08)"
)

var (
	canvasHexColorRe = regexp.MustCompile(`(?i)^#[0-9a-f]{6}$`)
	canvasImageExtRe = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|webp|svg|avif)$`)
	canvasPresetFill = map[string]string{
		"1": "#f0ece6",
		"2": "#e8ddd0",
		"3": "#e0c9a6",
		"4": "#cfe3d0",
		"5": "#d8dde8",
		"6": "#e6d5e0",
	}
)

func ParseCanvas(data []byte) (Canvas, error) {
	var c Canvas
	if err := json.Unmarshal(data, &c); err != nil {
		return Canvas{}, err
	}
	return c, nil
}

func canvasNodeFill(color string) string {
	if color == "" {
		return "#f5f0e8"
	}
	if canvasHexColorRe.MatchString(color) {
		return color
	}
	if fill, ok := canvasPresetFill[color]; ok {
		return fill
	}
	return "#f5f0e8"
}

func canvasAnchor(n CanvasNode, side string) (float64, float64) {
	cx := n.X + n.Width/2
	cy := n.Y + n.Height/2
	switch side {
	case "top":
		return cx, n.Y
	case "bottom":
		return cx, n.Y + n.Height
	case "left":
		return n.X, cy
	default:
		return n.X + n.Width, cy
	}
}

func canvasEdgePath(e CanvasEdge, from, to CanvasNode) string {
	fromSide := e.FromSide
	if fromSide == "" {
		if to.X+to.Width/2 < from.X+from.Width/2 {
			fromSide = "right"
		} else {
			fromSide = "left"
		}
	}
	toSide := e.ToSide
	if toSide == "" {
		if from.X+from.Width/2 < to.X+to.Width/2 {
			toSide = "left"
		} else {
			toSide = "right"
		}
	}
	x1, y1 := canvasAnchor(from, fromSide)
	x2, y2 := canvasAnchor(to, toSide)
	dx := math.Max(40, math.Abs(x2-x1)/2)

	c1x, c1y := x1+dx, y1
	switch fromSide {
	case "top":
		c1x, c1y = x1, y1-dx
	case "bottom":
		c1x, c1y = x1, y1+dx
	}
	c2x, c2y := x2-dx, y2
	switch toSide {
	case "top":
		c2x, c2y = x2, y2-dx
	case "bottom":
		c2x, c2y = x2, y2+dx
	}
	return fmt.Sprintf("M %.2f %.2f C %.2f %.2f, %.2f %.2f, %.2f %.2f", x1, y1, c1x, c1y, c2x, c2y, x2, y2)
}

func RenderCanvasSVG(c Canvas) (string, error) {
	nodeByID := make(map[string]CanvasNode, len(c.Nodes))
	var groups, regular []CanvasNode
	maxW, maxH := 1.0, 1.0

	for _, n := range c.Nodes {
		nodeByID[n.ID] = n
		if n.Type == "group" {
			groups = append(groups, n)
		} else {
			regular = append(regular, n)
		}
		if right := n.X + n.Width; right > maxW {
			maxW = right
		}
		if bottom := n.Y + n.Height; bottom > maxH {
			maxH = bottom
		}
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 %.0f %.0f" style="width:100%%;height:auto" class="json-canvas-svg">`, maxW, maxH)

	for _, g := range groups {
		fmt.Fprintf(&buf, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="10" fill="%s" stroke="%s" stroke-dasharray="6,4"/>`,
			g.X, g.Y, g.Width, g.Height, canvasGroupFill, canvasNodeStroke)
		label := g.Text
		if label == "" {
			label = g.Label
		}
		if label != "" {
			lw := math.Max(24, float64(len([]rune(label)))*7+16)
			fmt.Fprintf(&buf, `<rect x="%.2f" y="%.2f" width="%.2f" height="24" rx="6" fill="%s" stroke="%s"/><text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="%s">%s</text>`,
				g.X, g.Y-12, lw, canvasNodeFill(g.Color), canvasNodeStroke, g.X+lw/2, g.Y+5, canvasTextColor, html.EscapeString(label))
		}
	}

	fmt.Fprintf(&buf, `<defs><marker id="jcan-arrow" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M0,0 L9,4 L0,8 z" fill="%s"/></marker></defs>`, canvasEdgeStroke)

	for _, e := range c.Edges {
		from, okFrom := nodeByID[e.FromNode]
		to, okTo := nodeByID[e.ToNode]
		if !okFrom || !okTo {
			continue
		}
		stroke := canvasEdgeStroke
		if canvasHexColorRe.MatchString(e.Color) {
			stroke = e.Color
		}
		fmt.Fprintf(&buf, `<path d="%s" fill="none" stroke="%s" stroke-width="1.5" marker-end="url(#jcan-arrow)"/>`,
			canvasEdgePath(e, from, to), stroke)
		if e.Label != "" {
			mx := (from.X + from.Width/2 + to.X + to.Width/2) / 2
			my := (from.Y + from.Height/2 + to.Y + to.Height/2) / 2
			lw := float64(len([]rune(e.Label)))*6.5 + 12
			fmt.Fprintf(&buf, `<rect x="%.2f" y="%.2f" width="%.2f" height="20" rx="5" fill="#faf6ef" stroke="%s" stroke-width="0.8"/><text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="11" fill="%s">%s</text>`,
				mx-lw/2, my-10, lw, stroke, mx, my+4, canvasTextColor, html.EscapeString(e.Label))
		}
	}

	for _, n := range regular {
		fmt.Fprintf(&buf, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="8" fill="%s" stroke="%s" stroke-width="1.2"/>`,
			n.X, n.Y, n.Width, n.Height, canvasNodeFill(n.Color), canvasNodeStroke)
		switch n.Type {
		case "text":
			rendered, err := RenderMarkdown(n.Text)
			if err != nil {
				return "", err
			}
			const pad = 8.0
			bw := math.Max(1, n.Width-pad*2)
			bh := math.Max(1, n.Height-pad*2)
			fmt.Fprintf(&buf, `<g><title>%s</title><foreignObject x="%.2f" y="%.2f" width="%.2f" height="%.2f"><div xmlns="http://www.w3.org/1999/xhtml" style="font-family:system-ui,sans-serif;font-size:13px;line-height:1.5;color:%s;overflow:hidden;max-height:100%%">%s</div></foreignObject></g>`,
				html.EscapeString(n.Text), n.X+pad, n.Y+pad, bw, bh, canvasTextColor, rendered)
		case "file":
			base := strings.Split(n.File, "#")[0]
			label := filepath.Base(base)
			if canvasImageExtRe.MatchString(base) {
				fmt.Fprintf(&buf, `<image href="%s" x="%.2f" y="%.2f" width="%.2f" height="%.2f" preserveAspectRatio="xMidYMid slice"/><text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="11" fill="%s">%s</text>`,
					html.EscapeString(base), n.X+4, n.Y+4, math.Max(1, n.Width-8), math.Max(1, n.Height-28), n.X+n.Width/2, n.Y+n.Height-10, canvasTextColor, html.EscapeString(label))
			} else {
				fmt.Fprintf(&buf, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="6" fill="#ffffff" stroke="%s" stroke-dasharray="3,3" opacity="0.7"/><text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="%s">📄 %s</text>`,
					n.X+8, n.Y+8, math.Max(1, n.Width-16), math.Max(1, n.Height-16), canvasNodeStroke, n.X+n.Width/2, n.Y+n.Height/2+4, canvasTextColor, html.EscapeString(label))
			}
		case "link":
			label := n.URL
			if r := []rune(label); len(r) > 40 {
				label = string(r[:38]) + "…"
			}
			fmt.Fprintf(&buf, `<a href="%s" target="_blank" rel="noopener"><rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="6" fill="#ffffff" stroke="%s"/><text x="%.2f" y="%.2f" text-anchor="middle" font-family="system-ui,sans-serif" font-size="12" fill="#5a4a8a">🔗 %s</text></a>`,
				html.EscapeString(n.URL), n.X+8, n.Y+8, math.Max(1, n.Width-16), math.Max(1, n.Height-16), canvasNodeStroke, n.X+n.Width/2, n.Y+n.Height/2+4, html.EscapeString(label))
		}
	}

	buf.WriteString("</svg>")
	return buf.String(), nil
}

func CanvasToOutline(c Canvas) string {
	var groups []CanvasNode
	byID := make(map[string]CanvasNode, len(c.Nodes))
	for _, n := range c.Nodes {
		byID[n.ID] = n
		if n.Type == "group" {
			groups = append(groups, n)
		}
	}
	describe := func(n CanvasNode) string {
		switch n.Type {
		case "text":
			flat := strings.Join(strings.Fields(n.Text), " ")
			if r := []rune(flat); len(r) > 120 {
				return string(r[:120])
			}
			return flat
		case "file":
			return "文件：" + n.File
		case "link":
			return "链接：" + n.URL
		default:
			return ""
		}
	}
	inGroup := func(n CanvasNode) int {
		for i, g := range groups {
			if n.X >= g.X && n.Y >= g.Y && n.X+n.Width <= g.X+g.Width && n.Y+n.Height <= g.Y+g.Height {
				return i
			}
		}
		return -1
	}

	var lines []string
	listed := make(map[string]bool)
	for i, g := range groups {
		name := g.Text
		if name == "" {
			name = g.Label
		}
		if name == "" {
			name = "（未命名）"
		}
		lines = append(lines, "分组："+name)
		for _, n := range c.Nodes {
			if n.Type == "group" || listed[n.ID] {
				continue
			}
			if inGroup(n) == i {
				lines = append(lines, "  - "+describe(n))
				listed[n.ID] = true
			}
		}
	}
	for _, n := range c.Nodes {
		if n.Type != "group" && !listed[n.ID] {
			lines = append(lines, "- "+describe(n))
		}
	}
	for _, e := range c.Edges {
		from, ok1 := byID[e.FromNode]
		to, ok2 := byID[e.ToNode]
		if !ok1 || !ok2 {
			continue
		}
		line := describe(from) + " → " + describe(to)
		if e.Label != "" {
			line += "（" + e.Label + "）"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
