package main

import "fmt"

// func main() {
// 	var pointer *int
// 	pointer = new(int)
// 	fmt.Printf("Value at addresss %p is %d\n", pointer, *pointer)
// 	fmt.Printf("The value of pointer is %v\n", pointer)
// 	fmt.Printf("The address of pointer is %p\n", pointer)
// 	fmt.Printf("The value pointed to by pointer is %v\n", *pointer)
// 	*pointer = 10
// 	fmt.Printf("The value pointed to by pointer is %v\n", *pointer)
// }

func main() {
	n := answer()
	a := n
	fmt.Println(a)
	fmt.Println(*n / 2)
}
func answer() *int {
	x := 42
	return &x
}
