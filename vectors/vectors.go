package main

import (
	"fmt"
	"unsafe"
)

func vector() {
	var myArray [4]int64
	myArray[0] = 1
	fmt.Println(myArray)

	myStringArray := [3]string{"Val2", "Val3", "val100"}
	fmt.Println(myStringArray)

	myArray[1] = 4
	myArray[3] = 100
	fmt.Println(myArray)
	fmt.Printf("Size : %d\n", len(myArray))
	fmt.Printf("Type : %T, bytes: %d, bits: %d\n", myArray, unsafe.Sizeof(myArray), unsafe.Sizeof(myArray)*8)
}
