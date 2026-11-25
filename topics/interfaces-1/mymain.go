package main

import "fmt"

type Interface interface {
	M() string
}

type Tstruct struct {
	message string
}

func (t *Tstruct) M() string {
	return t.message
}

func desc(i Interface) {
	fmt.Printf("%v %T", i, i)
}

func main() {
	var isample Interface
	msg := Tstruct{message: "Hello"}
	isample = &msg
	fmt.Println(isample.M())
	desc(isample)
}
