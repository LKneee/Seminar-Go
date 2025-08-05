package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n Menu: ")
		fmt.Println("1. Functions / Structs")
		fmt.Println("2. Lambda Expression")
		fmt.Println("3. Fold Expression")
		fmt.Println("4. Concurrency ")
		fmt.Println("5. Mutex / RW Lock")
		fmt.Println("6. Channels")
		fmt.Println("7. Reflection")
		fmt.Println("8. Error Handling")
		fmt.Println("0. Exit")
		fmt.Print("Choose a number: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		choice, err := strconv.Atoi(input)

		if err != nil {
			fmt.Println(" Please enter a valid number")
			continue
		}

		switch choice {
		case 1:
			Functions()
		case 2:
			Lambda()
		case 3:
			DemoFold()
		case 4:
			DemoConcurrency()
		case 5:
			MutexRW()
		case 6:
			Channels()
		case 7:
			Reflection()
		case 8:
			ErrorHandle()
		case 0:
			fmt.Println("Goodbye")
			return
		default:
			fmt.Println("Invalid selection")
		}
	}
}
