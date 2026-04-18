package main

import (
	"fmt"
	"interfaces/vehicles"
)

func main() {
	var car vehicles.Car
	car = vehicles.Car{
		Time: 160,
	}
	fmt.Println(car.Distance())

	vArray := []string{"CAR", "MOTORCYCLE", "TRUCK", "MOTORCYCLE", "TRUCK"}

	var d int64 = 400
	for _, v := range vArray {
		fmt.Println(v)
		vehicle, _ := vehicles.New(v, d)
		if vehicle != nil {
			fmt.Printf("%.2f\n", vehicle.Distance())
		}
	}
}
