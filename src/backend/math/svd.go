package algeo_math

import (
	"errors"
	"math"

	"gonum.org/v1/gonum/mat"
)

// SVDResult stores results of Singular Value Decomposition
// U = left singular vectors (orthogonal) (d x N)
// Z = singular values (non-negative, sorted descending)
// VT = right singular vectors, transposed (also orthogonal) (N x N)
type SVDResult struct {
	U  *mat.Dense
	Z  []float64 // We store singular values as just a slice, as we won't need the diagonal matrix.
	Vt *mat.Dense
}

// gramSchmidtColumns orthonormalizes columns of A
func gramSchmidtColumns(A *Matrix) {
	rows, cols := A.M.Dims()

	// subtract projections onto previous columns
	for j := 0; j < cols; j++ {
		for k := 0; k < j; k++ {

			// proj = (col_k . col_j), no need to divide by (col_k . col_k) since col_k is normalized in the SVD.
			sum := 0.0
			for i := 0; i < rows; i++ {
				sum += A.M.At(i, k) * A.M.At(i, j)
			}

			// subtract sum * col_k from col_j
			if sum != 0 {
				for i := 0; i < rows; i++ {
					A.M.Set(i, j, A.M.At(i, j)-sum*A.M.At(i, k))
				}
			}
		}

		// renormalize column to account for numerical drift
		norm := 0.0
		for i := 0; i < rows; i++ {
			norm += A.M.At(i, j) * A.M.At(i, j)
		}

		norm = math.Sqrt(norm)
		if norm > 1e-12 {
			for i := 0; i < rows; i++ {
				A.M.Set(i, j, A.M.At(i, j)/norm)
			}
		}
	}
}

// ComputeSVD computes SVD of X (d x N) using eigen-decomposition of X^T X.
// eps and maxIter are forwarded to Jacobi.
func ComputeSVD(X Matrix, eps float64, maxIter int) (*SVDResult, error) {
	d, N := X.M.Dims()
	if N == 0 || d == 0 {
		return nil, errors.New("empty matrix")
	}

	// XtX = X^T * X  (N x N)
	var Xt mat.Dense
	Xt.CloneFrom(X.M.T())
	var XtX mat.Dense
	XtX.Mul(&Xt, X.M)

	// eigen-decompose XtX (N x N)
	vals, Vmat := sortedEigen(Matrix{&XtX}, eps, maxIter)
	// vals are lambda-i, round to 0
	for i := range vals {
		if vals[i] < 0 && math.Abs(vals[i]) < 1e-12 {
			vals[i] = 0
		}
	}

	// singular values sigma-i= sqrt(lambda-i)
	r := N
	Z := make([]float64, r)
	for i := 0; i < r; i++ {
		Z[i] = math.Sqrt(math.Max(0, vals[i]))
	}

	// Build U columns: u_i = (1/sigma-i) * X * v_i
	U := mat.NewDense(d, r, nil)
	for i := 0; i < r; i++ {

		// get v_i (column i of Vmat)
		vi := mat.NewVecDense(N, nil)
		for j := 0; j < N; j++ {
			vi.SetVec(j, Vmat.At(j, i))
		}

		// tmp = X * v_i  (d vector)
		var tmp mat.VecDense
		tmp.MulVec(X.M, vi)

		// scale by 1/sigma-i
		if Z[i] > 1e-12 {
			for k := 0; k < d; k++ {
				U.Set(k, i, tmp.AtVec(k)/Z[i])
			}
		} else {
			// singular value zero (or near): produce orthonormal vector
			// Fill with zeros for now; later we can reorthonormalize if needed.
			for k := 0; k < d; k++ {
				U.Set(k, i, 0.0)
			}
		}
	}

	// If some U columns are zero due to zero singulars, orthonormalize U columns using Gram-Schmidt
	Uwrap := Matrix{U}
	gramSchmidtColumns(&Uwrap)

	// return VT as mat.Dense (N x r)
	Vout := mat.NewDense(N, r, nil)
	for i := 0; i < N; i++ {
		for j := 0; j < r; j++ {
			Vout.Set(i, j, Vmat.At(i, j))
		}
	}

	VTrans := mat.DenseCopyOf(Vout.T())

	return &SVDResult{U: U, Z: Z, Vt: VTrans}, nil
}
