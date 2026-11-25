package main

import "fmt"

func getAddSubtract() (func(int, int) int, func(int, int) int) {
	add := func(x, y int) int {
		return x + y
	}
	sub := func(x, y int) int {
		return x - y
	}
	return add, sub
}

func print(x, y int, sum func(int, int) int, diff func(int, int) int) {
	fmt.Printf("Sum is %v\n", sum(x, y))
	fmt.Printf("Diff is %v\n", diff(x, y))
}

func main() {
	add, subs := getAddSubtract()
	print(10, 5, add, subs)
}
