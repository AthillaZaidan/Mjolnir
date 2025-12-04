package algeo

import (
 "fmt"
 "math"
 "time"

 "gonum.org/v1/gonum/mat"
)

func TermFrequency(termDocument *mat.Dense, tokenCounts []int) mat.Dense {
 r, c := termDocument.Dims()
 tf := mat.NewDense(r, c, nil)

 start := time.Now()

 // Normalize each column (document) by total token count in that document
 for j := 0; j < c; j++ {
  if tokenCounts[j] > 0 {
   for i := 0; i < r; i++ {
    tf.Set(i, j, termDocument.At(i, j)/float64(tokenCounts[j]))
   }
  }
 }

 fmt.Printf("Computed Term Frequency in %v\n", time.Since(start))
 return *tf
}

func InverseDocumentFrequency(termDocument *mat.Dense, docFreq []int) []float64 {
 r, _ := termDocument.Dims()
 c := termDocument.RawMatrix().Cols

 start := time.Now()

 N := float64(c)

 idf := make([]float64, r)

 for i := 0; i < r; i++ {
  if docFreq[i] > 0 {
   idf[i] = math.Log10(N / (1.0 + float64(docFreq[i])))
  } else {
   idf[i] = 0
  }
 }

 fmt.Printf("Computed Inverse Document Frequency vector in %v\n", time.Since(start))
 return idf
}

func Build_TF_IDF(termDocument *mat.Dense, tokenCounts []int, docFreq []int) ([]float64, mat.Dense) {
 tf := TermFrequency(termDocument, tokenCounts)
 idf := InverseDocumentFrequency(termDocument, docFreq)

 r, c := tf.Dims()

 start := time.Now()

 tf_idf := mat.NewDense(r, c, nil)
 for i := 0; i < r; i++ {
  for j := 0; j < c; j++ {
   tf_idf.Set(i, j, tf.At(i, j)*idf[i])
  }
 }

 fmt.Printf("Built TF-IDF matrix in %v\n", time.Since(start))
 return idf, *tf_idf
}