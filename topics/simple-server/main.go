package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Student struct {
	RollNo int    `json:"roll_no"`
	Name   string `json:"name"`
}

func (student Student) String() string {
	return fmt.Sprintf("Roll: %d, Name: %s", student.RollNo, student.Name)
}
func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf()
		fmt.Printf("Path requested: %s\n", r.URL.Path)
		data, err := json.Marshal(Student{RollNo: 10, Name: "Student1"})
		if err != nil {
			w.Write([]byte(err.Error()))
			return
		}

		size, err := w.Write(data)
		if err != nil {
			w.Write([]byte(err.Error()))
			return
		}
		fmt.Println("Size: ", size)
	})
	http.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hi")
	})
	port := ":5000"
	fmt.Println("Server on port " + port)
	http.ListenAndServe(port, nil)
}
