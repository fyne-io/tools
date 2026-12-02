package mobile

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nfnt/resize"

	"fyne.io/tools/cmd/fyne/internal/util"
)

// tvosBrandAssets is the name of the asset catalog entry that holds the icons of a tvOS app.
const tvosBrandAssets = "App Icon & Top Shelf Image"

// tvosIconScale is how much of the height of a tvOS image the app icon fills.
// Position the icon in the middle with a parallax effect.
const (
	tvosIconScale     = 0.7
	tvosTopShelfScale = 0.5
)

// tvosDefaultBackground is used behind an icon that is transparent at its edge
// when the app does not set a splash background.
var tvosDefaultBackground = color.NRGBA{R: 0x1e, G: 0x1e, B: 0x22, A: 0xff}

type tvosBrandAsset struct {
	Filename string `json:"filename"`
	Idiom    string `json:"idiom"`
	Role     string `json:"role"`
	Size     string `json:"size"`
}

type tvosImage struct {
	Filename string `json:"filename"`
	Idiom    string `json:"idiom"`
	Scale    string `json:"scale"`
}

var tvosAssetInfo = map[string]any{"author": "xcode", "version": 1}

// writeTVOSAssets creates the icon and top shelf images that tvOS requires in the
// asset catalog at dir. They are made from the app icon, placed over a background
// colour. That is the given "#RRGGBB" value, or the colour at the edge of the icon,
// or a dark default if the icon is transparent there.
func writeTVOSAssets(dir, iconPath, background string) error {
	in, err := os.Open(iconPath)
	if err != nil {
		return err
	}
	icon, err := png.Decode(in)
	_ = in.Close()
	if err != nil {
		return fmt.Errorf("failed to decode PNG %s: %w", iconPath, err)
	}

	bg, err := tvosBackground(icon, background)
	if err != nil {
		return err
	}

	if err := writeTVOSJSON(filepath.Join(dir, "Contents.json"), map[string]any{"info": tvosAssetInfo}); err != nil {
		return err
	}
	brand := filepath.Join(dir, tvosBrandAssets+".brandassets")
	err = writeTVOSJSON(filepath.Join(brand, "Contents.json"), map[string]any{
		"assets": []tvosBrandAsset{
			{Filename: "App Icon - App Store.imagestack", Idiom: "tv", Role: "primary-app-icon", Size: "1280x768"},
			{Filename: "App Icon.imagestack", Idiom: "tv", Role: "primary-app-icon", Size: "400x240"},
			{Filename: "Top Shelf Image Wide.imageset", Idiom: "tv", Role: "top-shelf-image-wide", Size: "2320x720"},
			{Filename: "Top Shelf Image.imageset", Idiom: "tv", Role: "top-shelf-image", Size: "1920x720"},
		},
		"info": tvosAssetInfo,
	})
	if err != nil {
		return err
	}

	//revive:disable:add-constant
	if err := writeTVOSImageStack(filepath.Join(brand, "App Icon.imagestack"), icon, bg, 400, 240, 1, 2); err != nil {
		return err
	}
	if err := writeTVOSImageStack(filepath.Join(brand, "App Icon - App Store.imagestack"), icon, bg, 1280, 768, 1); err != nil {
		return err
	}
	shelf := func(w, h, scale int) image.Image {
		return tvosCompose(icon, &bg, w*scale, h*scale, tvosTopShelfScale)
	}
	if err := writeTVOSImageSet(filepath.Join(brand, "Top Shelf Image.imageset"), "shelf", 1920, 720, shelf, 1, 2); err != nil {
		return err
	}
	return writeTVOSImageSet(filepath.Join(brand, "Top Shelf Image Wide.imageset"), "shelf", 2320, 720, shelf, 1, 2)
	//revive:enable:add-constant
}

// writeTVOSImageStack writes a layered image, with the icon in front of a plain background
// so that tvOS can move the layers apart when the icon is focused.
func writeTVOSImageStack(dir string, icon image.Image, bg color.NRGBA, w, h int, scales ...int) error {
	layers := []struct {
		name  string
		image func(w, h, scale int) image.Image
	}{
		{"Front", func(w, h, scale int) image.Image {
			return tvosCompose(icon, nil, w*scale, h*scale, tvosIconScale)
		}},
		{"Back", func(w, h, scale int) image.Image {
			return tvosCompose(nil, &bg, w*scale, h*scale, 0)
		}},
	}

	var names []map[string]string
	for _, layer := range layers {
		names = append(names, map[string]string{"filename": layer.name + ".imagestacklayer"})

		layerDir := filepath.Join(dir, layer.name+".imagestacklayer")
		if err := writeTVOSJSON(filepath.Join(layerDir, "Contents.json"), map[string]any{"info": tvosAssetInfo}); err != nil {
			return err
		}
		err := writeTVOSImageSet(filepath.Join(layerDir, "Content.imageset"), strings.ToLower(layer.name), w, h, layer.image, scales...)
		if err != nil {
			return err
		}
	}

	return writeTVOSJSON(filepath.Join(dir, "Contents.json"), map[string]any{"layers": names, "info": tvosAssetInfo})
}

// writeTVOSImageSet writes an image of the given point size at each of the scales requested.
func writeTVOSImageSet(dir, name string, w, h int, render func(w, h, scale int) image.Image, scales ...int) error {
	if err := os.MkdirAll(dir, util.PermUserReadWriteExec|util.PermGroupRead|util.PermGroupExec); err != nil {
		return err
	}

	var images []tvosImage
	for _, scale := range scales {
		file := name + ".png"
		if scale > 1 {
			file = name + "@" + strconv.Itoa(scale) + "x.png"
		}
		images = append(images, tvosImage{Filename: file, Idiom: "tv", Scale: strconv.Itoa(scale) + "x"})

		out, err := os.Create(filepath.Join(dir, file))
		if err != nil {
			return err
		}
		err = png.Encode(out, render(w, h, scale))
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}

	return writeTVOSJSON(filepath.Join(dir, "Contents.json"), map[string]any{"images": images, "info": tvosAssetInfo})
}

// tvosCompose returns an image of the given size, filled with bg if it is set, with
// the icon (if set) centred and sized to iconScale of the image height.
func tvosCompose(icon image.Image, bg *color.NRGBA, w, h int, iconScale float64) image.Image {
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	if bg != nil {
		draw.Draw(out, out.Bounds(), image.NewUniform(*bg), image.Point{}, draw.Src)
	}
	if icon == nil {
		return out
	}

	size := int(float64(h) * iconScale)
	scaled := resize.Resize(uint(size), uint(size), icon, resize.Lanczos3)
	at := image.Pt((w-size)/2, (h-size)/2)
	draw.Draw(out, image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))}, scaled, scaled.Bounds().Min, draw.Over)
	return out
}

// tvosBackground works out the colour to place behind the icon.
func tvosBackground(icon image.Image, hex string) (color.NRGBA, error) {
	if hex != "" {
		value := strings.TrimPrefix(hex, "#")
		rgb, err := strconv.ParseUint(value, 16, 32)
		if err != nil || len(value) != 6 {
			return color.NRGBA{}, fmt.Errorf("invalid background colour %q, expected #RRGGBB", hex)
		}
		return color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 0xff}, nil
	}

	// an icon that fills its square will blend in to a background of the same colour
	b := icon.Bounds()
	edge, _ := color.NRGBAModel.Convert(icon.At(b.Min.X, b.Min.Y+b.Dy()/2)).(color.NRGBA)
	if edge.A == 0xff {
		return edge, nil
	}
	return tvosDefaultBackground, nil
}

func writeTVOSJSON(path string, content any) error {
	if err := os.MkdirAll(filepath.Dir(path), util.PermUserReadWriteExec|util.PermGroupRead|util.PermGroupExec); err != nil {
		return err
	}
	data, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, util.PermUserRead|util.PermUserWrite|util.PermGroupRead)
}
