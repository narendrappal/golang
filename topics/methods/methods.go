package main

import "fmt"

type Employee struct {
	ID   int
	Name string
}

func (e Employee) GetDetail() string {
	return fmt.Sprintf("Employee ID: %d and Employee Name: %q\n", e.ID, e.Name)
}

type Vertex struct {
	X, Y float64
}

func Abs(v Vertex) float64 {
	return v.X*v.X + v.Y*v.Y
}

func Scale(v *Vertex, f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

type Movie struct {
	Name   string
	ID     int
	Screen string
}

func (movie *Movie) GetDetail() string {
	return fmt.Sprintf("Name of the movie is: %s and the playing on screen %s", movie.Name, movie.Screen)
}

func main() {
	// employee := Employee{
	// 	ID:   1,
	// 	Name: "Narendra",
	// }
	// fmt.Println(employee.GetDetail())

	v := Vertex{3, 4}
	fmt.Println(Abs(v))
	// Pointer argument in Scale
	Scale(&v, 10)
	fmt.Println(Abs(v))
	Scale(&v, -5)
	fmt.Println(Abs(v))
}
