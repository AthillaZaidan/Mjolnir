package algeo

import (
	"errors"

	"gonum.org/v1/gonum/mat"
)

type PCAModel struct {
	Mean []float64  // mean vector (length d)
	Uk   *mat.Dense // U_k matrix (d x k)
	Zk   []float64  // top-k singular values
	K    int        // reduced dimensionality
	D    int        // original dimensionality
}

// Helper function for X - mean
func centralizeData(X Matrix) ([]float64, Matrix) {
	d, N := X.M.Dims()

	mean := make([]float64, d)

	// get mean vector for each row
	for i := 0; i < d; i++ {
		for j := 0; j < N; j++ {
			mean[i] += X.M.At(i, j)
		}
		mean[i] /= float64(N)
	}

	// subtract mean from each column
	res := NewMatrix(d, N)
	for i := 0; i < d; i++ {
		for j := 0; j < N; j++ {
			res.Set(i, j, X.M.At(i, j)-mean[i])
		}
	}

	return mean, res
}

func (p *PCAModel) Fit(X Matrix, k int, eps float64, maxIter int) error {
	d, N := X.M.Dims()
	if N == 0 || d == 0 {
		return errors.New("empty dataset")
	}
	if k <= 0 || k > N {
		return errors.New("invalid k")
	}

	// center the matrix (important!!)
	mean, Xc := centralizeData(X)
	p.Mean = mean

	// Compute SVD on centered matrix
	svd, err := ComputeSVD(Xc, eps, maxIter)
	if err != nil {
		return err
	}

	// Extract first k columns of U and first k singular values
	p.Uk = mat.NewDense(d, k, nil)
	for i := 0; i < d; i++ {
		for j := 0; j < k; j++ {
			p.Uk.Set(i, j, svd.U.At(i, j))
		}
	}

	p.Zk = make([]float64, k)
	for i := 0; i < k; i++ {
		p.Zk[i] = svd.Z[i]
	}

	p.K = k
	p.D = d
	return nil
}

// Transform projects a sample x (length d) into PCA space (length k)
func (p *PCAModel) Transform(x []float64) ([]float64, error) {
	if len(x) != p.D {
		return nil, errors.New("wrong dimensionality")
	}

	// subtract mean
	xc := make([]float64, p.D)
	for i := 0; i < p.D; i++ {
		xc[i] = x[i] - p.Mean[i]
	}

	// y = Uk^T * xc
	y := make([]float64, p.K)
	for j := 0; j < p.K; j++ {
		sum := 0.0
		for i := 0; i < p.D; i++ {
			sum += p.Uk.At(i, j) * xc[i]
		}
		y[j] = sum
	}

	return y, nil
}

func (p *PCAModel) InverseTransform(y []float64) ([]float64, error) {
	if len(y) != p.K {
		return nil, errors.New("wrong PCA vector size")
	}

	x := make([]float64, p.D)

	// x = Uk * y
	for i := 0; i < p.D; i++ {
		sum := 0.0
		for j := 0; j < p.K; j++ {
			sum += p.Uk.At(i, j) * y[j]
		}
		x[i] = sum + p.Mean[i]
	}

	return x, nil
}
