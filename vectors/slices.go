package main

import (
	"fmt"
)

func silcesFunc() {
	var slice []int64
	fmt.Printf("Size: %d, value %v\n", len(slice), slice)
	slice = append(slice, 23, 25, 45, 78, 96, 36, 21, 45)
	fmt.Printf("Size: %d, value %v\n", len(slice), slice)
	mySlice := slice[2:6]
	fmt.Printf("Size: %d, value %v\n", len(mySlice), mySlice)

	fmt.Println(&slice[2])
	fmt.Println(&mySlice[0])
	mySlice[0] = 80
	mySlice[2] = 100
	fmt.Println(slice)
	fmt.Println(slice[:4])
	fmt.Println(slice[3:])
	superSlice := make([]int, 45, 87)
	println(superSlice)
	println(superSlice[5])
}
