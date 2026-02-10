package main

import "fmt"

func work() {
	fmt.Println("Working...")
}

func main() {
	go work()
	fmt.Println("Main finished")
}
