package main

import "fmt"

func ConcatStr(m map[string]string) string {
	var s string
	for _, v := range m {
		s += v
	}
	return s
}

func ContacInt(m map[string]int) int {
	var s int
	for _, v := range m {
		s += v
	}
	return s
}

type MyConstraint interface {
	int | string
}

func Contac[K comparable, T MyConstraint](t map[K]T) T {
	var s T
	for _, v := range t {
		s += v
	}
	return s

}

func main() {
	// Not possible because cannot use type MyConstraint outside type constraint
	// var i MyConstraint = 1
	fmt.Println(ConcatStr(map[string]string{"1": "1", "2": "2", "3": "3"}))
	fmt.Println(ContacInt(map[string]int{"1": 1, "2": 2, "3": 3}))
	fmt.Println(Contac(map[string]string{"1": "1", "2": "2", "3": "3"}))
	fmt.Println(Contac(map[string]int{"1": 1, "2": 2, "3": 3}))
}
