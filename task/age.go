package main

import (
	"fmt"
)

func validateLicense() {
	fmt.Print("Age: ")
	var age int64
	var license bool = true
	fmt.Scan(&age)

	if license && age > 15 {
		fmt.Println("Puede seguir avanzando")
	} else {
		fmt.Println("No puede seguir circulando")
	}
}
