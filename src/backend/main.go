package main

import (
	"fmt"
	algeo "mjolnir-backend/math"
	preprocess "mjolnir-backend/preprocess"
	"time"
)

func main() {
	// 1. Load mapper.json
	mapper, err := preprocess.LoadMapper("data/mapper.json")
	if err != nil {
		panic(err)
	}

	// 2. Process all covers → [][]float64
	vectors, err := preprocess.ProcessAllCovers(mapper, "data")
	if err != nil {
		panic(err)
	}

	fmt.Println("Loaded vectors:", len(vectors))

	// 3. Convert vectors → matrix X (d x N)
	X := algeo.VectorsToMatrix(vectors)
	fmt.Println("Data matrix size:", X.Rows(), "x", X.Cols())

	// 4. Run PCA
	start := time.Now()
	pca := algeo.NewPCAModel()
	fmt.Println("Training PCA model...")
	fmt.Println("(Computing eigendecomposition of 523x523 matrix")
	if err := pca.Fit(X, 15, 1e-12, 100); err != nil {
		panic(err)
	}

	// 5. Pick first image vector and transform/reconstruct
	y, err := pca.Transform(vectors[0])
	if err != nil {
		panic(err)
	}

	xrec, err := pca.InverseTransform(y)
	if err != nil {
		panic(err)
	}

	elapsed := time.Since(start)

	fmt.Println("PCA training finished in:", elapsed)

	fmt.Println("Mean dimension:", len(pca.Mean))
	fmt.Println("Eigenvector matrix Uk size:", pca.Uk.RawMatrix().Rows, "x", pca.Uk.RawMatrix().Cols)
	fmt.Println("Example PCA projection length:", len(y))
	fmt.Println("Example reconstruction length:", len(xrec))
}

// func main() {
// 	mapper, err := preprocess.LoadMapper("data/mapper.json")
// 	if err != nil {
// 		panic(err)
// 	}

// 	start := time.Now()

// 	// Extract document IDs from mapper
// 	docIDs := make([]string, 0, len(mapper))
// 	for id := range mapper {
// 		docIDs = append(docIDs, id)
// 	}
// 	fmt.Printf("Loaded %d documents\n", len(docIDs))

// 	allTokens, tokenCounts := preprocess.ProcessAllTexts(mapper, "data")

// 	vocab, vocabList := preprocess.BuildVocabs(allTokens)
// 	fmt.Println("Vocab size:", len(vocab))
// 	fmt.Println("Vocab list size:", len(vocabList))

// 	tdm, docFreq := preprocess.BuildTermDocumentMatrix(allTokens, vocab)
// 	rows, cols := tdm.Dims()

// 	fmt.Printf("Term-Document Matrix size: %d x %d\n", rows, cols)
// 	fmt.Printf("Token counts length: %v\n", len(tokenCounts))
// 	fmt.Printf("Document frequency vector length: %v\n", len(docFreq))

// 	tf_idf := algeo.Build_TF_IDF(tdm, tokenCounts, docFreq)
// 	fmt.Printf("TF-IDF matrix size: %d x %d\n", tf_idf.RawMatrix().Rows, tf_idf.RawMatrix().Cols)

// 	// Create and fit LSA model
// 	lsa := algeo.NewLSAModel()
// 	fmt.Println("\nTraining LSA model with k=50...")
// 	if err := lsa.Fit(&tf_idf, 50, docIDs, vocab, vocabList); err != nil {
// 		panic(err)
// 	}

// 	fmt.Printf("LSA model trained successfully\n")
// 	fmt.Printf("Document representation size: %d x %d\n", lsa.DocRep.RawMatrix().Rows, lsa.DocRep.RawMatrix().Cols)
// 	fmt.Printf("Normalized document representation size: %d x %d\n", lsa.DocNorm.RawMatrix().Rows, lsa.DocNorm.RawMatrix().Cols)

// 	// Test: Get vector for first document
// 	firstDocID := docIDs[0]
// 	vec, ok := lsa.GetDocumentVector(firstDocID)
// 	if ok {
// 		fmt.Printf("\nDocument '%s' (%s) LSA vector (first 5 dims): [", firstDocID, mapper[firstDocID].Title)
// 		for i := 0; i < 5 && i < len(vec); i++ {
// 			fmt.Printf("%.4f ", vec[i])
// 		}
// 		fmt.Println("...]")
// 	}

// 	// Test: Find similar documents
// 	similarIDs, scores, ok := lsa.FindSimilarDocuments(firstDocID, 5)
// 	if ok {
// 		fmt.Printf("\nTop 5 documents similar to '%s':\n", mapper[firstDocID].Title)
// 		for i, id := range similarIDs {
// 			fmt.Printf("  %d. %s (ID: %s, similarity: %.4f)\n", i+1, mapper[id].Title, id, scores[i])
// 		}
// 	}

// 	// Test: Compute similarity between two specific documents
// 	if len(docIDs) >= 2 {
// 		doc1, doc2 := docIDs[0], docIDs[1]
// 		sim, ok := lsa.ComputeSimilarity(doc1, doc2)
// 		if ok {
// 			fmt.Printf("\nSimilarity between '%s' and '%s': %.4f\n",
// 				mapper[doc1].Title, mapper[doc2].Title, sim)
// 		}
// 	}

// 	fmt.Printf("\nTotal preprocessing time: %v\n", time.Since(start))
// }
