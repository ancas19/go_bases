package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Id        uint64
	Email     string
	Firstname string
	Lastname  string
	Age       *float64
	Address   Address
}

type Address struct {
	Country string
	State   string
}

func main() {
	var myInt int64
	myInt = 5
	Examine(&myInt)
	fmt.Println()
	var age float64
	age = 6.3
	u := User{1, "pepepepp@gmai.com", "Juan Andrés", "Hincapie", &age, Address{
		Country: "Colombia",
		State:   "Antioquia",
	}}
	Examine(u)
}

func Examine(data interface{}) {

	if reflect.ValueOf(data).Kind() == reflect.Struct {
		v := reflect.ValueOf(data)
		fmt.Println("Number of fields ", v.NumField())
		for i := 0; i < v.NumField(); i++ {
			fmt.Printf("Field %d Type: %s values: %v\n", i, v.Field(i).Kind(), v.Field(i))
			switch v.Field(i).Kind() {
			case reflect.Uint, reflect.Int64:
				myVar := v.Field(i).Int()
				fmt.Printf("Field: %d, type: %T, value: %v\n", i, myVar, myVar)
			case reflect.String:
				myVar := v.Field(i).String()
				fmt.Printf("Field: %d, type: %T, value: %v\n", i, myVar, myVar)
			case reflect.Struct:
				if (v.Field(i).Type() == reflect.TypeOf(Address{})) {
					myVar := v.Field(i).Interface().(Address)
					fmt.Println(myVar.Country)
					fmt.Println(myVar.State)
					fmt.Printf("Field: %d, value: %v\n", i, myVar)
				} else {
					fmt.Println("Unsupported type ", v.Field(i).Type())
				}
			default:
				fmt.Println("Unsupported type ", v.Field(i).Type())
			}
		}
	} else {
		t := reflect.TypeOf(data)
		v := reflect.ValueOf(data)
		k := t.Kind()
		fmt.Println("Type: ", t)
		fmt.Println("Value: ", v)
		fmt.Println("Kind: ", k)
	}
}
