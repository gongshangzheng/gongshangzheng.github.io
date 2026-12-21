package media

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Format string

const (
	FormatUnknown Format = "unknown"
	FormatPNG     Format = "png"
	FormatJPEG    Format = "jpeg"
	FormatGIF     Format = "gif"
	FormatWebP    Format = "webp"
	FormatPDF     Format = "pdf"
)

const DefaultQuality = 82

var DefaultWidths = []int{960, 1600}

type ToolPaths struct {
	CWebP    string
	Gif2WebP string
	PDFToPPM string
}

type Options struct {
	SrcPath string
	OutDir  string
	Stem    string
	Widths  []int
	Quality int
	Tools   ToolPaths
}

type Variant struct {
	Width  int
	Height int
	Path   string
}

type Result struct {
	Format      Format
	PrimaryPath string
	Width       int
	Height      int
	Variants    []Variant
}

func DetectFormat(path string) (Format, error) {
	f, err := os.Open(path)
	if err != nil {
		return FormatUnknown, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	var header [16]byte
	n, err := io.ReadFull(f, header[:])
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return FormatUnknown, fmt.Errorf("read header %s: %w", path, err)
	}
	b := header[:n]
	switch {
	case len(b) >= 8 && bytes.Equal(b[0:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		return FormatPNG, nil
	case len(b) >= 3 && b[0] == 0xff && b[1] == 0xd8 && b[2] == 0xff:
		return FormatJPEG, nil
	case len(b) >= 6 && (bytes.Equal(b[0:6], []byte("GIF87a")) || bytes.Equal(b[0:6], []byte("GIF89a"))):
		return FormatGIF, nil
	case len(b) >= 12 && bytes.Equal(b[0:4], riffMagic) && bytes.Equal(b[8:12], webpMagic):
		return FormatWebP, nil
	case len(b) >= 5 && bytes.Equal(b[0:5], []byte("%PDF-")):
		return FormatPDF, nil
	default:
		return FormatUnknown, nil
	}
}

func Ingest(ctx context.Context, opts Options) (Result, error) {
	if opts.SrcPath == "" {
		return Result{}, fmt.Errorf("src path is required")
	}
	if opts.OutDir == "" {
		return Result{}, fmt.Errorf("out dir is required")
	}

	quality := opts.Quality
	if quality == 0 {
		quality = DefaultQuality
	}
	if quality < 1 || quality > 100 {
		return Result{}, fmt.Errorf("invalid webp quality %d (expected 1..100)", quality)
	}

	widths := opts.Widths
	if widths == nil {
		widths = DefaultWidths
	}
	sortedWidths, err := normalizeWidths(widths)
	if err != nil {
		return Result{}, err
	}

	format, err := DetectFormat(opts.SrcPath)
	if err != nil {
		return Result{}, err
	}
	if format == FormatUnknown {
		return Result{}, fmt.Errorf("unsupported media format for %s", opts.SrcPath)
	}

	stem := opts.Stem
	if stem == "" {
		base := filepath.Base(opts.SrcPath)
		stem = strings.TrimSuffix(base, filepath.Ext(base))
	}
	if stem == "" {
		return Result{}, fmt.Errorf("cannot derive output stem from %s", opts.SrcPath)
	}

	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("mkdir %s: %w", opts.OutDir, err)
	}

	primaryPath := filepath.Join(opts.OutDir, stem+".webp")
	encodeSrc := opts.SrcPath

	if format == FormatPDF {
		tmpDir, err := os.MkdirTemp("", "blogctl-pdf-*")
		if err != nil {
			return Result{}, fmt.Errorf("create temp dir for pdf render: %w", err)
		}
		defer os.RemoveAll(tmpDir)

		pdftoppm, err := resolveTool(opts.Tools.PDFToPPM, "pdftoppm")
		if err != nil {
			return Result{}, err
		}
		prefix := filepath.Join(tmpDir, "page")
		if err := runTool(ctx, pdftoppm, "-png", "-r", "200", "-singlefile", opts.SrcPath, prefix); err != nil {
			return Result{}, err
		}
		encodeSrc = prefix + ".png"
	}

	qArg := strconv.Itoa(quality)
	if format == FormatGIF {
		gif2webp, err := resolveTool(opts.Tools.Gif2WebP, "gif2webp")
		if err != nil {
			return Result{}, err
		}
		if err := runTool(ctx, gif2webp, "-q", qArg, "-quiet", encodeSrc, "-o", primaryPath); err != nil {
			return Result{}, err
		}
	} else {
		cwebp, err := resolveTool(opts.Tools.CWebP, "cwebp")
		if err != nil {
			return Result{}, err
		}
		if err := runTool(ctx, cwebp, "-q", qArg, "-quiet", encodeSrc, "-o", primaryPath); err != nil {
			return Result{}, err
		}
	}

	w, h, err := ReadWebPDimensions(primaryPath)
	if err != nil {
		return Result{}, err
	}

	res := Result{
		Format:      format,
		PrimaryPath: primaryPath,
		Width:       w,
		Height:      h,
	}

	if format == FormatGIF || len(sortedWidths) == 0 {
		return res, nil
	}

	cwebp, err := resolveTool(opts.Tools.CWebP, "cwebp")
	if err != nil {
		return Result{}, err
	}
	for _, targetW := range sortedWidths {
		if w <= targetW {
			continue
		}
		variantPath := filepath.Join(opts.OutDir, fmt.Sprintf("%s.w%d.webp", stem, targetW))
		if err := runTool(ctx, cwebp, "-q", qArg, "-resize", strconv.Itoa(targetW), "0", "-quiet", encodeSrc, "-o", variantPath); err != nil {
			return Result{}, err
		}
		vw, vh, err := ReadWebPDimensions(variantPath)
		if err != nil {
			return Result{}, err
		}
		res.Variants = append(res.Variants, Variant{
			Width:  vw,
			Height: vh,
			Path:   variantPath,
		})
	}
	return res, nil
}

func normalizeWidths(widths []int) ([]int, error) {
	if len(widths) == 0 {
		return nil, nil
	}
	seen := make(map[int]struct{}, len(widths))
	out := make([]int, 0, len(widths))
	for _, w := range widths {
		if w <= 0 {
			return nil, fmt.Errorf("invalid variant width %d (must be > 0)", w)
		}
		if _, ok := seen[w]; ok {
			continue
		}
		seen[w] = struct{}{}
		out = append(out, w)
	}
	sort.Ints(out)
	return out, nil
}

func resolveTool(explicit, fallbackName string) (string, error) {
	if explicit != "" {
		path, err := exec.LookPath(explicit)
		if err != nil {
			return "", fmt.Errorf("required tool %q not found: %w", explicit, err)
		}
		return path, nil
	}
	path, err := exec.LookPath(fallbackName)
	if err != nil {
		return "", fmt.Errorf("required tool %q not found in PATH: %w", fallbackName, err)
	}
	return path, nil
}

func runTool(ctx context.Context, bin string, args ...string) error {
	cmd := exec.CommandContext(ctx, bin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s %s failed: %w: %s", filepath.Base(bin), strings.Join(args, " "), err, msg)
		}
		return fmt.Errorf("%s %s failed: %w", filepath.Base(bin), strings.Join(args, " "), err)
	}
	return nil
}
