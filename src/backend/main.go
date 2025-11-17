package main

import (
	algeo "mjolnir-backend/math"
	"net/http"

	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"

	"github.com/gin-gonic/gin"
)

// album represents data about a record album.
type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

// albums slice to seed record album data.
var albums = []album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

// getAlbums responds with the list of all albums as JSON.
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// func main() {
//     router := gin.Default()
//     router.GET("/albums", getAlbums)

//     router.Run("localhost:8080")
// }

func printMatrix(name string, M *mat.Dense) {
	r, c := M.Dims()
	fmt.Printf("%s (%dx%d):\n", name, r, c)
	fa := mat.Formatted(M, mat.Prefix(""), mat.Squeeze())
	fmt.Println(fa)
	fmt.Println()
}

func main() {

	// 1. Build a small test matrix X (d x N)
	data := []float64{
		1, 4,
		2, 5,
		3, 6,
	}

	X := algeo.FromData(3, 2, data) // (d=3 rows, N=2 cols)

	fmt.Println("=== Original Matrix X ===")
	printMatrix("X", X.M)

	// 2. Compute SVD
	svd, err := algeo.ComputeSVD(X, 1e-12, 100)
	if err != nil {
		panic(err)
	}

	fmt.Println("=== SVD Results ===")
	printMatrix("U", svd.U)

	fmt.Printf("Singular values (Z): %v\n\n", svd.Z)

	printMatrix("V^T", svd.Vt)

	// 3. Reconstruct X ≈ U * diag(Z) * Vt
	d, r := svd.U.Dims()
	_, N := svd.Vt.Dims()

	// Build diag(Z)
	Sigma := mat.NewDense(r, r, nil)
	for i := 0; i < r; i++ {
		Sigma.Set(i, i, svd.Z[i])
	}

	// Compute U * Sigma
	var US mat.Dense
	US.Mul(svd.U, Sigma)

	// Compute (U*Sigma) * Vt
	var Xrecon mat.Dense
	Xrecon.Mul(&US, svd.Vt)

	fmt.Println("=== Reconstructed Matrix X' ===")
	printMatrix("X_reconstructed", &Xrecon)

	// 4. Compute reconstruction error
	var errorSum float64
	for i := 0; i < d; i++ {
		for j := 0; j < N; j++ {
			diff := X.M.At(i, j) - Xrecon.At(i, j)
			errorSum += diff * diff
		}
	}
    
	fmt.Printf("Reconstruction error (Fro norm): %.12f\n", math.Sqrt(errorSum))

	fmt.Println("\n=== PCA TEST ===")

	pca := algeo.PCAModel{}
	err = pca.Fit(X, 1, 1e-12, 50) // reduce to 1D
	if err != nil {
		panic(err)
	}

	fmt.Println("Mean:", pca.Mean)
	fmt.Println("U1:", pca.Uk)

	proj, _ := pca.Transform([]float64{1, 2, 3})
	fmt.Println("Projection of [1 2 3]:", proj)

	recon, _ := pca.InverseTransform(proj)
	fmt.Println("Reconstruction of projection:", recon)

}
