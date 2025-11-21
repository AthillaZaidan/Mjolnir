package algeo

import (
	"fmt"
	"math"
	"time"

	"gonum.org/v1/gonum/mat"
)

func DocumentRepresentation(result *SVDResult) *mat.Dense {
	k, n := result.Vt.Dims()

	// Create V from Vt (transpose)
	V := mat.NewDense(n, k, nil)
	V.Copy(result.Vt.T())

	D := mat.NewDense(n, k, nil)

	rawV := V.RawMatrix()
	rawD := D.RawMatrix()

	for j := 0; j < k; j++ {
		sigma := result.Z[j]
		for i := 0; i < n; i++ {
			rawD.Data[i*rawD.Stride+j] = rawV.Data[i*rawV.Stride+j] * sigma
		}
	}

	return D
}

func NormalizeDocument(D *mat.Dense) *mat.Dense {
	start := time.Now()
	r, c := D.Dims()
	Dnorm := mat.NewDense(r, c, nil)

	rawD := D.RawMatrix()
	rawDnorm := Dnorm.RawMatrix()

	for i := 0; i < r; i++ {
		norm := 0.0
		for j := 0; j < c; j++ {
			val := rawD.Data[i*rawD.Stride+j]
			norm += val * val
		}
		norm = math.Sqrt(norm)

		// Normalize row i by its norm
		if norm > 1e-12 {
			invNorm := 1.0 / norm
			for j := 0; j < c; j++ {
				rawDnorm.Data[i*rawDnorm.Stride+j] = rawD.Data[i*rawD.Stride+j] * invNorm
			}
		} else {
			for j := 0; j < c; j++ {
				rawDnorm.Data[i*rawDnorm.Stride+j] = 0
			}
		}
	}

	fmt.Printf("Normalized document representations in %v\n", time.Since(start))
	return Dnorm
}
