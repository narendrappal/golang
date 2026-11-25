package main

import "fmt"

type MySlice[T any] []T

func (ms MySlice[T]) First() T {
	return ms[0]
}

func main() {
	// Here we have done explicit type inference, because MySlice is user defined data type
	var ms MySlice[int]
	ms = []int{1, 2, 3}
	fmt.Println(ms.First())
	fmt.Println(MySlice[string]([]string{"a", "b", "c"}).First())
}
