package main

import "fmt"

func work(done chan bool) {
	fmt.Println("Working...")
	done <- true // signal: work finished
}

func main() {
	done := make(chan bool)

	go work(done)

	<-done // wait for signal
	fmt.Println("Main finished")
}
