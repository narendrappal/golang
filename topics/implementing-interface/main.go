package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Stringer, Marshaller, Unmarshaller, io.Writer, io.Reader

type Employee struct {
	ID   int
	Name string
}

type Student struct {
	RollNo int    `json:"roll_no"`
	Name   string `json:"name"`
}

func (student *Student) Write(p []byte) (n int, err error) {

	// Go has a built-in compiler shortcut: when you append to a
	// []byte, adding ... to a string tells
	// Go to treat that string as a collection of individual bytes.
	// This appends the data efficiently without requiring a manual type conversion like []byte("custom")
	// p = append(p, "custom write"...)
	// return len(p), nil

	sourceData := []byte("custom write")
	// Copy sourceData into the pre-allocated slice p
	n = copy(p, sourceData)
	return n, nil
}

func (student *Student) Read(p []byte) (n int, err error) {
	upperStr := strings.ToUpper(string(p))
	n = copy(p, upperStr)
	return n, nil
}

func (employee Employee) String() string {
	return fmt.Sprintf("ID: %d, Name: %s", employee.ID, employee.Name)
}

func (student Student) MarshalJSON() ([]byte, error) {
	fmt.Println("MarshalJSON: start")
	// Sprintf wraps the text in actual JSON quotes: "Employee name is [Name]"
	fmt.Println(student.Name)
	jsonString := fmt.Sprintf("\"Student Name Is %s\"", student.Name)
	fmt.Printf("%q\n", jsonString)
	fmt.Println("MarshalJSON: end")
	return []byte(jsonString), nil
}

func (student *Student) UnmarshalJSON(data []byte) error {
	fmt.Println("Unmarshal: Start")
	fmt.Println(string(data))
	student.Name = strings.ToLower(string(data))
	fmt.Println("Unmarshal: End")
	return nil
}
func main() {
	employee := Employee{
		ID:   23,
		Name: "Test",
	}
	fmt.Println(employee)

	data, _ := json.Marshal(employee)
	fmt.Println(data)
	// // Output
	// // [123 34 73 68 34 58 50 51 44 34 78 97 109 101 34 58 34 84 101 115 116 34 125]
	fmt.Println(string(data))
	// Output
	// {"ID":23,"Name":"Test"}
	// Now lets implement Marshaler interface

	// Struct tags
	// comment the MarshalJSON() function and use struct tags
	// the Go provide easy way to marshal json using struct tags
	// Check Student struct
	student := Student{
		RollNo: 22,
		Name:   "TestStudent",
	}

	// fmt.Println("main start")
	studentData, _ := json.Marshal(student)
	fmt.Println(string(studentData))
	// fmt.Println("main end")
	// // Output
	// // {"roll_no":22,"name":"TestStudent"}
	// // mappedData := make(map[string]interface{})
	json.Unmarshal(studentData, &student)
	fmt.Println(student)

	// Initialize a student pointer
	st := &Student{RollNo: 1, Name: "Alex"}
	// --- DEMONSTRATING WRITE ---
	// 1. Allocate a byte slice with enough capacity to hold the written data
	writeBuffer := make([]byte, 20)

	// 2. Call Write. It fills 'writeBuffer' with "custom write"
	bytesWritten, _ := st.Write(writeBuffer)

	// 3. Trim the slice to only see what was written
	resultBytes := writeBuffer[:bytesWritten]
	fmt.Printf("After Write: %s (Bytes: %d)\n", string(resultBytes), bytesWritten)

	// --- DEMONSTRATING READ ---
	// 1. Prepare a byte slice with lowercase data
	readBuffer := []byte("hello go world")

	// 2. Call Read. It mutates the data inside 'readBuffer' to uppercase
	bytesRead, _ := st.Read(readBuffer)

	// 3. Print the mutated buffer
	fmt.Printf("After Read:  %s (Bytes: %d)\n", string(readBuffer[:bytesRead]), bytesRead)

	fmt.Fprint(st, st.Name)
	fmt.Println(st.RollNo)
	fmt.Println(st.Name)
}
