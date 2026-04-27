package main

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

func main() {
	v1 := []float64{2.8, 3.6, 5.2, 5.0}
	v2 := []int64{2, 5, 67, 89}
	fmt.Println(Sum(v1))
	fmt.Println(Sum(v2))
	fmt.Println("Generic by interface")
	fmt.Println(Sum2(v2))
	fmt.Println(Sum2(v1))
	fmt.Println("Generic ANY")
	anyType(33, 45)
	anyType("Wwewe", "wwewe")
	AnyTypeTwo("wwedsfds", v1)
	fmt.Println("Comparate values")
	ComparateByType(4, 4)
	ComparateByType("", "ewewe")

	OrderedValues(4, 4)
	OrderedValues("", "ewewe")

	csInt := CustomSlice[int]{1, 2, 3}
	fmt.Println(csInt)

	csStg := CustomSlice[string]{"a", "b", "c"}
	fmt.Println(csStg)

	x, y := Point(4), Point(9)
	fmt.Println(MinNumber(x, y))

	fd := MyGenericStruct[MySecondData]{StrValue: "Test", Data: MySecondData{}}
	fd.Data.PrintTwo()
}

func Sum[N int | int64 | float64](v []N) N {
	var total N
	for _, value := range v {
		total += value
	}
	return total
}

type Number interface {
	int | int64 | float64
}

func Sum2[N Number](v []N) N {
	var total N
	for _, v := range v {
		total += v
	}
	return total
}

func anyType[N any](v1, v2 N) {
	fmt.Println(v1, v2)
}

func AnyTypeTwo[N1 any, N2 any](v1 N1, v2 N2) {
	fmt.Println(v1, v2)
}

func ComparateByType[N comparable](v1, v2 N) {
	fmt.Println(v1, v2)
	fmt.Println(v1 == v2)
}

func OrderedValues[N constraints.Ordered](v1, v2 N) {
	fmt.Println(v1, v2)
	fmt.Println(v1 == v2)
	fmt.Println(v1 < v2)
	fmt.Println(v1 > v2)

}

type CustomSlice[V int | string] []V

func MinNumber[T N1](x, y T) T {
	if x < y {
		return x
	}
	return y
}

type Point int

type N1 interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}

type (
	MyGenericStruct[D any] struct {
		StrValue string
		Data     D
	}

	MyFirstData struct {
	}
	MySecondData struct {
	}
)

func (d MyFirstData) PrintOne() {
	fmt.Println("Print First")
}

func (d MySecondData) PrintTwo() {
	fmt.Println("Print Second")
}
