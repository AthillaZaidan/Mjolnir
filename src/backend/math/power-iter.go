package algeo

import (
	"errors"
	"fmt"
	"math"
	"time"

	"gonum.org/v1/gonum/mat"
)

// powerIteration finds the dominant eigenvector and eigenvalue of matrix A
func powerIteration(A *mat.Dense, eps float64, maxIter int) (float64, *mat.VecDense, error) {
	n, _ := A.Dims()

	// Initialize random vector
	v := mat.NewVecDense(n, nil)
	for i := 0; i < n; i++ {
		v.SetVec(i, 1.0/math.Sqrt(float64(n)))
	}

	var lambda float64
	for iter := 0; iter < maxIter; iter++ {
		// v_new = A * v
		vNew := mat.NewVecDense(n, nil)
		vNew.MulVec(A, v)

		// Compute eigenvalue estimate: lambda = v^T * A * v
		lambda = mat.Dot(v, vNew)

		// Normalize
		norm := mat.Norm(vNew, 2)
		if norm < 1e-15 {
			return 0, v, errors.New("zero norm in power iteration")
		}
		vNew.ScaleVec(1.0/norm, vNew)

		// Check convergence
		diff := mat.NewVecDense(n, nil)
		diff.SubVec(vNew, v)
		if mat.Norm(diff, 2) < eps {
			v = vNew
			break
		}
		v = vNew
	}

	return lambda, v, nil
}

// deflate removes the contribution of eigenvector v with eigenvalue lambda from matrix A
func deflate(A *mat.Dense, lambda float64, v *mat.VecDense) *mat.Dense {
	n, _ := A.Dims()
	Anew := mat.NewDense(n, n, nil)
	Anew.Copy(A)

	// A_new = A - lambda * v * v^T
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			val := Anew.At(i, j) - lambda*v.AtVec(i)*v.AtVec(j)
			Anew.Set(i, j, val)
		}
	}

	return Anew
}

// PowerIterationEigenDecomposition computes top k eigenvalues + eigenvectors using power iteration
func PowerIterationEigenDecomposition(A Matrix, eps float64, maxIter int, k int) ([]float64, *mat.Dense, error) {
	start := time.Now()
	n, _ := A.M.Dims()

	r := k
	if k > n {
		r = n
	}

	fmt.Printf("  [Power Iteration] Computing top %d eigenvalues (from %d)\n", r, n)

	vals := make([]float64, r)
	Vmat := mat.NewDense(n, r, nil)

	Acurrent := mat.DenseCopyOf(A.M)

	for i := 0; i < r; i++ {
		// Find dominant eigenvector of current matrix
		lambda, v, err := powerIteration(Acurrent, eps, maxIter)
		if err != nil {
			return nil, nil, fmt.Errorf("power iteration failed at component %d: %w", i, err)
		}

		vals[i] = lambda
		Vmat.SetCol(i, v.RawVector().Data)

		// Deflate matrix for next iteration
		if i < r-1 {
			Acurrent = deflate(Acurrent, lambda, v)
		}
	}

	fmt.Printf("  [Power Iteration] Total eigendecomposition: %v\n", time.Since(start))
	return vals, Vmat, nil
}
