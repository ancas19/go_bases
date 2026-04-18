package main

import "fmt"

type MyStruct struct {
	Id   int64
	Name string
}

func main() {
	var i int64
	var iP *int64
	i = 34
	iP = &i
	fmt.Println(i)
	fmt.Println(&i)
	fmt.Println(iP)
	fmt.Println(*iP)
	fmt.Println(&iP)
	fmt.Println("=========================")
	*iP = 23
	fmt.Println(i)
	fmt.Println(&i)
	fmt.Println(iP)
	fmt.Println(*iP)
	fmt.Println(&iP)
	fmt.Println("=========================")
	increment(i)
	fmt.Println(i)
	incrementP(iP)
	fmt.Println(*iP)

	var mySlice []int64
	mySlice = append(mySlice, 3, 4, 56, 7)
	fmt.Printf("addrs: %p, values %v\n", mySlice, mySlice)
	fmt.Printf("addrs1 : %p, addrs2 %p, addrs3 : %p\n", &mySlice[0], &mySlice[1], &mySlice[2])
	updateSlice(mySlice)
	fmt.Println(mySlice)
	fmt.Println()

	myStruct := &MyStruct{Id: 1234, Name: "Test"}
	fmt.Printf("addrs: %p\n", &myStruct)
	UpdateStruct(myStruct)
	fmt.Println(myStruct)
}

func increment(val int64) {
	fmt.Println(&val)
	val++
}

func incrementP(val *int64) {
	fmt.Println(val)
	*val++
}

func updateSlice(v []int64) {
	fmt.Printf("addrs: %p\n", v)
	fmt.Printf("addrs 1: %p, addrs 2: %p, addrs 3: %p\n", &v[0], &v[1], &v[2])
	v[0] = 1000
}

func UpdateStruct(v *MyStruct) {
	fmt.Printf("addrs in function: %p\n", v)
	v.Id = 64
	v.Name = "Namesdsd"
}
