package util

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/fyne-io/oksvg"
	"github.com/nfnt/resize"
	"github.com/srwiley/rasterx"
)

// IsSVG reports whether the file at path is named as an SVG image.
func IsSVG(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".svg")
}

// RasterizeSVG renders the SVG data to a square image of size pixels.
// Graphics that are not square are scaled to fit and centred, preserving their aspect ratio.
func RasterizeSVG(data []byte, size int) (image.Image, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse SVG: %w", err)
	}
	if icon.ViewBox.W <= 0 || icon.ViewBox.H <= 0 {
		return nil, errors.New("SVG has no size, a viewBox or width and height is required")
	}

	w, h := size, size
	if icon.ViewBox.W > icon.ViewBox.H {
		h = max(1, int(float64(size)*icon.ViewBox.H/icon.ViewBox.W+0.5))
	} else if icon.ViewBox.H > icon.ViewBox.W {
		w = max(1, int(float64(size)*icon.ViewBox.W/icon.ViewBox.H+0.5))
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	icon.SetTarget(0, 0, float64(w), float64(h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(w, h, scanner), 1)
	if w == h {
		return img, nil
	}

	square := image.NewRGBA(image.Rect(0, 0, size, size))
	offset := image.Pt((size-w)/2, (size-h)/2)
	draw.Draw(square, img.Bounds().Add(offset), img, image.Point{}, draw.Src)
	return square, nil
}

// WriteSVGAsPNG rasterises the SVG at src to size pixels square and writes it as a PNG to dst.
func WriteSVGAsPNG(src, dst string, size int) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	img, err := RasterizeSVG(data, size)
	if err != nil {
		return fmt.Errorf("failed to rasterise SVG %s: %w", src, err)
	}

	return writePNG(dst, img)
}

// WriteScaledPNG decodes the PNG at src, scales it to size pixels square and writes it to dst.
// An SVG source is rasterised directly at the requested size.
func WriteScaledPNG(src, dst string, size int) error {
	if IsSVG(src) {
		return WriteSVGAsPNG(src, dst, size)
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	img, err := png.Decode(in)
	_ = in.Close()
	if err != nil {
		return fmt.Errorf("failed to decode PNG %s: %w", src, err)
	}

	return writePNG(dst, resize.Resize(uint(size), uint(size), img, resize.Lanczos3))
}

func writePNG(dst string, img image.Image) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	err = png.Encode(out, img)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}
