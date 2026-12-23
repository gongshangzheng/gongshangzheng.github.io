package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDetectFormat(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		data []byte
		want Format
	}{
		{"png", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0}, FormatPNG},
		{"jpeg", []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0}, FormatJPEG},
		{"gif89", []byte("GIF89a\x01\x00"), FormatGIF},
		{"gif87", []byte("GIF87a\x01\x00"), FormatGIF},
		{"webp", []byte("RIFF\x10\x00\x00\x00WEBP"), FormatWebP},
		{"pdf", []byte("%PDF-1.4\n"), FormatPDF},
		{"unknown", []byte("hello world"), FormatUnknown},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(dir, tc.name+".bin")
			if err := os.WriteFile(p, tc.data, 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := DetectFormat(p)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	if _, err := DetectFormat(filepath.Join(dir, "missing.png")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func makeRIFFWebP(chunkType string, payload []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	totalSize := uint32(4 + 8 + len(payload) + (len(payload) & 1))
	_ = binary.Write(&buf, binary.LittleEndian, totalSize)
	buf.WriteString("WEBP")
	buf.WriteString(chunkType)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(payload)))
	buf.Write(payload)
	if len(payload)&1 == 1 {
		buf.WriteByte(0)
	}
	return buf.Bytes()
}

func TestParseWebPDimensions(t *testing.T) {
	t.Run("VP8X", func(t *testing.T) {
		payload := make([]byte, 10)
		w, h := 1920-1, 1080-1
		payload[4], payload[5], payload[6] = byte(w), byte(w>>8), byte(w>>16)
		payload[7], payload[8], payload[9] = byte(h), byte(h>>8), byte(h>>16)
		gw, gh, err := ParseWebPDimensions(makeRIFFWebP("VP8X", payload))
		if err != nil {
			t.Fatal(err)
		}
		if gw != 1920 || gh != 1080 {
			t.Fatalf("got %dx%d, want 1920x1080", gw, gh)
		}
	})

	t.Run("VP8L", func(t *testing.T) {
		payload := make([]byte, 5)
		payload[0] = 0x2f
		bits := uint32(640-1) | (uint32(360-1) << 14)
		binary.LittleEndian.PutUint32(payload[1:5], bits)
		gw, gh, err := ParseWebPDimensions(makeRIFFWebP("VP8L", payload))
		if err != nil {
			t.Fatal(err)
		}
		if gw != 640 || gh != 360 {
			t.Fatalf("got %dx%d, want 640x360", gw, gh)
		}
	})

	t.Run("VP8", func(t *testing.T) {
		payload := make([]byte, 10)
		payload[3], payload[4], payload[5] = 0x9d, 0x01, 0x2a
		binary.LittleEndian.PutUint16(payload[6:8], 800)
		binary.LittleEndian.PutUint16(payload[8:10], 450)
		gw, gh, err := ParseWebPDimensions(makeRIFFWebP("VP8 ", payload))
		if err != nil {
			t.Fatal(err)
		}
		if gw != 800 || gh != 450 {
			t.Fatalf("got %dx%d, want 800x450", gw, gh)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		if _, _, err := ParseWebPDimensions([]byte("not a webp")); err == nil {
			t.Fatal("expected error for invalid header")
		}
	})
}

func TestUpdateDimsPreservesAndSorts(t *testing.T) {
	dir := t.TempDir()
	dimsPath := filepath.Join(dir, "media-dims.json")

	initial := "{\n  \"media/images/zeta/old.webp\": [\n    100,\n    50\n  ],\n  \"media/images/alpha/keep.webp\": [\n    200,\n    100\n  ]\n}\n"
	if err := os.WriteFile(dimsPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := UpdateDims(dimsPath, DimsMap{
		"media/images/beta/new.webp": {1800, 600},
		"media/images/zeta/old.webp": {300, 150},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d keys, want 3", len(got))
	}

	raw, err := os.ReadFile(dimsPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	alphaIdx := strings.Index(text, "alpha/keep.webp")
	betaIdx := strings.Index(text, "beta/new.webp")
	zetaIdx := strings.Index(text, "zeta/old.webp")
	if !(alphaIdx > 0 && alphaIdx < betaIdx && betaIdx < zetaIdx) {
		t.Fatalf("keys are not sorted deterministically:\n%s", text)
	}
	if !strings.Contains(text, "300") || !strings.Contains(text, "1800") {
		t.Fatalf("updated dimensions missing:\n%s", text)
	}
}

func TestUpdateDimsRejectsMalformedJSON(t *testing.T) {
	dir := t.TempDir()
	dimsPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(dimsPath, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateDims(dimsPath, DimsMap{"a.webp": {10, 10}}); err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}

func TestIngestFailFastMissingAndNonZeroTool(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake cwebp is a #! shell script; unix only")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "sample.png")
	writeTestPNG(t, src, 64, 32)

	_, err := Ingest(context.Background(), Options{
		SrcPath: src,
		OutDir:  filepath.Join(dir, "out1"),
		Tools:   ToolPaths{CWebP: filepath.Join(dir, "missing-cwebp")},
	})
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected missing tool error, got: %v", err)
	}

	failBin := filepath.Join(dir, "fail-cwebp.sh")
	if err := os.WriteFile(failBin, []byte("#!/bin/sh\necho boom >&2\nexit 7\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = Ingest(context.Background(), Options{
		SrcPath: src,
		OutDir:  filepath.Join(dir, "out2"),
		Tools:   ToolPaths{CWebP: failBin},
	})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected non-zero tool error containing stderr, got: %v", err)
	}

	badSrc := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(badSrc, []byte("plain text"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Ingest(context.Background(), Options{SrcPath: badSrc, OutDir: filepath.Join(dir, "out3")}); err == nil {
		t.Fatal("expected unsupported format error")
	}
}

func TestIngestPNGWideAndSmall(t *testing.T) {
	if _, err := exec.LookPath("cwebp"); err != nil {
		t.Skipf("cwebp not available: %v", err)
	}
	dir := t.TempDir()

	wideSrc := filepath.Join(dir, "wide.png")
	writeTestPNG(t, wideSrc, 1800, 600)
	outDir := filepath.Join(dir, "out")
	res, err := Ingest(context.Background(), Options{
		SrcPath: wideSrc,
		OutDir:  outDir,
	})
	if err != nil {
		t.Fatalf("wide ingest failed: %v", err)
	}
	if res.Format != FormatPNG || res.Width != 1800 || res.Height != 600 {
		t.Fatalf("unexpected wide result: %+v", res)
	}
	if len(res.Variants) != 2 {
		t.Fatalf("got %d variants, want 2: %+v", len(res.Variants), res.Variants)
	}
	if res.Variants[0].Width != 960 || res.Variants[1].Width != 1600 {
		t.Fatalf("unexpected variant widths: %+v", res.Variants)
	}
	for _, p := range []string{res.PrimaryPath, res.Variants[0].Path, res.Variants[1].Path} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected output %s: %v", p, err)
		}
	}

	dimsPath := filepath.Join(dir, "media-dims.json")
	if _, err := UpdateDims(dimsPath, DimsMap{"media/images/test/wide.webp": {res.Width, res.Height}}); err != nil {
		t.Fatalf("UpdateDims failed: %v", err)
	}
	loaded, err := LoadDims(dimsPath)
	if err != nil {
		t.Fatal(err)
	}
	if loaded["media/images/test/wide.webp"] != [2]int{1800, 600} {
		t.Fatalf("unexpected dims entry: %+v", loaded)
	}

	smallSrc := filepath.Join(dir, "small.png")
	writeTestPNG(t, smallSrc, 400, 200)
	smallRes, err := Ingest(context.Background(), Options{
		SrcPath: smallSrc,
		OutDir:  outDir,
	})
	if err != nil {
		t.Fatalf("small ingest failed: %v", err)
	}
	if smallRes.Width != 400 || smallRes.Height != 200 || len(smallRes.Variants) != 0 {
		t.Fatalf("unexpected small result: %+v", smallRes)
	}
}

func TestIngestGIF(t *testing.T) {
	if _, err := exec.LookPath("gif2webp"); err != nil {
		t.Skipf("gif2webp not available: %v", err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "anim.gif")
	writeTestGIF(t, src, 64, 48)

	res, err := Ingest(context.Background(), Options{
		SrcPath: src,
		OutDir:  filepath.Join(dir, "out"),
	})
	if err != nil {
		t.Fatalf("gif ingest failed: %v", err)
	}
	if res.Format != FormatGIF || res.Width != 64 || res.Height != 48 {
		t.Fatalf("unexpected gif result: %+v", res)
	}
	if _, err := os.Stat(res.PrimaryPath); err != nil {
		t.Fatalf("expected output %s: %v", res.PrimaryPath, err)
	}
}

func TestIngestPDF(t *testing.T) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skipf("pdftoppm not available: %v", err)
	}
	if _, err := exec.LookPath("cwebp"); err != nil {
		t.Skipf("cwebp not available: %v", err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "fig.pdf")
	if err := os.WriteFile(src, minimalPDF(), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Ingest(context.Background(), Options{
		SrcPath: src,
		OutDir:  filepath.Join(dir, "out"),
		Widths:  []int{},
	})
	if err != nil {
		t.Fatalf("pdf ingest failed: %v", err)
	}
	if res.Format != FormatPDF || res.Width <= 0 || res.Height <= 0 {
		t.Fatalf("unexpected pdf result: %+v", res)
	}
}

func writeTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func writeTestGIF(t *testing.T, path string, w, h int) {
	t.Helper()
	pal := color.Palette{color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}}
	f1 := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	f2 := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			f2.SetColorIndex(x, y, 1)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := gif.EncodeAll(f, &gif.GIF{
		Image: []*image.Paletted{f1, f2},
		Delay: []int{10, 10},
	}); err != nil {
		t.Fatal(err)
	}
}

func minimalPDF() []byte {
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, 5)

	writeObj := func(n int, body string) {
		offsets[n] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", n, body)
	}
	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	writeObj(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Contents 4 0 R >>")
	stream := "0.2 0.4 0.8 rg 10 10 180 80 re f\n"
	writeObj(4, fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream))

	xref := buf.Len()
	buf.WriteString("xref\n0 5\n0000000000 65535 f \n")
	for i := 1; i <= 4; i++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return buf.Bytes()
}
