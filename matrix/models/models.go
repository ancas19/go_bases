package models

import "fmt"

type Matix struct {
	M         [][]float64
	H         int64
	W         int64
	Quadratic bool
}

func New(d ...[]float64) (*Matix, error) {
	matrix := Matix{
		H: int64(len(d)),
	}
	for i := 0; i < len(d); i++ {
		if i == 0 {
			matrix.W = int64(len(d[i]))
			continue
		}
		if int64(len(d[i])) != matrix.W {
			return nil, fmt.Errorf("There is an error in the content of the matix")
		}
	}
	matrix.M = d
	matrix.Quadratic = (matrix.H == matrix.W)
	return &matrix, nil
}

func (matrix *Matix) Print() {
	for i := 0; i < len(matrix.M); i++ {
		fmt.Print("[ ")
		for j := 0; j < len(matrix.M[i]); j++ {
			fmt.Printf("%.0f ", matrix.M[i][j])
		}
		fmt.Print("]\n")
	}
	fmt.Printf("Dimenssions: %d X %d\n", matrix.H, matrix.W)
	fmt.Println("Quadratic: ", matrix.Quadratic)
}
