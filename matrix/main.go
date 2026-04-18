package main

import (
	"fmt"
	"matrix/models"
)

func main() {
	m, err := models.New([]float64{2, 7, 6, 8}, []float64{4, 7, 4, 7}, []float64{5, 6, 1, 7}, []float64{5, 6, 1, 7})
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	m.Print()
}
