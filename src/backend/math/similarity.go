package algeo

import (
	"gonum.org/v1/gonum/mat"
)

// PCASimilarity computes coefficients for reconstructing X using PCA eigenvectors
func PCASimilarity(X []float64, pca *PCAModel) []float64 {
	Xc := make([]float64, pca.D)
	for i := 0; i < pca.D; i++ {
		Xc[i] = X[i] - pca.Mean[i]
	}

	XcVec := mat.NewVecDense(pca.D, Xc)

	UTk := pca.Uk.T()
	cVec := mat.NewVecDense(pca.K, nil)
	cVec.MulVec(UTk, XcVec)

	c := make([]float64, pca.K)
	for i := 0; i < pca.K; i++ {
		c[i] = cVec.AtVec(i)
	}

	return c
}

