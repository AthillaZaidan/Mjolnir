package algeo

import (
	"fmt"
	"math"
	"sort"
	"time"

	"gonum.org/v1/gonum/mat"
)

// Householder reflection to zero out sub-diagonal entries
func householder(v []float64) ([]float64, float64) {
	n := len(v)
	sigma := 0.0

	for i := 1; i < n; i++ {
		sigma += v[i] * v[i]
	}

	u := make([]float64, n)
	copy(u, v)

	if sigma == 0 {
		// return u where u[0] = 1 and beta=0 → identity reflector
		return u, 0
	}

	alpha := math.Sqrt(v[0]*v[0] + sigma)
	if v[0] <= 0 {
		u[0] = v[0] - alpha
	} else {
		u[0] = -sigma / (v[0] + alpha)
	}

	beta := 2 * u[0] * u[0] / (sigma + u[0]*u[0])

	// normalize vector u so that u[0] = 1 for numerical stability
	for i := range u {
		u[i] /= u[0]
	}
	u[0] = 1

	return u, beta
}

// QR decomposition, returns Q and R
func QRDecompose(A *mat.Dense) (*mat.Dense, *mat.Dense) {
	r, c := A.Dims()
	R := mat.DenseCopyOf(A)
	Q := mat.NewDense(r, r, nil)

	// Initialize Q as identity
	for i := 0; i < r; i++ {
		Q.Set(i, i, 1)
	}

	for k := 0; k < c && k < r-1; k++ {
		// Extract subvector from R starting at diagonal element
		nRows := r - k
		v := make([]float64, nRows)
		for i := 0; i < nRows; i++ {
			v[i] = R.At(k+i, k)
		}

		// Householder reflection for vector
		u, beta := householder(v)
		if beta == 0 {
			continue
		}

		// Apply reflector: R[k:, k:] -= beta * u * (uᵀ R[k:, k:])
		rawR := R.RawMatrix().Data
		strideR := R.RawMatrix().Stride
		for j := k; j < c; j++ {
			// dot = uᵀ * R_col
			dot := 0.0
			for i := 0; i < nRows; i++ {
				dot += u[i] * rawR[(k+i)*strideR+j]
			}
			betaDot := beta * dot
			for i := 0; i < nRows; i++ {
				idx := (k+i)*strideR + j
				rawR[idx] -= betaDot * u[i]
			}
		}

		// Apply to Q: Q[:, k:] -= (Q[:, k:] u) * (beta uᵀ)
		rawQ := Q.RawMatrix().Data
		strideQ := Q.RawMatrix().Stride
		for i := 0; i < r; i++ {
			// dot = Q_row ⋅ u
			dot := 0.0
			for t := 0; t < nRows; t++ {
				dot += rawQ[i*strideQ+(k+t)] * u[t]
			}
			betaDot := beta * dot
			for t := 0; t < nRows; t++ {
				idx := i*strideQ + (k + t)
				rawQ[idx] -= betaDot * u[t]
			}
		}

	}

	return Q, R
}

// Computes top k eigenvalues + eigenvectors for symmetric matrices
func QREigenDecomposition(A Matrix, eps float64, maxIter int, k int) ([]float64, *mat.Dense) {
	start := time.Now()
	n, _ := A.M.Dims()
	Ak := mat.DenseCopyOf(A.M)

	r := n
	if k > 0 && k < n {
		r = k
		fmt.Printf("  [QR] Computing top %d eigenvalues (from %d)\n", r, n)
	}

	// Q_total accumulates eigenvectors
	Q_total := mat.NewDense(n, n, nil)
	for i := 0; i < n; i++ {
		Q_total.Set(i, i, 1)
	}

	iterStart := time.Now()
	for iter := 0; iter < maxIter; iter++ {

		Q, R := QRDecompose(Ak)

		// Ak = R * Q
		AkNew := mat.NewDense(n, n, nil)
		AkNew.Mul(R, Q)
		Ak = AkNew

		// Accumulate eigenvectors
		Qtemp := mat.NewDense(n, n, nil)
		Qtemp.Mul(Q_total, Q)
		Q_total = Qtemp

		// Check convergence
		offDiag := 0.0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if i != j {
					offDiag += math.Abs(Ak.At(i, j))
				}
			}
		}
		if offDiag < eps {
			fmt.Printf("  [QR] Converged after %d iterations in %v\n", iter+1, time.Since(iterStart))
			break
		}
	}

	// Extract eigenvalues (diagonal) using raw access
	t0 := time.Now()
	vals := make([]float64, n)
	rawAk := Ak.RawMatrix()
	for i := 0; i < n; i++ {
		vals[i] = rawAk.Data[i*rawAk.Stride+i]
	}

	// Sort eigenvalues + eigenvectors largest → smallest
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}

	sort.Slice(idx, func(i, j int) bool {
		return vals[idx[i]] > vals[idx[j]]
	})

	// Only extract top r eigenvalues and eigenvectors
	sortedVals := make([]float64, r)
	V := mat.NewDense(n, r, nil)

	// Reorder columns using gonum column views - only top r
	for newIdx := 0; newIdx < r; newIdx++ {
		oldIdx := idx[newIdx]
		sortedVals[newIdx] = vals[oldIdx]
		// Copy column oldIdx to column newIdx
		col := mat.Col(nil, oldIdx, Q_total)
		V.SetCol(newIdx, col)
	}
	fmt.Printf("  [QR] Eigenvalue extraction and sorting (top %d): %v\n", r, time.Since(t0))
	fmt.Printf("  [QR] Total QR eigendecomposition: %v\n", time.Since(start))

	return sortedVals, V
}
