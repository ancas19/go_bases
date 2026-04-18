package main

import (
	"error/operator"
	"errors"
	"fmt"
)

func main() {
	var err error
	err = errors.New("my new error")
	fmt.Printf("%s\n", err)

	err2 := fmt.Errorf("This is a spcific error with forma, string %s, number %d", "Name", 23)
	fmt.Println(err2)
	defer func() {
		r := recover()
		if r != nil {
			fmt.Println(r)
		}
	}()
	x := 4.0
	y := 5.0
	z := x / y
	fmt.Printf("%f\n", z)

	result := operator.Div(3, 0)
	fmt.Println(result)

}
