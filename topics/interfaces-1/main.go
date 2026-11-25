package main

import "fmt"

type I interface {
	M() string
}
type T struct {
	S string
}

// Value receiver
func (t T) M() string {
	return t.S
}
func mains() {
	var i I = T{"hello"}
	fmt.Println(i.M())
	describe(i)
}

func describe(i I) {
	// i.M()
	fmt.Printf("(%v, %T)", i, i)
}
