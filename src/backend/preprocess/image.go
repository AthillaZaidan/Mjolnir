package preprocess

import (
	"image"
	"image/color"
	"os"
	"path/filepath"

	"github.com/nfnt/resize"
)

func LoadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	return img, err
}

func Resize(img image.Image, w, h uint) image.Image {
	return resize.Resize(w, h, img, resize.Lanczos3)
}

func ToGray(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			R := float64(r) / 65535.0
			G := float64(g) / 65535.0
			B := float64(b) / 65535.0
			lum := 0.299*R + 0.587*G + 0.114*B
			gray.SetGray(x, y, color.Gray{uint8(lum * 255)})
		}
	}
	return gray
}

func FlattenGray(img *image.Gray) []float64 {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := make([]float64, w*h)

	idx := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out[idx] = float64(img.GrayAt(x, y).Y) / 255.0
			idx++
		}
	}
	return out
}

func ProcessImage(path string, w, h uint) ([]float64, error) {
	absPath, _ := filepath.Abs(path)
	img, err := LoadImage(absPath)
	if err != nil {
		return nil, err
	}

	resized := Resize(img, w, h)
	gray := ToGray(resized)
	return FlattenGray(gray), nil
}
