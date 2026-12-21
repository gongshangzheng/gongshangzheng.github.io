package syntax

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

func NewMarkdown() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
}

func RenderMarkdownBytes(src []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := NewMarkdown().Convert(src, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func RenderMarkdown(src string) (string, error) {
	out, err := RenderMarkdownBytes([]byte(src))
	if err != nil {
		return "", err
	}
	return string(out), nil
}
