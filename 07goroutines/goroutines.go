package main

import (
	"fmt"
	"time"
)

func sayHello(name string) {
	for i := 1; i <= 3; i++ {
		fmt.Println("Hello", name, i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	go sayHello("Alice") // goroutine
	go sayHello("Bob")   // goroutine

	time.Sleep(3 * time.Second) // keep main alive
	fmt.Println("Main finished")
}
