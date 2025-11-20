package algeo

import (
	"errors"
	"fmt"
	"time"

	"gonum.org/v1/gonum/mat"
)

type PCAModel struct {
	Mean []float64  // mean vector (length d)
	Uk   *mat.Dense // top‐k left singular vectors (d x k)
	Zk   []float64  // top‐k singular values
	K    int        // reduced dimension
	D    int        // original dimension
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

// Fit PCA model using QR Eigendecomposition SVD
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

// Reverse projection y → x
func (p *PCAModel) InverseTransform(y []float64) ([]float64, error) {
	if len(y) != p.K {
		return nil, errors.New("wrong PCA vector size")
	}

	// x = Uk * y + mean  (use gonum matrix-vector multiplication)
	yVec := mat.NewVecDense(p.K, y)
	var xVec mat.VecDense
	xVec.MulVec(p.Uk, yVec)

	// Add mean
	x := make([]float64, p.D)
	for i := 0; i < p.D; i++ {
		x[i] = xVec.AtVec(i) + p.Mean[i]
	}

	return x, nil
}
