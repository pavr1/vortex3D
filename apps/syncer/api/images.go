package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/gen2brain/webp"
	"golang.org/x/image/draw"
)

const (
	maxImagePixels = 100_000_000 // refuse decompression bombs
	fullMaxWidth   = 1600
	thumbMaxWidth  = 400
)

// processImage decodes the staged source (the decode doubles as the magic-bytes check) and writes
// a full-size WebP and a thumbnail WebP under public/images/{modelID}/. File names come from the
// content hash, so a changed image always gets a new name and caching can be immutable.
// It returns the storage keys relative to the storage root.
func (s storage) processImage(srcSHA string, modelID int64) (key, thumbKey string, err error) {
	data, err := os.ReadFile(s.staging(srcSHA))
	if err != nil {
		return "", "", err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", "", fmt.Errorf("not a supported image: %v", err)
	}
	if cfg.Width*cfg.Height > maxImagePixels {
		return "", "", fmt.Errorf("image is too large (%dx%d)", cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", "", fmt.Errorf("not a supported image: %v", err)
	}
	base := srcSHA[:16]
	key = fmt.Sprintf("public/images/%d/%s.webp", modelID, base)
	thumbKey = fmt.Sprintf("public/images/%d/%s_thumb.webp", modelID, base)
	if err := writeWebP(s.abs(key), resizeTo(img, fullMaxWidth), 82); err != nil {
		return "", "", err
	}
	if err := writeWebP(s.abs(thumbKey), resizeTo(img, thumbMaxWidth), 75); err != nil {
		os.Remove(s.abs(key))
		return "", "", err
	}
	return key, thumbKey, nil
}

func resizeTo(src image.Image, maxW int) image.Image {
	b := src.Bounds()
	if b.Dx() <= maxW {
		return src
	}
	h := b.Dy() * maxW / b.Dx()
	if h < 1 {
		h = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, maxW, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	return dst
}

// writeWebP writes atomically (temp file + rename).
func writeWebP(path string, img image.Image, quality int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, webp.Options{Quality: quality}); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
