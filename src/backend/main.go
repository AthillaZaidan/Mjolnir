package main

import (
	"fmt"
	preprocess "mjolnir-backend/preprocess"
)

// func main() {
// 	// 1. Load mapper.json
// 	mapper, err := preprocess.LoadMapper("data/mapper.json")
// 	if err != nil {
// 		panic(err)
// 	}

// 	// 2. Process all covers → [][]float64
// 	vectors, err := preprocess.ProcessAllCovers(mapper, "data")
// 	if err != nil {
// 		panic(err)
// 	}

// 	fmt.Println("Loaded vectors:", len(vectors))

// 	// 3. Convert vectors → matrix X (d x N)
// 	X := algeo.VectorsToMatrix(vectors)
// 	fmt.Println("Data matrix size:", X.Rows(), "x", X.Cols())

// 	// 4. Run PCA
// 	start := time.Now()
// 	pca := algeo.NewPCAModel()
// 	fmt.Println("Training PCA model...")
// 	fmt.Println("(Computing eigendecomposition of 523x523 matrix, not 60000x60000)")
// 	if err := pca.Fit(X, 100, 1e-12, 50); err != nil {
// 		panic(err)
// 	}

// 	// 5. Pick first image vector and transform/reconstruct
// 	y, err := pca.Transform(vectors[0])
// 	if err != nil {
// 		panic(err)
// 	}

// 	xrec, err := pca.InverseTransform(y)
// 	if err != nil {
// 		panic(err)
// 	}

// 	elapsed := time.Since(start)

// 	fmt.Println("PCA training finished in:", elapsed)

// 	fmt.Println("Mean dimension:", len(pca.Mean))
// 	fmt.Println("Eigenvector matrix Uk size:", pca.Uk.RawMatrix().Rows, "x", pca.Uk.RawMatrix().Cols)
// 	fmt.Println("Example PCA projection length:", len(y))
// 	fmt.Println("Example reconstruction length:", len(xrec))
// }

func main() {
	// 1. Load mapper.json
	mapper, err := preprocess.LoadMapper("data/mapper.json")
	if err != nil {
		panic(err)
	}

	vocab := map[string]int{}
	vocabList := []string{}

	allTokens, err := preprocess.ProcessAllTexts(mapper, "data")
	if err != nil {
		panic(err)
	}

	vocab, vocabList = preprocess.BuildVocabs(allTokens)
	fmt.Println("Vocab size:", len(vocab))
	fmt.Println("Vocab list size:", len(vocabList))

	tdm := preprocess.BuildTermDocumentMatrix(allTokens, vocab)
	fmt.Println("Term-Document Matrix size:", len(tdm), "x", len(tdm[0]))
}
