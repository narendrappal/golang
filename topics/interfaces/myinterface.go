package main

import (
	"fmt"
	"math"
)

type AbsFinder interface {
	FindAbs() float64
}

type MyFloater float64

type Vertices struct {
	X, Y float64
}

func (m MyFloater) FindAbs() float64 {
	if m < 0 {
		return float64(-m)
	}
	return float64(m)
}

func (v *Vertices) FindAbs() float64 {
	return float64(v.X*v.X + v.Y*v.Y)
}
func main() {
	var a AbsFinder
	f := MyFloater(-math.Sqrt2)
	a = f
	fmt.Printf("Abs of float is %f", a.FindAbs())
	println()
	v := Vertices{X: 1.2, Y: 2.2}
	a = &v
	fmt.Printf("Abs of float is %f", a.FindAbs())
}
