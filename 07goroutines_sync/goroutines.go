package main

import (
	"fmt"
	"sync"
)

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done() // signal completion

	fmt.Println("Worker", id, "started")
	fmt.Println("Worker", id, "finished")
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)         // tell main to wait for 1 goroutine
		go worker(i, &wg) // launch goroutine
	}

	wg.Wait() // wait until all goroutines call Done()
	fmt.Println("All workers completed")
}
