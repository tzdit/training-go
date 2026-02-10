package main

import "fmt"

type Counter struct {
	Value int
}

// Pointer receiver
func (c *Counter) Increment() {
	c.Value++
}

func main() {
	counter := Counter{Value: 0}
	counter.Increment()
	fmt.Println(counter.Value) // 1
}
