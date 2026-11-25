package main

import "fmt"

func FirstInt(ints []int) int {
	return ints[0]
}

func FirstString(strs []string) string {
	return strs[0]
}

func FirstBool(bools []bool) bool {
	return bools[0]
}

func FirstFloat64(floats []float64) float64 {
	return floats[0]
}

func FirstByte(bytes []byte) byte {
	return bytes[0]
}
func main() {
	fmt.Println(FirstInt([]int{1, 2, 3}))
	fmt.Println(FirstString([]string{"a", "b", "c"}))
	fmt.Println(FirstBool([]bool{true, false}))
	fmt.Println(FirstFloat64([]float64{1.1, 2.2, 3.3}))
	fmt.Println(FirstByte([]byte{'A', 'b', 'c'}))
	// First[int] where [int] is infer type which is unnecessary here, but added because it matches exactly with
	// the signature of First function
	fmt.Println(First[int]([]int{1, 2, 3}))
	fmt.Println(First[string]([]string{"a", "b", "c"}))
	fmt.Println(First([]bool{true, false}))
	fmt.Println(First([]float64{1.1, 2.2, 3.3}))
	// for byte it will not work as generics supports only int, string, bool, float as per First function
	// fmt.Println(First([]byte{'A', 'b', 'c'}))
}

// Generics
func First[T int | string | bool | float64](ts []T) T {
	return ts[0]
}
