// Package filecompress shrinks uploaded files in place: PDFs through Ghostscript
// (when installed), PNG and JPEG images by re-encoding. A result is kept only when it
// is valid and smaller; otherwise the original stays untouched, so compression can
// never lose or corrupt an upload.
package filecompress

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const (
	pdfTimeout = 90 * time.Second
	// minSaving: a smaller file is only kept when it saves at least this share.
	minSaving   = 0.05
	jpegQuality = 82
	// maxImagePixels refuses to decode absurdly large images (decompression bombs).
	maxImagePixels = 40_000_000
)

// Result reports the outcome; Compressed is false when the original was kept.
type Result struct {
	Before, After int64
	Compressed    bool
}

// ghostscript is the executable name; empty when it is not installed.
var ghostscript = func() string {
	if p, err := exec.LookPath("gs"); err == nil {
		return p
	}
	return ""
}()

// Available reports whether PDF compression can run here.
func Available() bool { return ghostscript != "" }

// File compresses path according to its sniffed mime type.
func File(ctx context.Context, path, mime string) (Result, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Result{}, err
	}
	res := Result{Before: info.Size(), After: info.Size()}
	var out []byte
	switch mime {
	case "application/pdf":
		if ghostscript == "" {
			return res, nil
		}
		out, err = compressPDF(ctx, path)
	case "image/jpeg", "image/png":
		out, err = compressImage(path, mime)
	default:
		return res, nil
	}
	if err != nil || out == nil {
		return res, err
	}
	if float64(len(out)) > float64(res.Before)*(1-minSaving) {
		return res, nil // not worth it: keep the original bytes
	}
	if err := replace(path, out); err != nil {
		return res, err
	}
	res.After, res.Compressed = int64(len(out)), true
	return res, nil
}

// compressPDF rewrites the PDF with Ghostscript's /ebook settings (150 dpi images),
// which keeps text sharp and scanned pages readable. -dSAFER forbids file access
// outside the given paths; the run is bounded by pdfTimeout.
func compressPDF(ctx context.Context, path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, pdfTimeout)
	defer cancel()
	tmp, err := os.CreateTemp(filepath.Dir(path), ".gs-*.pdf")
	if err != nil {
		return nil, err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)

	cmd := exec.CommandContext(ctx, ghostscript, "-dSAFER", "-dBATCH", "-dNOPAUSE", "-dQUIET",
		"-sDEVICE=pdfwrite", "-dCompatibilityLevel=1.5", "-dPDFSETTINGS=/ebook",
		"-dDetectDuplicateImages=true", "-sOutputFile="+tmpName, path)
	if out, err := cmd.CombinedOutput(); err != nil {
		// A PDF Ghostscript cannot read is kept as uploaded.
		return nil, fmt.Errorf("ghostscript: %w: %.200s", err, out)
	}
	data, err := os.ReadFile(tmpName)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return nil, fmt.Errorf("ghostscript produced no PDF")
	}
	return data, nil
}

// compressImage re-encodes a JPEG at a moderate quality, or a PNG with the best
// compression (keeping transparency, which signatures need).
func compressImage(path, mime string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, nil // not decodable: keep as is
	}
	if cfg.Width*cfg.Height > maxImagePixels {
		return nil, nil
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, nil
	}
	var buf bytes.Buffer
	if mime == "image/jpeg" {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: jpegQuality})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, img)
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// replace writes data next to path and renames it over the original atomically.
func replace(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".compressed-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if info, err := os.Stat(path); err == nil {
		_ = os.Chmod(name, info.Mode())
	}
	return os.Rename(name, path)
}
