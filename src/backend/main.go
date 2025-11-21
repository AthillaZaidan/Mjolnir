package main

import (
	"fmt"
	algeo "mjolnir-backend/math"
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
	mapper, err := preprocess.LoadMapper("data/mapper.json")
	if err != nil {
		panic(err)
	}

	allTokens, tokenCounts := preprocess.ProcessAllTexts(mapper, "data")

	vocab, vocabList := preprocess.BuildVocabs(allTokens)
	fmt.Println("Vocab size:", len(vocab))
	fmt.Println("Vocab list size:", len(vocabList))

	tdm, docFreq := preprocess.BuildTermDocumentMatrix(allTokens, vocab)
	rows, cols := tdm.Dims()

	fmt.Printf("Term-Document Matrix size: %d x %d\n", rows, cols)
	fmt.Printf("Token counts length: %v\n", len(tokenCounts))
	fmt.Printf("Document frequency vector length: %v\n", len(docFreq))

	tf_idf := algeo.Build_TF_IDF(tdm, tokenCounts, docFreq)
	fmt.Printf("TF-IDF matrix size: %d x %d\n", tf_idf.RawMatrix().Rows, tf_idf.RawMatrix().Cols)
}
