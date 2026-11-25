package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string
}
type Address struct {
	City    string
	Country string
}

// type Employee struct {
// 	ID      int
// 	Person  Person
// 	Address Address
// }

type Employee struct {
	ID int
	Person
	Address
}

func (person Person) SayHello() {
	println("Hello", person.Name)
}
func (address Address) Describe() {
	fmt.Printf("I live in %v city and %v country\n", address.City, address.Country)
}

func main() {
	e := Employee{ID: 1, Person: Person{Name: "test"}, Address: Address{City: "Bangalore", Country: "India"}}
	fmt.Println(e)
	e.Person.SayHello()
	e.Address.Describe()

	data, err := json.Marshal(e)
	if err != nil {
		panic(err)
	}
	fmt.Println("JSON form: " + string(data))
	// Output
	// JSON form: {"ID":1,"Person":{"Name":"test"},"Address":{"City":"Bangalore","Country":"India"}}
	// Now to fix this multilevel object creation, there will difficulty to handle
	// Go supports embedding
	// lets change the Employee struct
	// Remove Person Person, write directly Person only
	// Output
	// JSON form: {"ID":1,"Name":"test","City":"Bangalore","Country":"India"}
	// Compare this with line 47 output before embedding. This is more readable
	// Now the nesting is gone
	// So now the embedding is gone, can we directly access the fields and functions with the Employee variable.
	fmt.Println("Address: " + e.City + " " + e.Country)
	// Output:
	// Address: Bangalore India
	// Now lets check can we access the function also
	e.SayHello()
	e.Describe()
	// Output:
	// Hello test
	// I live in Bangalore city and India country
	// Which means the e variable takes care of the which objects which function needs to be
	// invoked internally

	// Now check unmarshal
	data = []byte(`{"ID":1,"Name":"test","City":"Bangalore","Country":"India"}`)
	//{"ID":1,"Name":"test","City":"Bangalore","Country":"India"}
	var employee Employee
	err = json.Unmarshal(data, &employee)
	fmt.Printf("%+v\n", employee)
	var person Person
	json.Unmarshal(data, &person)
	fmt.Println(person)
	var address Address
	json.Unmarshal(data, &address)
	fmt.Println(address)

	data = []byte(`{"ID":1,"Person":{"Name":"test"},"Address":{"City":"Bangalore","Country":"India"}}`)
	err = json.Unmarshal(data, &employee)
	json.Unmarshal(data, &person)
	fmt.Printf("%+v\n", employee)
	json.Unmarshal(data, &person)
	fmt.Println(person)
	json.Unmarshal(data, &address)
	fmt.Println(address)
}
