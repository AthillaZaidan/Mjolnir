package algeo

import (
	"errors"
	"fmt"
	"time"

	"gonum.org/v1/gonum/mat"
)

type PCAModel struct {
	Mean      []float64   // mean vector (length d)
	Uk        *mat.Dense  // top‐k left singular vectors (d x k)
	Zk        []float64   // top‐k singular values
	K         int         // reduced dimension
	D         int         // original dimension
	ImageVecs [][]float64 // coefficient vectors for all images in dataset (N x k)
	ImageIDs  []string    // image IDs corresponding to ImageVecs
}

// Constructor
func NewPCAModel() *PCAModel {
	return &PCAModel{}
}

// Centralize X by subtracting mean of each row (feature)
func centralizeData(X Matrix) ([]float64, Matrix) {
	d, N := X.M.Dims()
	rawData := X.M.RawMatrix().Data
	stride := X.M.RawMatrix().Stride

	mean := make([]float64, d)
	invN := 1.0 / float64(N)

	// Compute mean
	for i := 0; i < d; i++ {
		sum := 0.0
		for j := 0; j < N; j++ {
			sum += rawData[i*stride+j]
		}
		mean[i] = sum * invN
	}

	// Centralize in-place on new matrix
	Xc := NewMatrix(d, N)
	rawDataC := Xc.M.RawMatrix().Data
	strideC := Xc.M.RawMatrix().Stride

	for i := 0; i < d; i++ {
		mi := mean[i]
		for j := 0; j < N; j++ {
			rawDataC[i*strideC+j] = rawData[i*stride+j] - mi
		}
	}

	return mean, Xc
}

// Fit PCA model using Power Iteration Eigendecomposition SVD
func (p *PCAModel) Fit(X Matrix, k int, eps float64, maxIter int) error {
	start := time.Now()
	d, N := X.M.Dims()

	if N == 0 || d == 0 {
		return errors.New("empty dataset")
	}
	if k <= 0 || k > N {
		return errors.New("invalid k (must be 1..N)")
	}

	// Center data
	t0 := time.Now()
	mean, Xc := centralizeData(X)
	fmt.Printf("[PCA] Data centralization: %v\n", time.Since(t0))
	p.Mean = mean
	p.D = d
	p.K = k

	// Compute SVD of centered matrix
	t1 := time.Now()
	fmt.Println("[PCA] Starting SVD computation...")
	svd, err := ComputeSVD(Xc, eps, maxIter, k)
	if err != nil {
		return err
	}
	fmt.Printf("[PCA] SVD computation: %v\n", time.Since(t1))

	// Extract top-k U (use gonum slicing)
	p.Uk = mat.NewDense(d, k, nil)
	p.Uk.Copy(svd.U.Slice(0, d, 0, k))

	// Extract top-k singular values
	p.Zk = make([]float64, k)
	for i := 0; i < k; i++ {
		p.Zk[i] = svd.Z[i]
	}

	// Precompute coefficient vectors for all training images
	// C = Uk^T × Xc (k x N matrix)
	t2 := time.Now()
	fmt.Println("[PCA] Computing coefficient vectors for all images...")
	var C mat.Dense
	C.Mul(p.Uk.T(), Xc.M)

	// Store as slice of vectors (N vectors, each of length k)
	p.ImageVecs = make([][]float64, N)
	for i := 0; i < N; i++ {
		p.ImageVecs[i] = make([]float64, k)
		for j := 0; j < k; j++ {
			p.ImageVecs[i][j] = C.At(j, i)
		}
	}
	fmt.Printf("[PCA] Coefficient computation: %v\n", time.Since(t2))

	fmt.Printf("[PCA] Total PCA.Fit time: %v\n", time.Since(start))
	return nil
}

// Project sample x (length d) into PCA space (length k)
func (p *PCAModel) Transform(x []float64) ([]float64, error) {
	if len(x) != p.D {
		return nil, errors.New("input dimension does not match PCA model")
	}

	// x centered
	xc := mat.NewVecDense(p.D, nil)
	for i := 0; i < p.D; i++ {
		xc.SetVec(i, x[i]-p.Mean[i])
	}

	// y = Uk^T * xc  (use gonum matrix-vector multiplication)
	var yVec mat.VecDense
	yVec.MulVec(p.Uk.T(), xc)

	// Convert to slice
	y := make([]float64, p.K)
	for j := 0; j < p.K; j++ {
		y[j] = yVec.AtVec(j)
	}

	return y, nil
}

// SetImageIDs stores the image IDs corresponding to the training data
func (p *PCAModel) SetImageIDs(ids []string) error {
	if len(ids) != len(p.ImageVecs) {
		return errors.New("number of IDs must match number of training images")
	}
	p.ImageIDs = ids
	return nil
}

// ComputeImageSimilarity computes cosine similarity between query image and all training images
func (p *PCAModel) ComputeImageSimilarity(queryImage []float64, topK int) ([]string, []float64, error) {
	if len(queryImage) != p.D {
		return nil, nil, errors.New("query image dimension does not match model")
	}

	// Compute coefficients for query image: Cq = Uk^T × (x - mean)
	cq, err := p.Transform(queryImage)
	if err != nil {
		return nil, nil, err
	}

	queryVec := Vector(cq)
	if Norm(queryVec) < 1e-12 {
		return nil, nil, errors.New("query vector has zero norm")
	}

	// Compute cosine similarity with all training images
	N := len(p.ImageVecs)
	similarities := make([]float64, N)

	for i := 0; i < N; i++ {
		trainVec := Vector(p.ImageVecs[i])

		if Norm(trainVec) > 1e-12 {
			similarities[i] = CosineSimilarity(queryVec, trainVec)
		} else {
			similarities[i] = 0.0
		}
	}

	// Create index-similarity pairs
	type pair struct {
		idx int
		sim float64
	}
	pairs := make([]pair, N)
	for i := 0; i < N; i++ {
		pairs[i] = pair{i, similarities[i]}
	}

	// Sort by similarity (descending)
	for i := 0; i < len(pairs); i++ {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[j].sim > pairs[i].sim {
				pairs[i], pairs[j] = pairs[j], pairs[i]
			}
		}
	}

	if topK > N {
		topK = N
	}
	resultIDs := make([]string, topK)
	resultSims := make([]float64, topK)
	for i := 0; i < topK; i++ {
		if len(p.ImageIDs) > 0 {
			resultIDs[i] = p.ImageIDs[pairs[i].idx]
		} else {
			resultIDs[i] = fmt.Sprintf("image_%d", pairs[i].idx)
		}
		resultSims[i] = pairs[i].sim
	}

	return resultIDs, resultSims, nil
}
