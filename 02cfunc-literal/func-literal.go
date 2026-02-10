package main

import "fmt"

type Op func(lhs, rhs int) int

func computeTypedef(lhs, rhs int, op Op) int {
	fmt.Printf("Running a computation with %v & %v\n", lhs, rhs)
	return op(lhs, rhs)
}

func add(lhs, rhs int) int {
	return lhs + rhs
}

func compute(lhs, rhs int, op func(lhs, rhs int) int) int {
	fmt.Printf("Running a computation with %v & %v\n", lhs, rhs)
	return op(lhs, rhs)
}

func main() {
	fmt.Println("2 + 2 =", compute(2, 2, add))

	fmt.Println("10 - 2 =", compute(10, 2, func(lhs, rhs int) int {
		return lhs - rhs
	}))

	fmt.Println("10 - 2 =", computeTypedef(10, 2, func(lhs, rhs int) int {
		return lhs - rhs
	}))

	mul := func(lhs, rhs int) int {
		fmt.Printf("multiplying %v * %v = ", lhs, rhs)
		return lhs * rhs
	}
	//calling closure function without name
	mul(10, 10)

	//passing as mul argument
	fmt.Println(compute(3, 3, mul))
}
