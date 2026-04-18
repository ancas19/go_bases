package main

import (
	"fmt"
)

func main() {
	fmt.Println("=========OPERATORS============")
	yearsOld := 32
	fmt.Println(yearsOld > 30)
	fmt.Println(yearsOld < 32)
	fmt.Println(yearsOld <= 30)
	fmt.Println(yearsOld >= 40)
	fmt.Println(yearsOld == 32)

	fmt.Println("=========OR============")
	// OR

	fmt.Println(yearsOld < 32 || yearsOld == 32)
	fmt.Println(yearsOld < 32 || yearsOld == 33)

	fmt.Println("=========AND============")
	// AND

	fmt.Println(yearsOld < 32 && yearsOld == 32)
	fmt.Println(yearsOld < 40 && yearsOld == 32)

	fmt.Println("=========NOT============")
	// !

	fmt.Println(!true)
	fmt.Println(!false)

	fmt.Println(yearsOld < 25 && yearsOld == 32 || yearsOld < 40)
	fmt.Println(yearsOld < 25 && (yearsOld == 32 || yearsOld < 40))

	fmt.Println("======================CONDITIONALS=======================")
	fmt.Print("edad: ")
	fmt.Scan(&yearsOld)
	if yearsOld > 18 {
		fmt.Printf("%d is higher than 18\n", yearsOld)
	} else {
		fmt.Printf("%d is lower than 18\n", yearsOld)
	}

	fmt.Println("======================SWITCH=======================")
	var number int64
	fmt.Print("Select a number: ")
	fmt.Scan(&number)
	switch number {
	case 1:
		fmt.Println("one")
	case 10:
		fmt.Println("ten")
	default:
		fmt.Println("wrong number")
	}
}
