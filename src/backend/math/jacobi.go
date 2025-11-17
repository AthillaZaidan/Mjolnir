package algeo_math

import (
	"math"
	"sort"

	"gonum.org/v1/gonum/mat"
)

// jacobiRotate applies a Jacobi rotation to A and updates V (both n×n).
// if given p and q of matrix A, performs rotations until A[p,q] and A[q,p] = 0.
func jacobiRotate(A *mat.Dense, V *mat.Dense, p, q int) {
	n, _ := A.Dims()
	app := A.At(p, p)
	aqq := A.At(q, q)
	apq := A.At(p, q)
	if apq == 0 {
		return // sudah
	}
	angle := 0.5 * math.Atan2(2*apq, aqq-app)
	cos := math.Cos(angle)
	sin := math.Sin(angle)

	// Update A: A = P^T * A * P (we update rows and columns)
	for i := 0; i < n; i++ {
		if i == p || i == q {
			continue
		}
		aip := A.At(i, p)
		aiq := A.At(i, q)
		A.Set(i, p, (cos*aip)-(sin*aiq))
		A.Set(p, i, A.At(i, p)) // symmetric
		A.Set(i, q, (sin*aip)+(cos*aiq))
		A.Set(q, i, A.At(i, q))
	}

	// update the diagonal entries p,p and q,q and zero p,q
	appNew := cos*cos*app - (2 * sin * cos * apq) + (sin * sin * aqq)
	aqqNew := sin*sin*app + (2 * sin * cos * apq) + (cos * cos * aqq)
	A.Set(p, p, appNew)
	A.Set(q, q, aqqNew)
	A.Set(p, q, 0)
	A.Set(q, p, 0)

	// update eigenvector matrix V
	for i := 0; i < n; i++ {
		vip := V.At(i, p)
		viq := V.At(i, q)
		V.Set(i, p, cos*vip-sin*viq)
		V.Set(i, q, sin*vip+cos*viq)
	}
}

// EigenJacobi runs Jacobi diagonalization on symmetric matrix A (as Matrix wrapper).
// eps is convergence tolerance (in epsilon, maybe arount 1e-8 until 1e-12 (?)) for max off-diagonal absolute value, maxIter is iteration limit.
func eigenJacobi(A Matrix, eps float64, maxIter int) (eigenValues []float64, eigenVectors Matrix) {

	// clone A into a mat.Dense for mutation
	n, _ := A.Dims()
	Ad := mat.DenseCopyOf(A.M)

	// initialize V = Identity matrix
	V := mat.NewDense(n, n, nil)
	for i := 0; i < n; i++ {
		V.Set(i, i, 1.0)
	}

	// find largest off-diagonal element
	for iter := 0; iter < maxIter; iter++ {
		maxVal := 0.0
		p, q := 0, 1
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				v := math.Abs(Ad.At(i, j))
				if v > maxVal {
					maxVal = v
					p = i
					q = j
				}
			}
		}
		if maxVal < eps {
			break
		}
		jacobiRotate(Ad, V, p, q)
	}

	// extract eigenvalues and eigenvectors
	eigenValues = make([]float64, n)
	for i := 0; i < n; i++ {
		eigenValues[i] = Ad.At(i, i)
	}
	return eigenValues, Matrix{V}
}

// SortedEigen computes eigenpairs and returns them sorted by descending eigenvalue.
// Returns vals (len n) and V where columns are corresponding eigenvectors.
func sortedEigen(A Matrix, eps float64, maxIter int) (vals []float64, V Matrix) {
	vals, V = eigenJacobi(A, eps, maxIter)
	// create indices and sort by vals descending
	n := len(vals)
	idx := make([]int, n)
	for i := 0; i < n; i++ {
		idx[i] = i
	}
	sort.Slice(idx, func(i, j int) bool { return vals[idx[i]] > vals[idx[j]] })

	// reorder vals and columns of V
	sortedVals := make([]float64, n)
	sortedV := NewMatrix(n, n)
	for newi, oldi := range idx {
		sortedVals[newi] = vals[oldi]
		// copy column oldi into column newi
		for r := 0; r < n; r++ {
			sortedV.Set(r, newi, V.At(r, oldi))
		}
	}
	return sortedVals, sortedV
}
