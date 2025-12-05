package main

import (
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"mjolnir-backend/caching"
	algeo "mjolnir-backend/math"
	"mjolnir-backend/preprocess"
	"mjolnir-backend/train"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const pathData = "data"

var (
	cacheLocation = pathData + "/" + "cache"
	mapperPath    = pathData + "/" + "mapper.json"
	lsaModel      *algeo.LSAModel
	pcaModel      *algeo.PCAModel
	docIDs        []string
	booksMap      map[string]Book
	coverW        int
	coverH        int
	frontendUrl   string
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

func setCoverSize(mapper preprocess.Mapper) {
	ids := make([]string, 0, len(mapper))
	for id := range mapper {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}

	sort.Strings(ids)
	firstPath := filepath.Join(pathData, mapper[ids[0]].Cover)
	if img, err := preprocess.LoadIMG(firstPath); err == nil {
		bounds := img.Bounds()
		coverW = bounds.Dx()
		coverH = bounds.Dy()
	}
}

func loadModels(mapper preprocess.Mapper) error {
	if ok, err := caching.Exists(cacheLocation); err == nil && ok {
		startTime := time.Now()
		pca, lsa, err := caching.Load(cacheLocation)
		if err == nil {
			pcaModel = pca
			lsaModel = lsa
			docIDs = append([]string(nil), lsa.DocIDs...)
			endTime := time.Since(startTime)
			log.Printf("Cache from %s\nTime taken: %v\n", cacheLocation, endTime)
			return nil
		}
		log.Printf("Failed to load cache: %v", err)
	} else if err != nil {
		log.Printf("Rebuilding models: %v", err)
	}

	result, err := train.Build(mapper, train.Options{
		LocationData:  pathData,
		PCAComponents: 50,
		LSAComponents: 50,
	})
	if err != nil {
		return err
	}

	pcaModel = result.PCA
	lsaModel = result.LSA
	docIDs = result.DocIDs
	if result.CoverW > 0 && result.CoverH > 0 {
		coverW = result.CoverW
		coverH = result.CoverH
	}

	if err := caching.Save(cacheLocation, pcaModel, lsaModel); err != nil {
		log.Printf("Caching failed: %v", err)
	}

	log.Printf("PCA: %v\nLSA: %v\nTotal: %v\n", result.PCADuration, result.LSADuration, result.PCADuration+result.LSADuration)
	return nil
}

func buildBooks(mapper preprocess.Mapper) ([]Book, map[string]Book) {
	books := make([]Book, 0, len(mapper))
	result := make(map[string]Book, len(mapper))

	for id, book := range mapper {
		current := Book{
			ID:    id,
			Title: book.Title,
			Cover: book.Cover,
			Txt:   book.Txt,
		}
		books = append(books, current)
		result[id] = current
	}

	return books, result
}

func main() {
	frontendUrl = os.Getenv("FRONTEND_URL")
	if frontendUrl == "" {
		frontendUrl = "http://localhost:21231"
	}

	mapper, err := preprocess.LoadMapper(mapperPath)
	if err != nil {
		panic(err)
	}

	setCoverSize(mapper)
	if err := loadModels(mapper); err != nil {
		panic(err)
	}

	books, bm := buildBooks(mapper)
	booksMap = bm

	fs := http.FileServer(http.Dir(pathData))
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

		startTime := time.Now()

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

		endTime := time.Since(startTime)
		log.Printf("Books fetched\nTime taken: %v\n", endTime)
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

		startTime := time.Now()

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

		endTime := time.Since(startTime)

		log.Printf("LSAAAAA: %v\nTime taken: %v\n", similarDocIDs, endTime)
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

		startTime := time.Now()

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
				log.Printf("  %d. %s (ID: %s, score: %.6f)", i+1, book.Title, idd, scores[i])
				books = append(books, RecommendationBook{
					ID:    book.ID,
					Title: book.Title,
					Cover: book.Cover,
					Txt:   book.Txt,
					Score: scores[i],
				})
			}
		}

		endTime := time.Since(startTime)

		log.Printf("PCAAAAA: %v\nTime taken: %v\n", ids, endTime)
		retResp(w, http.StatusOK, ImageResponse{
			Status:  "success",
			Results: books,
		})
	})

	http.HandleFunc("/text", func(w http.ResponseWriter, r *http.Request) {
		izinnnCors(w)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		startTime := time.Now()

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

		endTime := time.Since(startTime)

		log.Printf("LSAAAAA: %v\nTime taken: %v\n", similarIDs, endTime)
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
