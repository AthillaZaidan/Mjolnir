package preprocess

import (
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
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

/*
* histogram eq normalize the image contrast 
* gunakan metode ini untuk spreading pixel intentsities di range [0, 255]
*/
func HistogramEqualization(img *image.Gray) *image.Grfoay {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	totalPixels := float64(w * h)

	histogram := make([]int, 256)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			intensity := img.GrayAt(x, y).Y
			histogram[intensity]++
		}
	}

	cdf := make([]float64, 256)
	cdf[0] = float64(histogram[0]) / totalPixels
	for i := 1; i < 256; i++ {
		cdf[i] = cdf[i-1] + float64(histogram[i])/totalPixels
	}

	cdfMin := 0.0
	for i := 0; i < 256; i++ {
		if cdf[i] > 0 {
			cdfMin = cdf[i]
			break
		}
	}

	lookup := make([]uint8, 256)
	for i := 0; i < 256; i++ {
		if cdf[i] > 0 {
			equalized := (cdf[i] - cdfMin) / (1.0 - cdfMin) * 255.0
			lookup[i] = uint8(math.Round(equalized))
		} else {
			lookup[i] = 0
		}
	}

	result := image.NewGray(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			original := img.GrayAt(x, y).Y
			result.SetGray(x, y, color.Gray{lookup[original]})
		}
	}

	return result
}

func CLAHE(img *image.Gray, gridSize int, clipLimit float64) *image.Gray {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	if gridSize <= 0 {
		gridSize = 8
	}
	if clipLimit <= 0 {
		clipLimit = 2.0
	}

	tileW := w / gridSize
	tileH := h / gridSize

	if tileW < 1 {
		tileW = 1
	}
	if tileH < 1 {
		tileH = 1
	}

	lookupTables := make([][][]uint8, gridSize)
	for ty := 0; ty < gridSize; ty++ {
		lookupTables[ty] = make([][]uint8, gridSize)
		for tx := 0; tx < gridSize; tx++ {
			x1 := tx * tileW
			y1 := ty * tileH
			x2 := x1 + tileW
			y2 := y1 + tileH

			if tx == gridSize-1 {
				x2 = w
			}
			if ty == gridSize-1 {
				y2 = h
			}

			histogram := make([]float64, 256)
			tilePixels := 0
			for y := y1; y < y2; y++ {
				for x := x1; x < x2; x++ {
					histogram[img.GrayAt(x+bounds.Min.X, y+bounds.Min.Y).Y]++
					tilePixels++
				}
			}

			clipThreshold := clipLimit * float64(tilePixels) / 256.0
			excess := 0.0
			for i := 0; i < 256; i++ {
				if histogram[i] > clipThreshold {
					excess += histogram[i] - clipThreshold
					histogram[i] = clipThreshold
				}
			}

			redistribution := excess / 256.0
			for i := 0; i < 256; i++ {
				histogram[i] += redistribution
			}

			cdf := make([]float64, 256)
			cdf[0] = histogram[0]
			for i := 1; i < 256; i++ {
				cdf[i] = cdf[i-1] + histogram[i]
			}

			lookup := make([]uint8, 256)
			cdfMin := cdf[0]
			cdfMax := cdf[255]
			for i := 0; i < 256; i++ {
				if cdfMax > cdfMin {
					lookup[i] = uint8(math.Round((cdf[i] - cdfMin) / (cdfMax - cdfMin) * 255.0))
				} else {
					lookup[i] = uint8(i)
				}
			}

			lookupTables[ty][tx] = lookup
		}
	}

	result := image.NewGray(bounds)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			tx := x / tileW
			ty := y / tileH
			if tx >= gridSize {
				tx = gridSize - 1
			}
			if ty >= gridSize {
				ty = gridSize - 1
			}

			pixel := img.GrayAt(x+bounds.Min.X, y+bounds.Min.Y).Y
			equalized := lookupTables[ty][tx][pixel]
			result.SetGray(x, y, color.Gray{equalized})
		}
	}

	return result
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

func FlattenGrayWithHistEq(img *image.Gray) []float64 {
	equalized := HistogramEqualization(img)
	return FlattenGray(equalized)
}

func FlattenGrayWithCLAHE(img *image.Gray, gridSize int, clipLimit float64) []float64 {
	equalized := CLAHE(img, gridSize, clipLimit)
	return FlattenGray(equalized)
}

// Full pipeline for 200x300 JPG -> grayscale -> normalized vector
func ProcessCoverImage(basePath string, relPath string) ([]float64, error) {
	path := filepath.Join(basePath, relPath)
	img, err := LoadIMG(path)
	if err != nil {
		return nil, err
	}

	gray := ToGray(img)
	// Apply histogram equalization to normalize lighting
	equalized := HistogramEqualization(gray)
	vec := FlattenGray(equalized)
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
	// Apply CLAHE with 8x8 grid and clip limit 2.0
	equalized := CLAHE(gray, 8, 2.0)
	vec := FlattenGray(equalized)
	return vec, nil
}
