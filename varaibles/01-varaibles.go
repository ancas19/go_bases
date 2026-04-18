package main

import (
	"fmt"
	"strconv"
	"unsafe"
)

func main() {

	fmt.Println("Hello World!!\nMi primer código en go")

	fmt.Println()
	fmt.Println("==================VARIABLES==================")
	fmt.Println()

	// declaramos una varaible con var
	var myIntVar int
	myIntVar = 12
	fmt.Println("My varaible is: ", myIntVar)

	//Varaible Uint, solo números positivos
	var myUintVar uint
	myUintVar = 25
	fmt.Println("My uint varaible is ", myUintVar)

	var myStringVar string
	myStringVar = "My String varible"
	fmt.Println("My string variable is ", myStringVar)

	var myBoolVar bool
	myBoolVar = true
	fmt.Println("My bool varaible is ", myBoolVar)

	// Con un & al principio descubro la dirección de memoria de una variable
	fmt.Println("My varaible address is : ", &myStringVar)

	//go tomará el valor que asignamos como tipo de dato (al usar :=)
	myIntVar2 := 12
	fmt.Println("My varaible is: ", myIntVar2)

	myStringVar2 := "My String varaible with :="
	fmt.Println("My string vaaible is ", myStringVar2)

	myBoolVar2 := false
	fmt.Println("My bool varaible is: ", myBoolVar2)

	fmt.Println()
	fmt.Println("==================CONSTANTS==================")
	fmt.Println()

	// Las constante tamrán el valor asigando como tipo de dato
	const myFirstConst = "a123"
	fmt.Println("My constant is : ", myFirstConst)

	// Especificamos el tipo de dato de la constante
	const myConst int = 12
	fmt.Println("My const is ", myConst)

	const myStringConst string = "aaa"
	fmt.Println("My const is ", myStringConst)

	/*
		int8 8bits -128 to 127
		int16 16bits -2^15 to 2^15-1
		int32 32bits -2^31 to 2^31-1
		int64 64bits -2^63 to 2^63-1
		int Platform dependent Platform dependent
	*/

	fmt.Println()
	fmt.Println("=====================ESPACIOS DE MEMORIA======================")
	fmt.Println()

	//Impromir con formato Printf
	var my8BitsIntVar int8
	fmt.Printf("Int default value: %d\n ", my8BitsIntVar)
	fmt.Printf("type: %T, bytes: %d, bits: %d\n", my8BitsIntVar, unsafe.Sizeof(my8BitsIntVar), unsafe.Sizeof(my8BitsIntVar)*8)

	var my16BitsIntVar int16
	fmt.Printf("Int default value: %d\n ", my16BitsIntVar)
	fmt.Printf("type: %T, bytes: %d, bits: %d\n", my16BitsIntVar, unsafe.Sizeof(my16BitsIntVar), unsafe.Sizeof(my16BitsIntVar)*8)

	var my32BitsIntVar int32
	fmt.Printf("Int default value: %d\n ", my32BitsIntVar)
	fmt.Printf("type: %T, bytes: %d, bits: %d\n", my32BitsIntVar, unsafe.Sizeof(my32BitsIntVar), unsafe.Sizeof(my32BitsIntVar)*8)

	var my64BitsIntVar int64
	fmt.Printf("Int default value: %d\n ", my64BitsIntVar)
	fmt.Printf("type: %T, bytes: %d, bits: %d\n", my64BitsIntVar, unsafe.Sizeof(my64BitsIntVar), unsafe.Sizeof(my64BitsIntVar)*8)

	var my0IntVar int
	fmt.Printf("Int default value: %d\n ", my0IntVar)
	fmt.Printf("type: %T, bytes: %d, bits: %d\n", my0IntVar, unsafe.Sizeof(my0IntVar), unsafe.Sizeof(my0IntVar)*8)

	/*
		===============UINT===============
		uint8  8bits 0 hasta 255
		uint16  16bits 0 hasta 2^16-1
		uint32  32bits 0 hasta 2^32-1
		uint64  64bits 0 hasta 2^64-1
		uint  Platform depend

	*/
	fmt.Println()
	var my8BitsUintVar uint8
	fmt.Printf("Uint default value: %d\n", my8BitsUintVar)
	fmt.Printf("Type: %T, bytes: %d, bits: %d\n", my8BitsUintVar, unsafe.Sizeof(my8BitsUintVar), unsafe.Sizeof(my8BitsUintVar)*8)

	var my16BitsUintVar uint16
	fmt.Printf("Uint default value: %d\n", my16BitsUintVar)
	fmt.Printf("Type: %T, bytes: %d, bits: %d\n", my16BitsUintVar, unsafe.Sizeof(my16BitsUintVar), unsafe.Sizeof(my16BitsUintVar)*8)

	var my32BitsUintVar uint32
	fmt.Printf("Uint default value: %d\n", my32BitsUintVar)
	fmt.Printf("Type: %T, bytes: %d, bits: %d\n", my32BitsUintVar, unsafe.Sizeof(my32BitsUintVar), unsafe.Sizeof(my32BitsUintVar)*8)

	var my64BitsUintVar uint64
	fmt.Printf("Uint default value: %d\n", my64BitsUintVar)
	fmt.Printf("Type: %T, bytes: %d, bits: %d\n", my64BitsUintVar, unsafe.Sizeof(my64BitsUintVar), unsafe.Sizeof(my64BitsUintVar)*8)

	fmt.Println("==========================FLOATS=====================")

	var my32BitsFloatVar float32
	fmt.Printf("Uint default value: %f\n", my32BitsFloatVar)
	fmt.Printf("Type: %T, bytes: %d, bits: %d\n", my32BitsFloatVar, unsafe.Sizeof(my32BitsFloatVar), unsafe.Sizeof(my32BitsFloatVar)*8)

	var my64BitsFloatVar float64
	fmt.Printf("Uint default value: %f\n", my64BitsFloatVar)
	fmt.Printf("Type: %T, bytes: %d, bits: %d\n", my64BitsFloatVar, unsafe.Sizeof(my64BitsFloatVar), unsafe.Sizeof(my64BitsFloatVar)*8)

	fmt.Println("=============================STRINGS=========================")

	var myStringVar3 string
	fmt.Printf("String default value %s", myStringVar3)

	myStringVar5 := `My string varaible in golang
	with multiple
	lines`
	fmt.Printf("The varaible value is : %s\n", myStringVar5)

	fmt.Println("=============================CONVERSIONES=================")

	{
		percentage := 33.11
		fmt.Printf("type: %T, value: %.2f\n", percentage, percentage)
		floatStrVar := fmt.Sprintf("%f", percentage)
		fmt.Printf("type: %T, value: %s\n", floatStrVar, floatStrVar)

		value := 34
		fmt.Printf("type: %T, value: %d\n", value, value)
		floatStrVar = fmt.Sprintf("%d", value)
		fmt.Printf("type: %T, value: %s\n", floatStrVar, floatStrVar)

		fmt.Println("Pasar de String a Entero")

		intVal1, err := strconv.ParseInt("1222", 0, 64)
		fmt.Println(err)
		fmt.Printf("Type: %T, value: %d\n", intVal1, intVal1)

		intVal2, err := strconv.ParseInt("123aaa", 0, 64)
		fmt.Println(err)
		fmt.Printf("Type: %T, value: %d\n", intVal2, intVal2)

		floatVar1, _ := strconv.ParseFloat("-11.2", 64)
		fmt.Printf("Type: %T, value: %f\n", floatVar1, floatVar1)

	}

}
