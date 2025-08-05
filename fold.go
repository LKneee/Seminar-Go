package main

import "fmt"

// Fold (reduce-like)

func Fold(nums []int, init int, f func(int, int) int) int {
	result := init
	for _, v := range nums {
		result = f(result, v)
	}
	return result
}

func DemoFold() {
	fmt.Println("Fold: ")
	nums := []int{1, 2, 3, 4, 5}
	sum := Fold(nums, 0, func(a, b int) int { return a + b })
	fmt.Println("Sum =", sum)
}
