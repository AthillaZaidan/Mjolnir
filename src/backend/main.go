package main

import (
	"encoding/json"
	"log"
	"mjolnir-backend/preprocess"
	"net/http"
	"strconv"
	"strings"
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
// 	fmt.Println("(Computing eigendecomposition of 523x523 matrix")
// 	if err := pca.Fit(X, 3, 1e-12, 100); err != nil {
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


func main() {
	mapper, err := preprocess.LoadMapper("data/mapper.json")
	if err != nil {
		panic(err)
	}

	// start := time.Now()

	// allTokens, tokenCounts := preprocess.ProcessAllTexts(mapper, "data")

	// vocab, vocabList := preprocess.BuildVocabs(allTokens)
	// fmt.Println("Vocab size:", len(vocab))
	// fmt.Println("Vocab list size:", len(vocabList))

	// tdm, docFreq := preprocess.BuildTermDocumentMatrix(allTokens, vocab)
	// rows, cols := tdm.Dims()

	// fmt.Printf("Term-Document Matrix size: %d x %d\n", rows, cols)
	// fmt.Printf("Token counts length: %v\n", len(tokenCounts))
	// fmt.Printf("Document frequency vector length: %v\n", len(docFreq))

	// tf_idf := algeo.Build_TF_IDF(tdm, tokenCounts, docFreq)
	// fmt.Printf("TF-IDF matrix size: %d x %d\n", tf_idf.RawMatrix().Rows, tf_idf.RawMatrix().Cols)

	// tf_idf_svd, err := algeo.ComputeSVD(algeo.Matrix{&tf_idf}, 1e-12, 100, 50)
	// if err != nil {
	// 	panic(err)
	// }
	// docrep := algeo.DocumentRepresentation(tf_idf_svd)
	// fmt.Printf("Document representation size: %d x %d\n", docrep.RawMatrix().Rows, docrep.RawMatrix().Cols)

	// docNorm := algeo.NormalizeDocument(docrep)
	// fmt.Printf("Normalized document representation size: %d x %d\n", docNorm.RawMatrix().Rows, docNorm.RawMatrix().Cols)

	// fmt.Printf("Total preprocessing time: %v\n", time.Since(start))

	books := make([]Book, 0, len(mapper))
	for id, book := range mapper {
        books = append(books, Book{
            ID:    id,
            Title: book.Title,
            Cover: book.Cover,
            Txt:   book.Txt,
        })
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
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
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
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
