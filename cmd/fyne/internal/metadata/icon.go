package metadata

import (
	"bytes"
	"image"
	"image/png"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nfnt/resize"

	"fyne.io/fyne/v2"

	"fyne.io/tools/cmd/fyne/internal/util"
)

// ScaleIcon returns a PNG version of the icon that is no larger than size pixels.
// An SVG icon is rasterised at the requested size.
func ScaleIcon(data fyne.Resource, size int) fyne.Resource {
	var sized image.Image
	if util.IsSVG(data.Name()) {
		img, err := util.RasterizeSVG(data.Content(), size)
		if err != nil {
			fyne.LogError("Failed to rasterise app icon", err)
			return data
		}
		sized = img
	} else {
		img, err := png.Decode(bytes.NewReader(data.Content()))
		if err != nil {
			fyne.LogError("Failed to decode app icon", err)
			return data
		}

		if img.Bounds().Dx() <= size {
			return data
		}
		sized = resize.Resize(uint(size), uint(size), img, resize.Lanczos3)
	}

	smallData := &bytes.Buffer{}
	err := png.Encode(smallData, sized)
	if err != nil {
		fyne.LogError("Failed to encode smaller app icon", err)
		return data
	}

	name := data.Name()
	suffix := "-" + strconv.Itoa(size) + ".png"
	if ext := filepath.Ext(name); len(ext) == 4 && len(name) > 4 {
		name = strings.TrimSuffix(name, ext) + suffix
	} else {
		name = "appicon" + suffix
	}
	return fyne.NewStaticResource(name, smallData.Bytes())
}
