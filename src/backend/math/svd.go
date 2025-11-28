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
	k  int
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

	// use power iteration
	t1 := time.Now()
	vals, Vmat, err := PowerIterationEigenDecomposition(Matrix{&XtX}, eps, maxIter, k)
	if err != nil {
		return nil, err
	}
	fmt.Printf("  [SVD] Eigendecomposition: %v\n", time.Since(t1))

	// vals are lambda-i, round to 0
	for i := range vals {
		if vals[i] < 0 && math.Abs(vals[i]) < 1e-12 {
			vals[i] = 0
		}
	}

	r := len(vals)
	fmt.Printf("  [SVD] Computing rank-%d decomposition\n", r)

	Z := make([]float64, r)
	for i := 0; i < r; i++ {
		Z[i] = math.Sqrt(math.Max(0, vals[i]))
	}

	// Build U columns: u_i = (1/sigma-i) * X * v_i
	t2 := time.Now()
	U := mat.NewDense(d, r, nil)
	U.Mul(X.M, Vmat)
	fmt.Printf("  [SVD] U = X * V[:%d] multiplication: %v\n", r, time.Since(t2))

	// Scale columns by 1/sigma-i using raw data access
	rawU := U.RawMatrix()
	for i := 0; i < r; i++ {
		if Z[i] > 1e-12 {
			invSigma := 1.0 / Z[i]
			for row := 0; row < d; row++ {
				idx := row*rawU.Stride + i
				rawU.Data[idx] *= invSigma
			}
		} else {
			// singular value zero: set column to zero
			for row := 0; row < d; row++ {
				rawU.Data[row*rawU.Stride+i] = 0.0
			}
		}
	}

	t3 := time.Now()
	needsGS := false

	if r > 1 {
		// check orthogonality
		col0 := mat.NewVecDense(d, nil)
		col1 := mat.NewVecDense(d, nil)
		mat.Col(col0.RawVector().Data, 0, U)
		mat.Col(col1.RawVector().Data, 1, U)
		dotProd := math.Abs(mat.Dot(col0, col1))
		if dotProd > 1e-10 {
			needsGS = true
		}
	}

	if needsGS && r > 0 {
		fmt.Printf("  [SVD] Running Gram-Schmidt on %d columns...\n", r)
		Uwrap := Matrix{U}
		gramSchmidtColumns(&Uwrap, r)
		fmt.Printf("  [SVD] Gram-Schmidt orthonormalization: %v\n", time.Since(t3))
	} else {
		fmt.Printf("  [SVD] Skipping Gram-Schmidt (already orthogonal): %v\n", time.Since(t3))
	}

	// return VT as mat.Dense (r x N) - transpose of Vmat
	VTrans := mat.DenseCopyOf(Vmat.T())

	fmt.Printf("  [SVD] Total SVD time: %v\n", time.Since(start))
	return &SVDResult{U: U, Z: Z, Vt: VTrans, k: k}, nil
}
