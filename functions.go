package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func (p Person) Greet() string {
	return "Hello, my name is " + p.Name
}

func Functions() {
	fmt.Println(" Functions / Structs ")
	p := Person{Name: "Khoi", Age: 21}
	fmt.Println(p.Greet())
}
