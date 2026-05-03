package main

import "fmt"

func main() {
	var a uint32 = 213
	fmt.Printf("Number %d in binary is %b\n", a, a)
	fmt.Printf("\nLeft shift\n")
	fmt.Printf("Number %d in binary is %b\n", a<<1, a<<1)
	fmt.Printf("Number %d in binary is %b\n", a<<10, a<<10)

	fmt.Printf("\nRight shift\n")
	fmt.Printf("Number %d in binary is %b\n", a>>1, a>>1)
	fmt.Printf("Number %d in binary is %b\n", a>>5, a>>5)

	var b uint16 = 20
	fmt.Printf("'a' : %.3d - %.10b\n", a, a)
	fmt.Printf("'a' : %.3d - %.10b\n", b, b)

	fmt.Printf()
}
