package main

import (
	"fmt"
	"sync"
)

// Mutex & RWLock

var count = 0
var mu sync.Mutex

func increment(wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock()
	count++
	mu.Unlock()
}

func MutexRW() {
	fmt.Println(" Mutex Lock")
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go increment(&wg)
	}
	wg.Wait()
	fmt.Println("Count:", count)
}
