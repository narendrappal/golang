package main

import (
	"errors"
	"fmt"
	"os"
)

const (
	InvalidLogin Status = iota + 1
	NotFound
)

func calculateRemainderAndMod(numerator, denominator int) (int, int, error) {
	if denominator == 0 {
		return 0, 0, errors.New("devide by 0")
	}
	return numerator / denominator, numerator % denominator, nil
}

type Student struct {
	ID   int
	Name string
}

func (s Student) Error() string {
	return fmt.Sprintf("Error due to negative id: %v\n", s.ID)
}

type Status int
type StatusErr struct {
	Status  Status
	Message string
}

func (statusErr StatusErr) Error() string {
	return statusErr.Message
}

func main() {
	numerator := 30
	denominator := 10
	remainder, mod, err := calculateRemainderAndMod(numerator, denominator)
	if err != nil {
		panic(err)
	}
	println(remainder, mod)
	// panic("test")

	student := Student{ID: 10, Name: "Test"}
	validate(student)

	data, err := LoginAndGetData("admin", "admin")
	if err != nil {
		// if statusErr, ok := err.(StatusErr); ok {
		// 	switch statusErr.Status {
		// 	case InvalidLogin:
		// 		fmt.Println("Invalid login")
		// 	case NotFound:
		// 		fmt.Println("file not found")
		// 	}
		// }
		fmt.Println(err)
	} else {
		fmt.Println(string(data))
	}

}

func LoginAndGetData(uid, pwd string) ([]byte, error) {
	token, err := login(uid, pwd)
	if err != nil {
		return nil, StatusErr{
			Status:  InvalidLogin,
			Message: fmt.Sprintf("Wrong creds for user: %v & password: %v\n", uid, pwd),
		}
	}
	file := "secrets.txt"
	data, err := getData(token, file)
	if err != nil {
		return nil, StatusErr{
			Status:  NotFound,
			Message: fmt.Sprintf("File not found %v\n", file),
		}
	}
	return data, nil
}
func login(uid, pwd string) (string, error) {
	if uid == "admin" && pwd == "admin" {
		return "user:admin", nil
	}
	return "", errors.New("Bad user")
}
func getData(token, file string) ([]byte, error) {
	if token == "user:admin" {
		switch file {
		case "secrets.txt":
			return []byte("admins secrets"), nil
		case "payroll.csv":
			return []byte("paisa bolta hai"), nil
		}
		return nil, os.ErrNotExist
	}
	return nil, errors.New("Invalid token")
}
func validate(student Student) {
	if student.ID < 0 {
		panic(student)
	}
}
