package function

import (
	"errors"
	"fmt"
)

type Operation int64

const (
	SUM Operation = iota
	SUB
	DIV
	MUL
)

func Add(x int64, y int64) int64 {
	return x + y
}

func RepeatString(repetition int, value string) {
	for i := 0; i < repetition; i++ {
		fmt.Print(value)
	}
}

func Calc(op Operation, x, y float64) (float64, error) {
	switch op {
	case SUM:
		return (x + y), nil
	case SUB:
		return (x - y), nil
	case MUL:
		return (x * y), nil
	case DIV:
		if y == 0 {
			return 0, errors.New("Y mustn'n be zero")
		}
		return (x / y), nil
	default:
		return 0, errors.New("You must select a valid Operation")

	}
}

func Split(v int64) (x, y int64) {
	x = v * 4 / 9
	y = v * 8 / 3
	return
}

func SumValues(values ...float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum
}

func MOperations(op Operation, values ...float64) (float64, error) {
	if len(values) == 0 {
		return 0, errors.New("There aren't values")
	}
	result := values[0]
	for _, v := range values[1:] {
		switch op {
		case SUM:
			result += v
		case SUB:
			result -= v
		case MUL:
			result *= v
		case DIV:
			if v == 0 {
				return 0, errors.New("Y mustn'n be zero")
			}
			result /= v
		default:
			return 0, errors.New("You must select a valid Operation")

		}
	}
	return result, nil

}
