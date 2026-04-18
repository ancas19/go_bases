package main

import "fmt"

func ejercicio2() {
	var slice []int64
	var input int64 = 1
	for input != 0 {
		fmt.Print("Ingresa el siguiente valor: ")
		fmt.Scan(&input)
		if input != 0 {
			slice = append(slice, input)
		}

	}

	fmt.Println(slice)

}
