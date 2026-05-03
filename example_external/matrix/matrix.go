package matrix

import (
	"fmt"
	"math"
	"math/rand"
)

type Matrix struct {
	M         [][]float64
	H         int64
	W         int64
	quadratic bool
	maxValue  float64
}

func New(v ...[]float64) *Matrix {
	m := Matrix{}
	m.Set(v)
	return &m
}

func (m *Matrix) Set(v [][]float64) {
	m.H = int64(len(v))
	for i := 0; i < len(v); i++ {
		if i == 0 {
			m.W = int64(len(v[i]))

		} else if m.W != int64(len(v[i])) {
			panic("Error in  the matix size")
		}

		for j := 0; j < len(v[i]); j++ {
			value := math.Sqrt(v[i][j] * v[i][j])
			if value > m.maxValue {
				m.maxValue = value
			}
		}
	}
	m.M = v
	m.quadratic = m.H == m.W
}

func (m *Matrix) Print() {
	for i := 0; i < len(m.M); i++ {
		fmt.Print("[ ")
		for j := 0; j < len(m.M[i]); j++ {
			fmt.Printf("%.f ", m.M[i][j])
		}
		fmt.Print("]\n")
	}
	fmt.Println(m.H, "X", m.W)
	fmt.Println(m.quadratic)
}

func Make(h, w int) *Matrix {
	var matrix [][]float64
	for i := 0; i < h; i++ {
		var vec []float64
		for j := 0; j < w; j++ {
			vec = append(vec, 100*rand.Float64())
		}
		matrix = append(matrix, vec)
	}
	m := Matrix{}
	m.Set(matrix)
	return &m
}
