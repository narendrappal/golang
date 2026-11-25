package main

import "fmt"

type C struct {
	Hello string
}

func (c C) SayHello() {
	fmt.Println(c.Hello)
}

type B struct {
	Hello string
}

func (b B) SayHello() {
	fmt.Println(b.Hello)
}

type A struct {
	Message string
	B
	C
}

func main() {
	a := A{Message: "A's field", B: B{Hello: "b's field"}, C: C{Hello: "c's field"}}
	fmt.Println(a)
	fmt.Println(a.B.Hello)
	fmt.Println(a.C.Hello)
	a.B.SayHello()
	a.C.SayHello()
	// Directly calling the field from a is not possible as Hello exists in Both B and C
	// and the compiler confuses which one to call
	// a.Hello
	// a.SayHello()

}
