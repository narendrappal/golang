package main

import "fmt"

type Employee struct {
	ID   int
	Name string
}

type SName string

// func (e Employee) String() string {
// 	return fmt.Sprintf("Employee ID: %d and Employee Name: %q\n", e.ID, e.Name)
// }

// Stringer interface
func (e Employee) String() string {
	return fmt.Sprintf("Employee ID: %d and Employee Name: %q\n", e.ID, e.Name)
}

func PrintStruct(employee Employee) {
	fmt.Printf("Employee Id is %d and employee name is %q\n", employee.ID, employee.Name)
}

// Pointer Example
// As below function is not pointer, the employee.ID = 10 value will be local to the
// employee object of PrintStruct2 function. Outside this the value will remains the older
// one.

func PrintStruct2(employee Employee) {
	employee.ID = 10
	fmt.Printf("Employee Id is %d and employee name is %q\n", employee.ID, employee.Name)
}

func PrintStrucP(employee *Employee) {
	employee.ID = 10
	fmt.Printf("Employee Id is %d and employee name is %q\n", employee.ID, employee.Name)
}

type Student struct {
	RollNo int
	Name   SName
}

func (s Student) String() string {
	return fmt.Sprintf("Student name is %s and the roll number is %d", s.Name, s.RollNo)
}

func (s SName) String() string {
	return fmt.Sprintf("Name is %s", string(s))
}
