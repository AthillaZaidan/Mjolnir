package preprocess

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"
)

func LoadCoverAsVector(basePath string, relPath string) ([]float64, error) {
	full := filepath.Join(basePath, relPath)

	f, err := os.Open(full)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, err := jpeg.Decode(f)
	if err != nil {
		return nil, err
	}

	// Convert to Gray
	gray := image.NewGray(img.Bounds())
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			gray.Set(x, y, img.At(x, y))
		}
	}

	return FlattenGray(gray), nil
}

func ProcessAllCovers(mapper Mapper, basePath string) ([][]float64, error) {
	start := time.Now()

	vectors := [][]float64{}
	count := 0

	for id, entry := range mapper {
		vec, err := LoadCoverAsVector(basePath, entry.Cover)
		if err != nil {
			fmt.Println("Failed:", id, err)
			continue
		}

		vectors = append(vectors, vec)
		count++
	}

	elapsed := time.Since(start)
	fmt.Printf("Processed %d images in %v\n", count, elapsed)

	return vectors, nil
}
