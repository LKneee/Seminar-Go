package main

import (
	"errors"
	"fmt"
)

// Error Handling

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by 0")
	}
	return a / b, nil
}

func ErrorHandle() {
	fmt.Println(" Error Handling ")
	res, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", res)
	}
}
