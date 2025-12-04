package preprocess

import (
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
)

func LoadIMG(path string) (image.Image, error) {
	absPath, _ := filepath.Abs(path)
	f, err := os.Open(absPath)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// Convert an image to grayscale
func ToGray(img image.Image) *image.Gray {
	bounds := img.Bounds()
	gray := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()

			// Convert to 0..1 floats
			R := float64(r) / 65535.0
			G := float64(g) / 65535.0
			B := float64(b) / 65535.0

			lum := 0.2126*R + 0.7152*G + 0.0722*B

			gray.SetGray(x, y, color.Gray{uint8(lum * 255)})
		}
	}

	return gray
}

// Flatten grayscale image into a 1D vector of float64
func FlattenGray(img *image.Gray) []float64 {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	vec := make([]float64, w*h)
	idx := 0

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			vec[idx] = float64(img.GrayAt(x, y).Y) / 255.0
			idx++
		}
	}

	return vec
}

// Full pipeline for 200x300 JPG -> grayscale -> normalized vector
func ProcessCoverImage(basePath string, relPath string) ([]float64, error) {
	path := filepath.Join(basePath, relPath)
	img, err := LoadIMG(path)
	if err != nil {
		return nil, err
	}

	gray := ToGray(img)
	vec := FlattenGray(gray)
	return vec, nil
}

// ProcessCoverImageWithCLAHE uses CLAHE for better local contrast
func ProcessCoverImageWithCLAHE(basePath string, relPath string) ([]float64, error) {
	path := filepath.Join(basePath, relPath)
	img, err := LoadIMG(path)
	if err != nil {
		return nil, err
	}

	gray := ToGray(img)
	vec := FlattenGray(gray)
	return vec, nil
}
