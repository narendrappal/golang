package calculator

func add(val ...int) int {
	sum := 0
	for _, v := range val {
		sum += v
	}
	return sum
}
func Add(x, y int) int {
	return add(x, y)
}

func Mul(x, y int) int {
	return x * y
}
