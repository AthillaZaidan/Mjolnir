package main

import (
	"fmt"
	algeo "mjolnir-backend/math"
	preprocess "mjolnir-backend/preprocess"
	"time"
)

func main() {
	// Load mapper once for both tests
	mapper, err := preprocess.LoadMapper("data/mapper.json")
	if err != nil {
		panic(err)
	}
	fmt.Println("PCA Test")

	// Process all covers → [][]float64
	vectors, err := preprocess.ProcessAllCovers(mapper, "data")
	if err != nil {
		panic(err)
	}

	fmt.Printf("Loaded %d image vectors\n", len(vectors))

	// Extract image IDs in same order as vectors
	imageIDs := make([]string, 0, len(mapper))
	for id := range mapper {
		imageIDs = append(imageIDs, id)
	}

	// Convert vectors → matrix X (d x N)
	X := algeo.VectorsToMatrix(vectors)
	fmt.Printf("Data matrix size: %d × %d\n", X.Rows(), X.Cols())

	// Run PCA
	startPCA := time.Now()
	pca := algeo.NewPCAModel()
	fmt.Println("\n=== Training PCA Model ===")
	if err := pca.Fit(X, 50, 1e-12, 200); err != nil {
		panic(err)
	}

	elapsedPCA := time.Since(startPCA)
	fmt.Printf("✓ PCA training completed in: %v\n", elapsedPCA)

	// Set image IDs for the model
	if err := pca.SetImageIDs(imageIDs); err != nil {
		panic(err)
	}
	fmt.Printf("✓ Stored coefficient vectors for %d images\n", len(imageIDs))

	// Test similarity search with first image
	fmt.Println("\n=== Testing Image Similarity Search ===")
	queryImage := vectors[0]
	queryID := imageIDs[0]

	fmt.Printf("Query image: %s (%s)\n", queryID, mapper[queryID].Title)

	similarIDs, similarities, err := pca.ComputeImageSimilarity(queryImage, 5)
	if err != nil {
		panic(err)
	}

	fmt.Println("\nTop 5 most similar images:")
	for i, id := range similarIDs {
		title := "Unknown"
		if entry, ok := mapper[id]; ok {
			title = entry.Title
		}
		fmt.Printf("  %d. %s (ID: %s, similarity: %.6f)\n", i+1, title, id, similarities[i])
	}

	fmt.Println("\n=== PCA Summary ===")
	fmt.Printf("✓ Processed %d images\n", len(vectors))
	fmt.Printf("✓ Image dimensions: %d pixels\n", len(vectors[0]))
	fmt.Printf("✓ Reduced to %d PCA components\n", pca.K)
	fmt.Printf("✓ Total time: %v\n", elapsedPCA)

	fmt.Println("LSA TEST")
	startLSA := time.Now()

	// Extract document IDs from mapper
	docIDs := make([]string, 0, len(mapper))
	for id := range mapper {
		docIDs = append(docIDs, id)
	}

	fmt.Printf("Loaded %d documents\n", len(docIDs))

	// Process all texts
	fmt.Println("\n=== Processing Text Documents ===")
	allTokens, tokenCounts := preprocess.ProcessAllTexts(mapper, "data")

	// Build vocabulary
	vocab, vocabList := preprocess.BuildVocabs(allTokens)
	fmt.Printf("✓ Vocabulary size: %d unique terms\n", len(vocab))

	// Build term-document matrix
	tdm, docFreq := preprocess.BuildTermDocumentMatrix(allTokens, vocab)
	rows, cols := tdm.Dims()
	fmt.Printf("✓ Term-Document Matrix: %d terms × %d documents\n", rows, cols)

	// Compute TF-IDF
	tf_idf := algeo.Build_TF_IDF(tdm, tokenCounts, docFreq)
	fmt.Printf("✓ TF-IDF matrix computed\n")

	// Train LSA model
	fmt.Println("\n=== Training LSA Model ===")
	lsa := algeo.NewLSAModel()
	if err := lsa.Fit(&tf_idf, 50, docIDs, vocab, vocabList); err != nil {
		panic(err)
	}

	elapsedLSA := time.Since(startLSA)
	fmt.Printf("✓ LSA model trained successfully in %v\n", elapsedLSA)
	fmt.Printf("✓ Reduced to %d latent semantic components\n", lsa.K)

	// Test: Find similar documents to first document
	fmt.Println("\nFinding Similar Documents")
	firstDocID := docIDs[0]
	fmt.Printf("Query: '%s'\n", mapper[firstDocID].Title)

	similarDocIDs, scores, ok := lsa.FindSimilarDocuments(firstDocID, 5)
	if ok {
		fmt.Println("\nTop 5 most similar documents:")
		for i, id := range similarDocIDs {
			fmt.Printf("  %d. %s (ID: %s, similarity: %.6f)\n", i+1, mapper[id].Title, id, scores[i])
		}
	}

	fmt.Println("\nLSA Summary")
	fmt.Printf("✓ Processed %d documents\n", len(docIDs))
	fmt.Printf("✓ Vocabulary: %d unique terms\n", len(vocab))
	fmt.Printf("✓ LSA dimensions: %d components\n", lsa.K)
	fmt.Printf("✓ Total processing time: %v\n", elapsedLSA)

	fmt.Printf("✓ Image processing (PCA): %v\n", elapsedPCA)
	fmt.Printf("✓ Text processing (LSA): %v\n", elapsedLSA)
	fmt.Printf("✓ Total execution time: %v\n", elapsedPCA+elapsedLSA)

}
