package main

import (
	"fmt"
	"reflect"
)

// Channels, Coroutine-like

func Channels() {
	fmt.Println(" Channels ")
	ch := make(chan string)

	go func() {
		ch <- "Message from goroutine"
	}()

	msg := <-ch
	fmt.Println("Received:", msg)
}

func Reflection() {
	fmt.Println(" Reflection ")
	var x float64 = 3.4
	v := reflect.ValueOf(x)
	fmt.Println("Type:", v.Type())
	fmt.Println("Kind:", v.Kind())
	fmt.Println("Value:", v.Float())
}
