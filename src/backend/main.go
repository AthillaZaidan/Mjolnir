package main

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	algeo "mjolnir-backend/math"
	"mjolnir-backend/preprocess"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	lsaModel    *algeo.LSAModel
	pcaModel    *algeo.PCAModel
	docIDs      []string
	booksMap    map[string]Book
	coverW      int
	coverH      int
	frontendUrl string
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
	ID    string  `json:"id"`
	Title string  `json:"title"`
	Cover string  `json:"cover"`
	Txt   string  `json:"txt"`
	Score float64 `json:"scores"`
}

type RecommendationResponse struct {
	Status  string               `json:"status"`
	Book    Book                 `json:"book"`
	Results []RecommendationBook `json:"results"`
}

type ImageResponse struct {
	Status  string               `json:"status"`
	Results []RecommendationBook `json:"results"`
}

type TextSearchResponse struct {
	Status  string               `json:"status"`
	Results []RecommendationBook `json:"results"`
}

type ErrorResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

func retResp(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("Error: %v", err)
	}
}

func errResp(w http.ResponseWriter, status int, message string) {
	retResp(w, status, ErrorResponse{
		Status: "error",
		Error:  message,
	})
}

func izinnnCors(w http.ResponseWriter) {
	if frontendUrl != "" {
		w.Header().Set("Access-Control-Allow-Origin", frontendUrl)
	}
}

func resizeGray(src *image.Gray, w, h int) *image.Gray {
	resize := image.NewGray(image.Rect(0, 0, w, h))
	srcc := src.Bounds()
	srcW := srcc.Dx()
	srcH := srcc.Dy()

	for y := 0; y < h; y++ {
		sy := srcc.Min.Y + int(float64(y)*float64(srcH)/float64(h))
		if sy >= srcc.Max.Y {
			sy = srcc.Max.Y - 1
		}
		for x := 0; x < w; x++ {
			sx := srcc.Min.X + int(float64(x)*float64(srcW)/float64(w))
			if sx >= srcc.Max.X {
				sx = srcc.Max.X - 1
			}
			resize.SetGray(x, y, src.GrayAt(sx, sy))
		}
	}

	return resize
}

func beginLSA(mapper preprocess.Mapper, orderedIDs []string) error {
	docIDs = make([]string, len(orderedIDs))
	copy(docIDs, orderedIDs)

	fmt.Printf("Loaded %d documents\n", len(docIDs))

	// Process all texts
	fmt.Println("\n=== Processing Text Documents ===")
	allTokens, tokenCounts := preprocess.ProcessAllTexts(mapper, "data", docIDs)

	// Build vocabulary
	vocab, vocabList := preprocess.BuildVocabs(allTokens)
	fmt.Printf("✓ Vocabulary size: %d unique terms\n", len(vocab))

	// Build term-document matrix
	tdm, docFreq := preprocess.BuildTermDocumentMatrix(allTokens, vocab)
	rows, cols := tdm.Dims()
	fmt.Printf("✓ Term-Document Matrix: %d terms x %d documents\n", rows, cols)

	// Compute TF-IDF
	idf, tf_idf := algeo.Build_TF_IDF(tdm, tokenCounts, docFreq)
	fmt.Printf("✓ TF-IDF matrix computed\n")

	// Train LSA model
	fmt.Println("\n=== Training LSA Model ===")
	lsa := algeo.NewLSAModel()
	if err := lsa.Fit(&tf_idf, 50, docIDs, vocab, vocabList, idf); err != nil {
		panic(err)
	}

	lsaModel = lsa
	return nil
}

func main() {
	frontendUrl = os.Getenv("FRONTEND_URL")
	if frontendUrl == "" {
		frontendUrl = "http://localhost:21231"
	}

	// Load mapper once for both tests
	mapper, err := preprocess.LoadMapper("data/mapper.json")
	if err != nil {
		panic(err)
	}
	fmt.Println("PCA Test")

	docIDs = make([]string, 0, len(mapper))
	for id := range mapper {
		docIDs = append(docIDs, id)
	}
	sort.Strings(docIDs)

	// Process all covers
	imageIDs := make([]string, 0, len(mapper))
	for id := range mapper {
		imageIDs = append(imageIDs, id)
	}
	sort.Strings(imageIDs)

	if len(imageIDs) > 0 {
		firstPath := "data/" + mapper[imageIDs[0]].Cover
		if img, err := preprocess.LoadIMG(firstPath); err == nil {
			bounds := img.Bounds()
			coverW = bounds.Dx()
			coverH = bounds.Dy()
		}
	}

	vectors := make([][]float64, len(imageIDs))
	for i, id := range imageIDs {
		vect, err := preprocess.ProcessCoverImage("data", mapper[id].Cover)
		if err != nil {
			panic(fmt.Errorf("process cover %s: %w", id, err))
		}
		vectors[i] = vect
	}

	fmt.Printf("Loaded %d image vectors\n", len(vectors))

	// Convert vectors → matrix X (d x N)
	X := algeo.VectorsToMatrix(vectors)
	fmt.Printf("Data matrix size: %d x %d\n", X.Rows(), X.Cols())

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

	beginLSA(mapper, docIDs)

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
		izinnnCors(w)
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		fs.ServeHTTP(w, r)
	})))

	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		izinnnCors(w)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		limit := 10
		offset := 0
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
			query := strings.ToLower(queryStr)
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

		retResp(w, http.StatusOK, BooksResponse{
			Status:  "success",
			Results: filtered[offset:end],
			Total:   total,
			Limit:   limit,
			Offset:  offset,
		})
	})

	http.HandleFunc("/books/", func(w http.ResponseWriter, r *http.Request) {
		izinnnCors(w)
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/books/"), "/")
		book, found := booksMap[id]
		if !found {
			errResp(w, http.StatusNotFound, "book not found")
			return
		}

		similarDocIDs, scores, ok := lsaModel.FindSimilarDocuments(id, 5)
		if !ok {
			errResp(w, http.StatusNotFound, "book not found")
			return
		}

		log.Printf("LSA Recommendations for book %s (%s):", id, book.Title)
		recommendation := make([]RecommendationBook, 0, 5)
		for i, docID := range similarDocIDs {
			current, check := booksMap[docID]
			if !check {
				continue
			}
			log.Printf("  %d. %s (ID: %s, score: %.6f)", i+1, current.Title, docID, scores[i])
			recommendation = append(recommendation, RecommendationBook{
				ID:    current.ID,
				Title: current.Title,
				Cover: current.Cover,
				Txt:   current.Txt,
				Score: scores[i],
			})
		}

		retResp(w, http.StatusOK, RecommendationResponse{
			Status:  "success",
			Book:    book,
			Results: recommendation,
		})
	})

	http.HandleFunc("/image", func(w http.ResponseWriter, r *http.Request) {
		izinnnCors(w)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		file, _, err := r.FormFile("image")
		if err != nil {
			errResp(w, http.StatusBadRequest, "image is required")
			return
		}
		defer file.Close()

		img, _, err := image.Decode(file)
		if err != nil {
			errResp(w, http.StatusBadRequest, "invalid image")
			return
		}
		gray := preprocess.ToGray(img)
		if coverW > 0 && coverH > 0 {
			bounds := gray.Bounds()
			if bounds.Dx() != coverW || bounds.Dy() != coverH {
				gray = resizeGray(gray, coverW, coverH)
			}
		}
		vector := preprocess.FlattenGray(gray)

		ids, scores, err := pcaModel.ComputeImageSimilarity(vector, 5)
		if err != nil {
			errResp(w, http.StatusInternalServerError, err.Error())
			return
		}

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

		log.Printf("PCAAAAA: %v", ids)
		retResp(w, http.StatusOK, ImageResponse{
			Status:  "success",
			Results: books,
		})
	})

	http.HandleFunc("/text", func(w http.ResponseWriter, r *http.Request) {
		izinnnCors(w)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		var payload struct {
			Text string `json:"text"`
		}

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			errResp(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if strings.TrimSpace(payload.Text) == "" {
			errResp(w, http.StatusBadRequest, "text is required")
			return
		}

		// Tokenize and process the input text
		tokens := preprocess.TokenizeTxt(payload.Text)
		if len(tokens) == 0 {
			errResp(w, http.StatusBadRequest, "no valid tokens found in text")
			return
		}

		// Find similar documents using LSA
		similarIDs, scores, err := lsaModel.SearchByText(tokens, 5)
		if err != nil {
			errResp(w, http.StatusInternalServerError, err.Error())
			return
		}

		log.Printf("LSA Text search results:")
		results := make([]RecommendationBook, 0, len(similarIDs))
		for i, docID := range similarIDs {
			if book, ok := booksMap[docID]; ok {
				log.Printf("  %d. %s (ID: %s, score: %.6f)", i+1, book.Title, docID, scores[i])
				results = append(results, RecommendationBook{
					ID:    book.ID,
					Title: book.Title,
					Cover: book.Cover,
					Txt:   book.Txt,
					Score: scores[i],
				})
			}
		}

		log.Printf("Text search returned %d results", len(results))
		retResp(w, http.StatusOK, TextSearchResponse{
			Status:  "success",
			Results: results,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "21232"
	}
	portAddr := ":" + port
	log.Printf("listening on %s", portAddr)
	log.Fatal(http.ListenAndServe(portAddr, nil))

}
