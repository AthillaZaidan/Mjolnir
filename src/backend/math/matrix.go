package algeo_math

import (
	"gonum.org/v1/gonum/mat"
)

type Matrix struct {
	M *mat.Dense
}

func NewMatrix(r, c int) Matrix {
	return Matrix{mat.NewDense(r, c, nil)}
}

func FromData(r, c int, data []float64) Matrix {
	return Matrix{mat.NewDense(r, c, data)}
}

func (A Matrix) At(i, j int) float64 {
	return A.M.At(i, j)
}

func (A *Matrix) Set(i, j int, v float64) {
	A.M.Set(i, j, v)
}

func (A Matrix) Dims() (r, c int) {
	return A.M.Dims()
}

func (A Matrix) Rows() int { return A.M.RawMatrix().Rows }
func (A Matrix) Cols() int { return A.M.RawMatrix().Cols }

func (A Matrix) Multiply(B Matrix) Matrix {
	out := NewMatrix(A.Rows(), B.Cols())
	out.M.Mul(A.M, B.M)
	return out
}

func (A Matrix) Transpose() Matrix {
	r, c := A.Cols(), A.Rows()
	out := NewMatrix(r, c)
	out.M.CloneFrom(A.M.T())
	return out
}
