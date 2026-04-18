package main

import (
	"fmt"
)

func maps() {

	ml := make(map[string]int64)
	ml["a"] = 23
	ml["b"] = 45
	ml["e"] = 67

	fmt.Println(ml)
	fmt.Println(ml["b"])

	delete(ml, "a")
	ml["b"] = 0
	fmt.Println(ml)

	v, ok := ml["b"]
	fmt.Println("The value:  ", v, "Present? ", ok)

	v, ok = ml["t"]
	fmt.Println("The value:  ", v, "Present? ", ok)

	m2 := map[int]string{
		1: "33",
	}

	fmt.Println(m2)
}
