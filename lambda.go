package main

import "fmt"

// Anonymous (lambda) function

func Lambda() {
	fmt.Println("Lambda Expression:")
	add := func(a, b int) int {
		return a + b
	}
	fmt.Println("3 + 5 =", add(3, 5))
}
