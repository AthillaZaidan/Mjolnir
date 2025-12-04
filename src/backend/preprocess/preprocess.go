package preprocess

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"gonum.org/v1/gonum/mat"
)

func ProcessAllCovers(mapper Mapper, basePath string) ([][]float64, error) {
	start := time.Now()

	vectors := [][]float64{}
	count := 0

	for id, entry := range mapper {
		vec, err := ProcessCoverImage(basePath, entry.Cover)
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

func ProcessAllTexts(mapper Mapper, basePath string, ids []string) ([][]string, []int) {
	start := time.Now()

	// Convert mapper to slice for indexed access
	entries := make([]struct {
		id    string
		entry BookEntry
	}, 0, len(mapper))

	if len(ids) > 0 {
		entries = make([]struct {
			id    string
			entry BookEntry
		}, 0, len(ids))
		for _, id := range ids {
			entry, amanbanget := mapper[id]
			if !amanbanget {
				continue
			}
			entries = append(entries, struct {
				id    string
				entry BookEntry
			}{id, entry})
		}
	} else {
		for id, entry := range mapper {
			entries = append(entries, struct {
				id    string
				entry BookEntry
			}{id, entry})
		}
	}

	n := len(entries)
	allTokens := make([][]string, n)
	tokenCounts := make([]int, n)

	numWorkers := 8
	var wg sync.WaitGroup

	// Channel to distribute work
	jobs := make(chan int, n)

	// Start workers
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				entry := entries[idx].entry
				txt, err := LoadText(filepath.Join(basePath, entry.Txt))
				if err != nil {
					fmt.Println("Error loading:", entry.Txt, err)
					continue
				}

				processed := TokenizeTxt(txt)
				allTokens[idx] = processed
				tokenCounts[idx] = len(processed)
				fmt.Println("Processed text:", entry.Txt, "tokens:", len(processed))
			}
		}()
	}

	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	elapsed := time.Since(start)
	fmt.Printf("Processed %d documents in %v (parallel with %d workers)\n", n, elapsed, numWorkers)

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

	// Use mutex to protect shared docFreq array
	var mu sync.Mutex
	var wg sync.WaitGroup

	numWorkers := 8
	jobs := make(chan int, n)

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			localDocFreq := make([]int, m) // Thread-local counter

			for j := range jobs {
				tokens := allTokens[j]
				freq := make(map[string]int, len(tokens)/2)

				for _, tok := range tokens {
					freq[tok]++
				}

				for token, count := range freq {
					if row, exists := vocab[token]; exists {
						data[row*n+j] = float64(count)
						localDocFreq[row]++
					}
				}
			}

			// Merge local counts into global docFreq
			mu.Lock()
			for i := 0; i < m; i++ {
				docFreq[i] += localDocFreq[i]
			}
			mu.Unlock()
		}()
	}

	// Send jobs
	for j := 0; j < n; j++ {
		jobs <- j
	}
	close(jobs)

	wg.Wait()

	// save as gonum matrix
	A := mat.NewDense(m, n, data)

	elapsed := time.Since(start)
	fmt.Printf("Built term-document matrix in %v (parallel with %d workers)\n", elapsed, numWorkers)
	return A, docFreq
}
