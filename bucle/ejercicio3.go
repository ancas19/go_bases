package main

import (
	"fmt"
)

func ejercicio3() {
	values := map[int64]string{
		10: "notebook",
		15: "tv",
		21: "heladera",
		27: "monitor",
		35: "camara",
	}

	var input int64 = 1
	var arrayValues []string
	for input != 0 {
		fmt.Scan(&input)
		var mapValue, _ = values[input]
		if mapValue != "" {
			arrayValues = append(arrayValues, mapValue)
		} else {
			arrayValues = append(arrayValues, "No-encontrado")
		}
	}
	fmt.Println(arrayValues)
}
