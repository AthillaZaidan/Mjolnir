package algeo

import (
	"errors"
	"fmt"
	"math"
	"time"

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

// gramSchmidtColumns orthonormalizes first k columns of A using Modified Gram-Schmidt
func gramSchmidtColumns(A *Matrix, k int) {
	rows, cols := A.M.Dims()

	// Only orthonormalize first k columns
	if k > cols {
		k = cols
	}

	for j := 0; j < k; j++ {
		// Get column j as a vector
		colJ := mat.NewVecDense(rows, nil)
		mat.Col(colJ.RawVector().Data, j, A.M)

		// Subtract projections from previous columns (Modified GS)
		for kk := 0; kk < j; kk++ {
			// Get column kk
			colK := mat.NewVecDense(rows, nil)
			mat.Col(colK.RawVector().Data, kk, A.M)

			// proj = (col_k . col_j) / (col_k . col_k) - but col_k is already normalized
			proj := mat.Dot(colK, colJ)

			// col_j -= proj * col_k
			if math.Abs(proj) > 1e-15 {
				colJ.AddScaledVec(colJ, -proj, colK)
			}
		}

		// Normalize column j
		norm := mat.Norm(colJ, 2)
		if norm > 1e-12 {
			colJ.ScaleVec(1.0/norm, colJ)
		}

		// Set the column back
		A.M.SetCol(j, colJ.RawVector().Data)
	}
}

// ComputeSVD computes SVD of X (d x N) using eigen-decomposition of X^T X.
func ComputeSVD(X Matrix, eps float64, maxIter int, k int) (*SVDResult, error) {
	start := time.Now()
	d, N := X.M.Dims()
	if N == 0 || d == 0 {
		return nil, errors.New("empty matrix")
	}

	// XtX = X^T * X  (N x N)
	t0 := time.Now()
	var Xt mat.Dense
	Xt.CloneFrom(X.M.T())
	var XtX mat.Dense
	XtX.Mul(&Xt, X.M)
	fmt.Printf("  [SVD] X^T * X computation: %v\n", time.Since(t0))

	// eigen-decompose XtX (N x N)
	t1 := time.Now()
	vals, Vmat := QREigenDecomposition(Matrix{&XtX}, eps, maxIter)
	fmt.Printf("  [SVD] Eigendecomposition: %v\n", time.Since(t1))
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
	t2 := time.Now()
	U := mat.NewDense(d, r, nil)
	U.Mul(X.M, Vmat)
	fmt.Printf("  [SVD] U = X * V multiplication: %v\n", time.Since(t2))

	// Scale columns by 1/sigma-i
	for i := 0; i < r; i++ {
		if Z[i] > 1e-12 {
			invSigma := 1.0 / Z[i]
			for k := 0; k < d; k++ {
				U.Set(k, i, U.At(k, i)*invSigma)
			}
		} else {
			// singular value zero: set column to zero
			for k := 0; k < d; k++ {
				U.Set(k, i, 0.0)
			}
		}
	}

	// Orthonormalize top k columns using Gram-Schmidt for numerical stability
	t3 := time.Now()
	if k > 0 && k <= r {
		fmt.Printf("  [SVD] Running Gram-Schmidt on top %d columns...\n", k)
		Uwrap := Matrix{U}
		gramSchmidtColumns(&Uwrap, k)
		fmt.Printf("  [SVD] Gram-Schmidt orthonormalization: %v\n", time.Since(t3))
	} else {
		fmt.Printf("  [SVD] Skipping Gram-Schmidt (k=%d, r=%d): %v\n", k, r, time.Since(t3))
	}

	// return VT as mat.Dense (r x N) - transpose of Vmat
	// If r == N, just transpose the whole matrix, otherwise extract and transpose
	var VTrans *mat.Dense
	if r == N {
		VTrans = mat.DenseCopyOf(Vmat.T())
	} else {
		// Extract first r columns and transpose
		Vout := mat.NewDense(N, r, nil)
		for i := 0; i < N; i++ {
			for j := 0; j < r; j++ {
				Vout.Set(i, j, Vmat.At(i, j))
			}
		}
		VTrans = mat.DenseCopyOf(Vout.T())
	}

	fmt.Printf("  [SVD] Total SVD time: %v\n", time.Since(start))
	return &SVDResult{U: U, Z: Z, Vt: VTrans}, nil
}
