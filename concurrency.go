package main

import (
	"fmt"
	"time"
)

// Concurrency with Goroutines

func worker(name string) {
	for i := 0; i < 3; i++ {
		fmt.Printf("[%s] Working %d\n", name, i)
		time.Sleep(300 * time.Millisecond)
	}
}

func DemoConcurrency() {
	fmt.Println("Concurrency")
	go worker("Goroutine-1")
	go worker("Goroutine-2")

	time.Sleep(1 * time.Second)
}
