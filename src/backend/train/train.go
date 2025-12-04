package train

import (
	"fmt"
	algeo "mjolnir-backend/math"
	"mjolnir-backend/preprocess"
	"path/filepath"
	"sort"
	"time"
)

type Options struct {
	LocationData string
	PCAComponents int
	LSAComponents int
}

type Result struct {
	PCA *algeo.PCAModel
	LSA *algeo.LSAModel
	DocIDs []string
	ImageIDs []string
	CoverW int
	CoverH int
	PCADuration time.Duration
	LSADuration time.Duration
}

// PCA LSA training
func Build(mapper preprocess.Mapper, opts Options) (*Result, error) {
	pathData := opts.LocationData
	if pathData == "" {
		pathData = "data"
	}

	pcaK := opts.PCAComponents
	if pcaK <= 0 {
		pcaK = 50
	}

	lsaK := opts.LSAComponents
	if lsaK <= 0 {
		lsaK = 50
	}

	docIDs := make([]string, 0, len(mapper))
	for id := range mapper {
		docIDs = append(docIDs, id)
	}
	sort.Strings(docIDs)

	imageIDs := make([]string, 0, len(mapper))
	for id := range mapper {
		imageIDs = append(imageIDs, id)
	}
	sort.Strings(imageIDs)
	coverW, coverH := coverSize(pathData, mapper, imageIDs)

	vectors := make([][]float64, len(imageIDs))
	for i, id := range imageIDs {
		vect, err := preprocess.ProcessCoverImage(pathData, mapper[id].Cover)
		if err != nil {
			return nil, fmt.Errorf("process cover %s: %w", id, err)
		}
		vectors[i] = vect
	}

	if pcaK > len(imageIDs) {
		pcaK = len(imageIDs)
	}

	X := algeo.VectorsToMatrix(vectors)
	startPCA := time.Now()
	pca := algeo.NewPCAModel()
	if err := pca.Fit(X, pcaK, 1e-12, 200); err != nil {
		return nil, fmt.Errorf("train pca: %w", err)
	}

	if err := pca.SetImageIDs(imageIDs); err != nil {
		return nil, err
	}
	pcaDuration := time.Since(startPCA)

	startLSA := time.Now()
	allTokens, tokenCounts := preprocess.ProcessAllTexts(mapper, pathData, docIDs)
	vocab, vocabList := preprocess.BuildVocabs(allTokens)
	tdm, docFreq := preprocess.BuildTermDocumentMatrix(allTokens, vocab)
	idfWeights, tfIDF := algeo.Build_TF_IDF(tdm, tokenCounts, docFreq)

	if lsaK > len(docIDs) {
		lsaK = len(docIDs)
	}

	lsa := algeo.NewLSAModel()
	if err := lsa.Fit(&tfIDF, lsaK, docIDs, vocab, vocabList, idfWeights); err != nil {
		return nil, fmt.Errorf("train lsa: %w", err)
	}
	lsaDuration := time.Since(startLSA)

	return &Result{
		PCA: pca,
		LSA: lsa,
		DocIDs: docIDs,
		ImageIDs: imageIDs,
		CoverW: coverW,
		CoverH: coverH,
		PCADuration: pcaDuration,
		LSADuration: lsaDuration,
	}, nil
}

func coverSize(basePath string, mapper preprocess.Mapper, orderedIDs []string) (int, int) {
	firstPath := filepath.Join(basePath, mapper[orderedIDs[0]].Cover)
	img, _ := preprocess.LoadIMG(firstPath)
	bounds := img.Bounds()
	return bounds.Dx(), bounds.Dy()
}
