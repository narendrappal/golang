package main

import "fmt"

func main() {
	// var employee Employee
	employee := Employee{ID: 1, Name: "Narendra"}

	fmt.Println(employee)
	fmt.Println(&employee)

	// anonymous struct

	// e := struct {
	// 	ID   int
	// 	Name string
	// }{
	// 	Name: "Narendra",
	// 	ID:   1,
	// }
	// PrintStruct2(e)
	// fmt.Printf("Id: %d, Name: %q\n", e.ID, e.Name)

	// Pointer Example
	// As below function is not pointer, the employee.ID = 10 value will be local to the
	// employee object of PrintStruct2 function. Outside this the value will remains the older
	// one.
	e := Employee{
		Name: "Narendra",
		ID:   1,
	}
	// Below the PrintStructP asks for the pointer reference. So the value changed in
	// that function will change the value in the actual Employee, hence the new
	// value will be reflected to Employee
	PrintStrucP(&e)
	// This will be printing the ID 10 because the above function update the value of ID
	// at the pointer of employee object.
	fmt.Printf("Id: %d, Name: %q\n", e.ID, e.Name)

	// Pointer initialization

	type Sample struct {
		ID   int
		Name string
	}

	var sample *Sample
	// sample.ID = 1
	// sample.Name = "test"
	// This gives nil deference error
	// nil dereference in field selection, why? because if you create a pointer variable
	// you have to first get the memory for address of the pointer to proceed.
	// fmt.Printf("Sample: id %d", sample.ID)

	sample = new(Sample) // This is mandatory to avoid nil dereference error
	// sample = &Sample{} // This is also mandatory to avoid nil dereference error

	sample.ID = 1
	sample.Name = "test"
	fmt.Printf("ID: %d, Name: %q", sample.ID, sample.Name)
	fmt.Println()
	var student *Student
	student = &Student{}
	student.Name = "Narendra"
	student.RollNo = 23
	fmt.Println(student)
	fmt.Println(student.Name)
	fmt.Println(student.RollNo)
}
