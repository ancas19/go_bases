package main

import (
	"external_package/matrix"
)

func main() {
	matrix1 := matrix.New(
		[]float64{2, 3, 4},
		[]float64{2, 5, 33},
		[]float64{2, 78, 49},
	)
	matrix1.Print()
	matrix1 = matrix.Make(10, 10)
	matrix1.Print()
}
