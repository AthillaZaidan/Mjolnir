package algeo

import (
	"fmt"
	"math"
	"time"

	"gonum.org/v1/gonum/mat"
)

// LSAModel stores the LSA (Latent Semantic Analysis) model
type LSAModel struct {
	SVD        *SVDResult
	DocRep     *mat.Dense
	DocNorm    *mat.Dense
	DocIDs     []string
	K          int
	Vocab      map[string]int
	VocabList  []string
	IdfWeights []float64
}

func NewLSAModel() *LSAModel {
	return &LSAModel{}
}

// Fit trains the LSA model on TF-IDF matrix
func (lsa *LSAModel) Fit(tfIdf *mat.Dense, k int, docIDs []string, vocab map[string]int, vocabList []string, tfIdfWeights []float64) error {
	lsa.K = k
	lsa.DocIDs = docIDs
	lsa.Vocab = vocab
	lsa.VocabList = vocabList
	lsa.IdfWeights = tfIdfWeights
	// Compute truncated SVD
	svd, err := ComputeSVD(Matrix{tfIdf}, 1e-12, 100, k)
	if err != nil {
		return err
	}
	lsa.SVD = svd
	lsa.DocRep = lsa.documentRepresentation()
	lsa.DocNorm = lsa.normalizeDocuments()

	return nil
}

// documentRepresentation computes D = Vk * Zk
func (lsa *LSAModel) documentRepresentation() *mat.Dense {
	k, n := lsa.SVD.Vt.Dims()

	// Create V from Vt (transpose)
	V := mat.NewDense(n, k, nil)
	V.Copy(lsa.SVD.Vt.T())

	D := mat.NewDense(n, k, nil)

	rawV := V.RawMatrix()
	rawD := D.RawMatrix()

	for j := 0; j < k; j++ {
		sigma := lsa.SVD.Z[j]
		for i := 0; i < n; i++ {
			rawD.Data[i*rawD.Stride+j] = rawV.Data[i*rawV.Stride+j] * sigma
		}
	}

	return D
}

func (lsa *LSAModel) normalizeDocuments() *mat.Dense {
	start := time.Now()
	r, c := lsa.DocRep.Dims()
	Dnorm := mat.NewDense(r, c, nil)

	rawD := lsa.DocRep.RawMatrix()
	rawDnorm := Dnorm.RawMatrix()

	for i := 0; i < r; i++ {
		norm := 0.0
		for j := 0; j < c; j++ {
			val := rawD.Data[i*rawD.Stride+j]
			norm += val * val
		}
		norm = math.Sqrt(norm)

		// Normalize row i by its norm
		if norm > 1e-12 {
			invNorm := 1.0 / norm
			for j := 0; j < c; j++ {
				rawDnorm.Data[i*rawDnorm.Stride+j] = rawD.Data[i*rawD.Stride+j] * invNorm
			}
		} else {
			for j := 0; j < c; j++ {
				rawDnorm.Data[i*rawDnorm.Stride+j] = 0
			}
		}
	}

	fmt.Printf("Normalized document representations in %v\n", time.Since(start))
	return Dnorm
}

// GetDocumentVector returns the LSA vector for a document by ID
func (lsa *LSAModel) GetDocumentVector(docID string) ([]float64, bool) {
	idx := lsa.GetDocumentIndex(docID)
	if idx == -1 {
		return nil, false
	}

	vec := make([]float64, lsa.K)
	for j := 0; j < lsa.K; j++ {
		vec[j] = lsa.DocNorm.At(idx, j)
	}

	return vec, true
}

func (lsa *LSAModel) GetDocumentVectorByIndex(idx int) []float64 {
	if idx < 0 || idx >= len(lsa.DocIDs) {
		return nil
	}

	vec := make([]float64, lsa.K)
	for j := 0; j < lsa.K; j++ {
		vec[j] = lsa.DocNorm.At(idx, j)
	}

	return vec
}

func (lsa *LSAModel) GetDocumentID(idx int) string {
	if idx < 0 || idx >= len(lsa.DocIDs) {
		return ""
	}
	return lsa.DocIDs[idx]
}

func (lsa *LSAModel) GetDocumentIndex(docID string) int {
	for i, id := range lsa.DocIDs {
		if id == docID {
			return i
		}
	}
	return -1
}

func (lsa *LSAModel) ComputeSimilarity(docID1, docID2 string) (float64, bool) {
	vec1, ok1 := lsa.GetDocumentVector(docID1)
	vec2, ok2 := lsa.GetDocumentVector(docID2)

	if !ok1 || !ok2 {
		return 0, false
	}

	// Compute dot product
	similarity := 0.0
	for i := 0; i < lsa.K; i++ {
		similarity += vec1[i] * vec2[i]
	}

	return similarity, true
}

// FindSimilarDocuments returns the k most similar documents to the given document ID
func (lsa *LSAModel) FindSimilarDocuments(docID string, topK int) ([]string, []float64, bool) {
	vec, ok := lsa.GetDocumentVector(docID)
	if !ok {
		return nil, nil, false
	}

	N := len(lsa.DocIDs)
	similarities := make([]float64, N)

	// Compute similarities with all documents
	for i := 0; i < N; i++ {
		if lsa.DocIDs[i] == docID {
			similarities[i] = -1 // Exclude self
			continue
		}

		// Dot product (already normalized)
		sim := 0.0
		for j := 0; j < lsa.K; j++ {
			sim += vec[j] * lsa.DocNorm.At(i, j)
		}
		similarities[i] = sim
	}

	// Find top k
	type docSim struct {
		id  string
		sim float64
	}

	docs := make([]docSim, 0, N-1)
	for i := 0; i < N; i++ {
		if similarities[i] >= 0 {
			docs = append(docs, docSim{lsa.DocIDs[i], similarities[i]})
		}
	}

	// Sort by similarity (descending)
	for i := 0; i < len(docs); i++ {
		for j := i + 1; j < len(docs); j++ {
			if docs[j].sim > docs[i].sim {
				docs[i], docs[j] = docs[j], docs[i]
			}
		}
	}

	// Extract top k
	if topK > len(docs) {
		topK = len(docs)
	}

	resultIDs := make([]string, topK)
	resultSims := make([]float64, topK)
	for i := 0; i < topK; i++ {
		resultIDs[i] = docs[i].id
		resultSims[i] = docs[i].sim
	}

	return resultIDs, resultSims, true
}

// SearchByText converts input tokens to LSA vector and finds most similar documents
func (lsa *LSAModel) SearchByText(tokens []string, topK int) ([]string, []float64, error) {
	m := len(lsa.VocabList)
	queryTF := make([]float64, m)

	totalTokens := 0
	for _, token := range tokens {
		if idx, exists := lsa.Vocab[token]; exists {
			queryTF[idx]++
			totalTokens++
		}
	}

	if totalTokens == 0 {
		return nil, nil, fmt.Errorf("no valid tokens found in vocabulary")
	}

	// Normalize TF by total token count (same as training)
	queryTFIDF := make([]float64, m)
	for idx := 0; idx < m; idx++ {
		if queryTF[idx] > 0 {
			normalizedTF := queryTF[idx] / float64(totalTokens)
			queryTFIDF[idx] = normalizedTF * lsa.IdfWeights[idx]
		}
	}

	queryVec := mat.NewVecDense(m, queryTFIDF)
	var qLSA mat.VecDense
	qLSA.MulVec(lsa.SVD.U.T(), queryVec)

	// Normalize the query vector
	qNorm := 0.0
	for i := 0; i < lsa.K; i++ {
		val := qLSA.AtVec(i)
		qNorm += val * val
	}
	qNorm = math.Sqrt(qNorm)

	if qNorm < 1e-12 {
		return nil, nil, fmt.Errorf("query vector has zero norm")
	}

	for i := 0; i < lsa.K; i++ {
		qLSA.SetVec(i, qLSA.AtVec(i)/qNorm)
	}

	// Compute similarities with all documents
	N := len(lsa.DocIDs)
	similarities := make([]float64, N)

	for i := 0; i < N; i++ {
		sim := 0.0
		for j := 0; j < lsa.K; j++ {
			sim += qLSA.AtVec(j) * lsa.DocNorm.At(i, j)
		}
		similarities[i] = sim
	}

	type docSim struct {
		id  string
		sim float64
	}

	docs := make([]docSim, 0, N)
	for i := 0; i < N; i++ {
		docs = append(docs, docSim{lsa.DocIDs[i], similarities[i]})
	}

	// Sort by similarity (descending)
	for i := 0; i < len(docs); i++ {
		for j := i + 1; j < len(docs); j++ {
			if docs[j].sim > docs[i].sim {
				docs[i], docs[j] = docs[j], docs[i]
			}
		}
	}

	if topK > len(docs) {
		topK = len(docs)
	}

	resultIDs := make([]string, topK)
	resultSims := make([]float64, topK)
	for i := 0; i < topK; i++ {
		resultIDs[i] = docs[i].id
		resultSims[i] = docs[i].sim
	}

	return resultIDs, resultSims, nil
}
