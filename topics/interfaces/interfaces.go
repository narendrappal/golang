package main

import (
	"fmt"
	"math"
)

type Abser interface {
	Abs() float64
}

type MyFloat float64
type Vertex struct {
	X, Y float64
}

func (f MyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

func (v *Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)

}
func mains() {
	var a Abser
	// Here the -math.Sqrt2 value is of type float64 and
	// this line does the type conversion from float64 to MyFloat
	// Not calling the interface
	f := MyFloat(-math.Sqrt2) // input -ve and return positive 1.41421
	v := Vertex{3, 4}
	a = f // a MyFloat implements Abser

	fmt.Println(a.Abs())
	// Output
	// 1.414..
	a = &v // a *Vertex implements Abser
	// Output
	// 5
	// The below assignment wont work because *Vertex pointer implements Abs()
	// Not Vertex
	// a = v
	fmt.Println(a.Abs())
}
