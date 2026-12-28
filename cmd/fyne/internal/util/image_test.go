package util

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWriteScaledPNG(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.png")
	f, err := os.Create(src)
	assert.Nil(t, err)
	assert.Nil(t, png.Encode(f, image.NewRGBA(image.Rect(0, 0, 64, 64))))
	assert.Nil(t, f.Close())

	dst := filepath.Join(dir, "out.png")
	assert.Nil(t, WriteScaledPNG(src, dst, 16))

	f, err = os.Open(dst)
	assert.Nil(t, err)
	defer f.Close()
	conf, err := png.DecodeConfig(f)
	assert.Nil(t, err)
	assert.Equal(t, 16, conf.Width)
	assert.Equal(t, 16, conf.Height)

	assert.NotNil(t, WriteScaledPNG(filepath.Join(dir, "missing.png"), dst, 16))
}

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d"><rect width="%d" height="%d" fill="#ff0000"/></svg>`

func TestRasterizeSVG(t *testing.T) {
	img, err := RasterizeSVG([]byte(fmt.Sprintf(testSVG, 10, 10, 10, 10)), 32)
	assert.Nil(t, err)
	assert.Equal(t, image.Rect(0, 0, 32, 32), img.Bounds())
	assert.Equal(t, color.RGBA{R: 0xff, A: 0xff}, img.At(16, 16))

	// wide images are centred in a square
	img, err = RasterizeSVG([]byte(fmt.Sprintf(testSVG, 20, 10, 20, 10)), 32)
	assert.Nil(t, err)
	assert.Equal(t, image.Rect(0, 0, 32, 32), img.Bounds())
	assert.Equal(t, color.RGBA{}, img.At(16, 2))
	assert.Equal(t, color.RGBA{R: 0xff, A: 0xff}, img.At(16, 16))
	assert.Equal(t, color.RGBA{}, img.At(16, 29))

	_, err = RasterizeSVG([]byte("not an svg"), 32)
	assert.NotNil(t, err)
	_, err = RasterizeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 32)
	assert.NotNil(t, err)
}

func TestWriteScaledPNG_SVG(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.SVG")
	assert.Nil(t, os.WriteFile(src, []byte(fmt.Sprintf(testSVG, 10, 10, 10, 10)), 0o600))

	dst := filepath.Join(dir, "out.png")
	assert.Nil(t, WriteScaledPNG(src, dst, 48))

	f, err := os.Open(dst)
	assert.Nil(t, err)
	defer f.Close()
	conf, err := png.DecodeConfig(f)
	assert.Nil(t, err)
	assert.Equal(t, 48, conf.Width)
	assert.Equal(t, 48, conf.Height)
}
