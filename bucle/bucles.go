package main

import (
	"fmt"
)

func bucles() {
	sum := 0

	for i := 0; i <= 9; i++ {
		sum++
	}

	fmt.Println(sum)

	for {
		if sum > 200 {
			break
		}
		sum++
	}
	fmt.Println(sum)

	arr := []int{1, 4, 5, 6, 7, 89}
	for _, v := range arr {
		fmt.Println("Value: ", v)
	}

	map2 := make(map[int]string)
	map2[1] = "2"
	map2[3] = "2"
	map2[4] = "2"

	for k, v := range map2 {
		fmt.Println("key: ", k, "value: ", v)
	}

	map3 := map[string][]int{
		"A": nil,
		"B": {1, 2, 4, 65},
		"C": {5, 789, 3},
	}

	for k, v := range map3 {
		fmt.Println("Key: ", k)
		for _, v1 := range v {
			fmt.Println("value:", v1)
		}
		fmt.Println()
	}
}
