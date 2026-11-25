package main

func f() func(a int) int {
	i := 0
	return func(a int) int {
		i += 10
		return i + a
	}
}

func main() {
	a := f()
	b := f()
	println(a(1))
	println(b(1))
	println(a(1))
	println(b(10))
	println(a(1))
}
