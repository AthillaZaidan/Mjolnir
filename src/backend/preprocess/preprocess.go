package preprocess

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"

	"gonum.org/v1/gonum/mat"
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

func TokenizeTxt(txt string) []string {
	tokens := NormalTokenizer(txt)
	stemmed := Stemmer(tokens)
	cleaned := RemoveStopWords(stemmed)
	return cleaned
}

func ProcessAllTexts(mapper Mapper, basePath string) ([][]string, []int) {
	start := time.Now()

	allTokens := [][]string{}
	tokenCounts := []int{}

	count := 0

	for _, entry := range mapper {
		txt, err := LoadText(filepath.Join(basePath, entry.Txt))
		if err != nil {
			panic(err)
		}

		processed := TokenizeTxt(txt)
		allTokens = append(allTokens, processed)
		tokenCounts = append(tokenCounts, len(processed))
		fmt.Println("Processed text:", entry.Txt, "tokens:", len(processed))
		count++
	}

	elapsed := time.Since(start)
	fmt.Printf("Processed %d allTokens in %v\n", count, elapsed)

	return allTokens, tokenCounts
}

func BuildVocabs(allTokens [][]string) (map[string]int, []string) {
	start := time.Now()
	vocab := map[string]int{}
	vocabList := []string{}

	for _, tokens := range allTokens {
		for _, token := range tokens {
			if _, exists := vocab[token]; !exists {
				vocab[token] = len(vocabList)
				vocabList = append(vocabList, token)
			}
		}
	}

	elapsed := time.Since(start)
	fmt.Printf("Built vocabs in %v\n", elapsed)

	return vocab, vocabList
}

// Matrix size is m x n, m = vocabs and n = documents
func BuildTermDocumentMatrix(allTokens [][]string, vocab map[string]int) (*mat.Dense, []int) {
	m := len(vocab)
	n := len(allTokens)

	start := time.Now()

	data := make([]float64, m*n)
	docFreq := make([]int, m) 

	for j, tokens := range allTokens {
		freq := make(map[string]int, len(tokens)/2)

		for _, tok := range tokens {
			freq[tok]++
		}

		for token, count := range freq {
			if row, exists := vocab[token]; exists {
				data[row*n+j] = float64(count)
				docFreq[row]++ 
			}
		}
	}

	// save as gonum matrix
	A := mat.NewDense(m, n, data)

	elapsed := time.Since(start)
	fmt.Printf("Built term-document matrix in %v\n", elapsed)
	return A, docFreq
}
