package mobile

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTestIcon(t *testing.T, fill color.Color) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(img, img.Bounds(), image.NewUniform(fill), image.Point{}, draw.Src)

	path := filepath.Join(t.TempDir(), "Icon.png")
	out, err := os.Create(path)
	require.NoError(t, err)
	require.NoError(t, png.Encode(out, img))
	require.NoError(t, out.Close())
	return path
}

func readTestPNG(t *testing.T, path string) image.Image {
	t.Helper()
	in, err := os.Open(path)
	require.NoError(t, err)
	img, err := png.Decode(in)
	require.NoError(t, in.Close())
	require.NoError(t, err)
	return img
}

func TestWriteTVOSAssets(t *testing.T) {
	red := color.NRGBA{R: 0xff, A: 0xff}
	dir := filepath.Join(t.TempDir(), "Images.xcassets")
	require.NoError(t, writeTVOSAssets(dir, writeTestIcon(t, red), "#102030"))

	brand := filepath.Join(dir, tvosBrandAssets+".brandassets")
	sizes := map[string]image.Point{
		"App Icon.imagestack/Front.imagestacklayer/Content.imageset/front.png":             {X: 400, Y: 240},
		"App Icon.imagestack/Front.imagestacklayer/Content.imageset/front@2x.png":          {X: 800, Y: 480},
		"App Icon.imagestack/Back.imagestacklayer/Content.imageset/back.png":               {X: 400, Y: 240},
		"App Icon.imagestack/Back.imagestacklayer/Content.imageset/back@2x.png":            {X: 800, Y: 480},
		"App Icon - App Store.imagestack/Front.imagestacklayer/Content.imageset/front.png": {X: 1280, Y: 768},
		"App Icon - App Store.imagestack/Back.imagestacklayer/Content.imageset/back.png":   {X: 1280, Y: 768},
		"Top Shelf Image.imageset/shelf.png":                                               {X: 1920, Y: 720},
		"Top Shelf Image.imageset/shelf@2x.png":                                            {X: 3840, Y: 1440},
		"Top Shelf Image Wide.imageset/shelf.png":                                          {X: 2320, Y: 720},
		"Top Shelf Image Wide.imageset/shelf@2x.png":                                       {X: 4640, Y: 1440},
	}
	for file, size := range sizes {
		assert.Equal(t, size, readTestPNG(t, filepath.Join(brand, file)).Bounds().Size(), file)
	}

	for _, contents := range []string{
		"Contents.json",
		tvosBrandAssets + ".brandassets/Contents.json",
		tvosBrandAssets + ".brandassets/App Icon.imagestack/Contents.json",
		tvosBrandAssets + ".brandassets/App Icon.imagestack/Front.imagestacklayer/Contents.json",
		tvosBrandAssets + ".brandassets/App Icon.imagestack/Front.imagestacklayer/Content.imageset/Contents.json",
		tvosBrandAssets + ".brandassets/Top Shelf Image.imageset/Contents.json",
	} {
		assert.FileExists(t, filepath.Join(dir, contents))
	}

	background := color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	back := readTestPNG(t, filepath.Join(brand, "App Icon.imagestack/Back.imagestacklayer/Content.imageset/back.png"))
	assert.Equal(t, background, color.NRGBAModel.Convert(back.At(200, 120)))

	// the front layer has the icon in the middle and nothing around it
	front := readTestPNG(t, filepath.Join(brand, "App Icon.imagestack/Front.imagestacklayer/Content.imageset/front.png"))
	assert.Equal(t, red, color.NRGBAModel.Convert(front.At(200, 120)))
	assert.Equal(t, color.NRGBA{}, color.NRGBAModel.Convert(front.At(5, 5)))

	// the top shelf is the icon over the background
	shelf := readTestPNG(t, filepath.Join(brand, "Top Shelf Image.imageset/shelf.png"))
	assert.Equal(t, red, color.NRGBAModel.Convert(shelf.At(960, 360)))
	assert.Equal(t, background, color.NRGBAModel.Convert(shelf.At(5, 5)))
}

func TestTVOSBackground(t *testing.T) {
	opaque := image.NewUniform(color.NRGBA{G: 0x80, A: 0xff})
	transparent := image.NewNRGBA(image.Rect(0, 0, 8, 8))

	bg, err := tvosBackground(opaque, "")
	require.NoError(t, err)
	assert.Equal(t, color.NRGBA{G: 0x80, A: 0xff}, bg, "an icon that fills its square sets the colour")

	bg, err = tvosBackground(transparent, "")
	require.NoError(t, err)
	assert.Equal(t, tvosDefaultBackground, bg)

	bg, err = tvosBackground(transparent, "#ff8000")
	require.NoError(t, err)
	assert.Equal(t, color.NRGBA{R: 0xff, G: 0x80, A: 0xff}, bg)

	_, err = tvosBackground(transparent, "orange")
	assert.Error(t, err)
}
