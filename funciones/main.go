package main

import (
	"fmt"
	"funciones/function"
)

func main() {
	fmt.Println(function.Add(3, 5))
	function.RepeatString(100, "Andrés")
	result, error := function.Calc(7, 4.5, 6)
	if error != nil {
		fmt.Println(error.Error())
	} else {
		fmt.Println("Value: ", result)
	}

	val1, val2 := function.Split(34)
	fmt.Println("Val1: ", val1, "Val2: ", val2)

	fmt.Println("Suma de valores: ", function.SumValues(2, 546, 78, 89, 0, 2.7, 89, 21, -2, -100, 232))

	result, error = function.MOperations(function.DIV, 3, 45, 22, 6, 78, 9, 9)
	if error != nil {
		fmt.Println(error.Error())
	} else {
		fmt.Println("Value: ", result)
	}

	function := function.FactoryOperation(function.SUB)
	fmt.Println(function(34.6, 5))
}
