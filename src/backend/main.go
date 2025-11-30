package main

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	algeo "mjolnir-backend/math"
	"mjolnir-backend/preprocess"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	lsaModel *algeo.LSAModel
	pcaModel *algeo.PCAModel
	docIDs []string
	booksMap map[string]Book
)

type Book struct {
	ID    string `json:"id"`
    Title string `json:"title"`
    Cover string `json:"cover"`
    Txt   string `json:"txt"`
}

type BooksResponse struct {
    Status  string `json:"status"`
    Results []Book `json:"results"`
    Total   int    `json:"total"`
    Limit   int    `json:"limit"`
    Offset  int    `json:"offset"`
}

type RecommendationBook struct {
	ID    string `json:"id"`
    Title string `json:"title"`
    Cover string `json:"cover"`
    Txt   string `json:"txt"`
	Score float64 `json:"scores"`
}

type RecommendationResponse struct {
	Status  string       `json:"status"`
	Book Book `json:"book"`
	Results []RecommendationBook `json:"results"`
}

type ImageResponse struct {
	Status string `json:"status"`
	Results []RecommendationBook `json:"results"`
}

func beginLSA(mapper preprocess.Mapper) error {
	// Extract document IDs from mapper
	docIDs = make([]string, 0, len(mapper))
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
	fmt.Printf("✓ Term-Document Matrix: %d terms x %d documents\n", rows, cols)

	// Compute TF-IDF
	tf_idf := algeo.Build_TF_IDF(tdm, tokenCounts, docFreq)
	fmt.Printf("✓ TF-IDF matrix computed\n")

	// Train LSA model
	fmt.Println("\n=== Training LSA Model ===")
	lsa := algeo.NewLSAModel()
	if err := lsa.Fit(&tf_idf, 50, docIDs, vocab, vocabList); err != nil {
		panic(err)
	}

	lsaModel = lsa
	return nil
}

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
	pcaModel = pca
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

	beginLSA(mapper)

	elapsedLSA := time.Since(startLSA)
	fmt.Printf("✓ LSA model trained successfully in %v\n", elapsedLSA)
	fmt.Printf("✓ Reduced to %d latent semantic components\n", lsaModel.K)

	// Test: Find similar documents to first document
	fmt.Println("\nFinding Similar Documents")
	firstDocID := docIDs[4]
	fmt.Printf("Query: '%s'\n", mapper[firstDocID].Title)

	similarDocIDs, scores, ok := lsaModel.FindSimilarDocuments(firstDocID, 5)
	if ok {
		fmt.Println("\nTop 5 most similar documents:")
		for i, id := range similarDocIDs {
			fmt.Printf("  %d. %s (ID: %s, similarity: %.6f)\n", i+1, mapper[id].Title, id, scores[i])
		}
	}

	fmt.Println("\nLSA Summary")
	fmt.Printf("✓ Processed %d documents\n", len(docIDs))
	// fmt.Printf("✓ Vocabulary: %d unique terms\n", len(vocab))
	fmt.Printf("✓ LSA dimensions: %d components\n", lsaModel.K)
	fmt.Printf("✓ Total processing time: %v\n", elapsedLSA)

	fmt.Printf("✓ Image processing (PCA): %v\n", elapsedPCA)
	fmt.Printf("✓ Text processing (LSA): %v\n", elapsedLSA)
	fmt.Printf("✓ Total execution time: %v\n", elapsedPCA+elapsedLSA)

	books := make([]Book, 0, len(mapper))
	booksMap = make(map[string]Book, len(mapper))
	for id, book := range mapper {
		current := Book{
            ID:    id,
            Title: book.Title,
            Cover: book.Cover,
            Txt:   book.Txt,
        }
        books = append(books, current)
		booksMap[id] = current
    }

	fs := http.FileServer(http.Dir("data"))
	http.Handle("/data/", http.StripPrefix("/data/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		fs.ServeHTTP(w, r)
	})))

	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		// http.ServeFile(w, r, "data/mapper.json")
		// if err := json.NewEncoder(w).Encode(books); err != nil {
		// 	log.Printf("Error: %v", err)
		// }
		limit := 10
		offset := 0
		query := ""

		if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
			if parse, err := strconv.Atoi(limitStr); err == nil && parse > 0 {
				limit = parse
			}
		}

		if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
			if parse, err := strconv.Atoi(offsetStr); err == nil && parse >= 0 {
				offset = parse
			}
		}

		filtered := books

		if queryStr := strings.TrimSpace(r.URL.Query().Get("query")); queryStr != "" {
			query = strings.ToLower(queryStr)
			temp := make([]Book, 0, len(books))
			for _, book := range books {
				if strings.Contains(strings.ToLower(book.Title), query) {
					temp = append(temp, book)
				}
			}
			filtered = temp
		}

		total := len(filtered)
		if offset >= total {
			offset = 0
		}

		
		end := offset + limit
		if end > total {
			end = total
		}

		paginated := filtered[offset:end]

		response := BooksResponse{
			Status:  "success",
			Results: paginated,
			Total:   total,
			Limit:   limit,
			Offset:  offset,
		}

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Error: %v", err)
			return
		}
	})

	http.HandleFunc("/books/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/books/"), "/")

		book, found := booksMap[id]
		if !found {
			http.Error(w, "Book not found.", http.StatusNotFound)
			return
		}

		fmt.Println("\nLSA:")
		
		similarDocIDs, scores, ok := lsaModel.FindSimilarDocuments(id, 5)
		if ok {
			fmt.Println("\nTop 5 most similar documents:")
			for i, id := range similarDocIDs {
				fmt.Printf("  %d. %s (ID: %s, similarity: %.6f)\n", i+1, mapper[id].Title, id, scores[i])
			}
		}

		recommendation := make([]RecommendationBook, 0, 5)
		for i, docID := range similarDocIDs {
			current := booksMap[docID]
			recommendation = append(recommendation, RecommendationBook{
				ID: current.ID,
				Title: current.Title,
				Cover: current.Cover,
				Txt: current.Txt,
				Score: scores[i],
			})
		}

		response := RecommendationResponse{
			Status:  "success",
			Book: book,
			Results: recommendation,
		}

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Error: %v", err)
			return
		}

	})

	http.HandleFunc("/image", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		file, _, _ := r.FormFile("image")
		defer file.Close()

		img, _, _ := image.Decode(file)
		vector := preprocess.FlattenGray(preprocess.ToGray(img))

		ids, scores, _ := pcaModel.ComputeImageSimilarity(vector, 5)
		books := make([]RecommendationBook, 0, len(ids))
		for i, idd := range ids {
			if book, ok := booksMap[idd]; ok {
				books = append(books, RecommendationBook{
					ID:    book.ID,
					Title: book.Title,
					Cover: book.Cover,
					Txt:   book.Txt,
					Score: scores[i],
				})
			}
		}

		log.Printf("Matchesssss: %v", ids);

		json.NewEncoder(w).Encode(ImageResponse{
			Status:  "success",
			Results: books,
		})
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}