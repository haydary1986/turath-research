package filecompress

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func writeJPEG(t *testing.T, dir string, quality int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 400, 400))
	for x := 0; x < 400; x++ {
		for y := 0; y < 400; y++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), uint8(x ^ y), 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "photo.jpg")
	if err := os.WriteFile(path, buf.Bytes(), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestJPEGIsShrunkAndStaysValid(t *testing.T) {
	path := writeJPEG(t, t.TempDir(), 100)
	res, err := File(context.Background(), path, "image/jpeg")
	if err != nil || !res.Compressed || res.After >= res.Before {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	f, _ := os.Open(path)
	defer f.Close()
	if _, err := jpeg.Decode(f); err != nil {
		t.Fatalf("compressed JPEG unreadable: %v", err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("permissions changed: %v", info.Mode())
	}
}

func TestAlreadySmallFileIsKept(t *testing.T) {
	path := writeJPEG(t, t.TempDir(), 30)
	before, _ := os.ReadFile(path)
	res, err := File(context.Background(), path, "image/jpeg")
	after, _ := os.ReadFile(path)
	if err != nil || res.Compressed || !bytes.Equal(before, after) {
		t.Fatalf("a file that would not shrink must be left untouched: %+v %v", res, err)
	}
}

func TestUndecodableAndUnknownAreKept(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.png")
	_ = os.WriteFile(bad, []byte("\x89PNG\r\n\x1a\nnot really"), 0o640)
	if res, err := File(context.Background(), bad, "image/png"); err != nil || res.Compressed {
		t.Fatalf("broken image: %+v %v", res, err)
	}
	other := filepath.Join(dir, "x.bin")
	_ = os.WriteFile(other, []byte("data"), 0o640)
	if res, err := File(context.Background(), other, "application/octet-stream"); err != nil || res.Compressed {
		t.Fatalf("unknown type: %+v %v", res, err)
	}
}

func TestPDFWhenGhostscriptMissingIsKept(t *testing.T) {
	saved := ghostscript
	ghostscript = ""
	defer func() { ghostscript = saved }()
	path := filepath.Join(t.TempDir(), "a.pdf")
	_ = os.WriteFile(path, []byte("%PDF-1.4\n%%EOF\n"), 0o640)
	if res, err := File(context.Background(), path, "application/pdf"); err != nil || res.Compressed {
		t.Fatalf("pdf without gs: %+v %v", res, err)
	}
}
