package metadata

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
)

func TestScaleIcon(t *testing.T) {
	data, err := fyne.LoadResourceFromPath("./testdata/fyne.png")
	assert.Nil(t, err)

	assert.Equal(t, "fyne.png", data.Name())
	img, err := png.Decode(bytes.NewReader(data.Content()))
	assert.Nil(t, err)
	assert.Equal(t, 512, img.Bounds().Dx())

	smallData := ScaleIcon(data, 256)

	assert.Equal(t, "fyne-256.png", smallData.Name())
	img, err = png.Decode(bytes.NewReader(smallData.Content()))
	assert.Nil(t, err)
	assert.Equal(t, 256, img.Bounds().Dx())
}

func TestScaleIcon_SVG(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="#00f"/></svg>`
	data := fyne.NewStaticResource("logo.svg", []byte(svg))

	scaled := ScaleIcon(data, 128)

	assert.Equal(t, "logo-128.png", scaled.Name())
	img, err := png.Decode(bytes.NewReader(scaled.Content()))
	assert.Nil(t, err)
	assert.Equal(t, 128, img.Bounds().Dx())
	assert.Equal(t, 128, img.Bounds().Dy())
}
