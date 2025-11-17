package algeo_math

import "math"

type Vector []float64

func Dot(a, b Vector) float64 {
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func Add(a, b Vector) Vector {
	out := make(Vector, len(a))
	for i := range a {
		out[i] = a[i] + b[i]
	}
	return out
}

func Sub(a, b Vector) Vector {
	out := make(Vector, len(a))
	for i := range a {
		out[i] = a[i] - b[i]
	}
	return out
}

func Scale(a Vector, c float64) Vector {
	out := make(Vector, len(a))
	for i := range a {
		out[i] = a[i] * c
	}
	return out
}

func Norm(a Vector) float64 {
	return math.Sqrt(Dot(a, a))
}

func Distance(a, b Vector) float64 {
	diff := Sub(a, b)
	return Norm(diff)
}

func CosineSimilarity(a, b Vector) float64 {
	return Dot(a, b) / (Norm(a) * Norm(b))
}
