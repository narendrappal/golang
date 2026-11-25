package main

import (
	"fmt"
	"reflect"
	"runtime"
)

func main() {
	//  Sample
	// fmt.Print("Golang \n")
	currentValue := runtime.GOMAXPROCS(0)
	fmt.Println("current value:", currentValue)
	// fmt.Println("max core: ", runtime.NumCPU())
	// // Update the core to 4
	// fmt.Println("Set core: ", runtime.GOMAXPROCS(4))
	// // Now get the core
	// fmt.Println("Get core:", runtime.GOMAXPROCS(0))
	// // But you can still find the max core
	// fmt.Println("max core: ", runtime.NumCPU())

	// Variable declaration

	// some, more, enabled := 20, "more", true
	// fmt.Println(some)
	// fmt.Printf("Type of some: %T\n", some)
	// fmt.Printf("Type of more: %T\n", more)
	// fmt.Printf("Type of enabled: %T\n", enabled)

	// function declaration
	// someFunc(50)
	// fmt.Println(add(10, 30))
	// fmt.Println(addWithType(10, 30))
	// var myFunc func()

	// fmt.Printf("func value= %v\n", myFunc)
	// fmt.Printf("type func value= %T\n", myFunc)

	// variable conversion
	// myFloat := 10.55
	// // convert to int
	// fmt.Printf("Type of myFloat is %v changed to %T and the value is %v\n", myFloat, int32(myFloat), int32(myFloat))
	// // convert to string
	// fmt.Printf("Type of myFloat is %v change to %T and value is %v\n", myFloat, fmt.Sprint(myFloat), fmt.Sprint(myFloat))

	// Custom type declaration
	// type myInt int
	// var test myInt
	// test = 10
	// fmt.Printf("Type of test is %T and the value is %v\n", test, test)
	// fmt.Printf("Type of test is %T and then changed to %T  and value is %v \n", test, float32(test), test)

	// controls
	// for loop
	// for i := 0; i < 10; i++ {
	// 	fmt.Printf("Value of i is %v\n", i)
	// }
	// optimized for
	// for i := range 5 {
	// 	fmt.Printf("Value of i is %v\n", i)
	// }

	// Can we have i staring from other value apart from 0 in range: NO
	// we have to tweek
	// for i := range 6 {
	// 	currentNum := i + 5
	// 	fmt.Printf("Value of i is %v\n", currentNum)

	// }

	// switch case
	// var myBool bool
	// myBool = true
	// switch myBool {
	// case true:
	// 	fmt.Println("myBool is true")
	// case false:
	// 	fmt.Println("myBool is false")
	// }

	// name := "a"
	// switch name {
	// case "Narendra":
	// 	fmt.Println("match")
	// case "happy":
	// 	fmt.Println("not match")
	// default:
	// 	fmt.Println("kuch b")
	// }

	// Array
	// var arr [5]int
	// arr[0] = 5
	// arr[3] = 10
	// printArray(arr)

	// iterate over array
	// for i := 0; i < len(arr); i++ {
	// 	fmt.Println("Index: ", i, "Element: ", arr[i])
	// }

	// optimized iterator
	// for index, element := range arr {
	// 	fmt.Println("Index: ", index, "Element: ", element)
	// 	arr[index] = 10
	// }
	// printArray(arr)

	// Slices
	// var slice []int
	// slice := []int{1, 2, 3, 4, 5}
	// printArraySlice(slice)
	// slice = append(slice, 10)
	// printArraySlice(slice)
	// slice[8] = 25
	// printArraySlice(slice)

	// Slices with make

	slice := make([]int, 10, 15)
	// This append will append from the 11th position to the slice. Hence length and
	// capacity will change.

	slice = append(slice, 1, 1, 1, 3, 5, 6, 7, 8, 9)
	printArraySlice(slice)
	// to give values to slice from 1st to 10 position
	slice = append(slice[:10], 1, 1, 1, 3, 5, 6, 7, 8, 9)
	for index := range slice {
		slice[index] = index + 1 // Updated the value of slice
		fmt.Println("Index: ", index, "Element: ", slice[index])
	}

}
func printArray(arr [5]int) {
	// fmt.Print(arr)
	fmt.Printf("Type is %T and value is %v, Length: %v and Capacity: %v\n ", arr, arr, len(arr), cap(arr))
}

func printArraySlice(arr []int) {
	fmt.Printf("Type is %T and value is %v, Length: %v and Capacity: %v\n ", arr, arr, len(arr), cap(arr))
}

func someFunc(some int) {
	fmt.Println("some function value ", some)
}

func add(num1 int, num2 int) int {
	return num1 + num2
}

func addWithType(num1 int, num2 int) (int, string) {
	result := num1 + num2
	return num1 + num2, reflect.TypeOf(result).String()
}
