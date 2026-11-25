package main

// This pattern means, multiple goroutine started and
//  each takes input from one goroutine passes output to the to other goroutine
// and continously it gets send to the final goroutine or main goroutine
// Kind of parellel process

func main() {
	data := []int{1, 2, 3, 4, 5}
	input := make(chan int)
	go func() {
		for _, d := range data {
			input <- d
		}
		close(input)
	}()

	doubleOutput := make(chan int)
	go func() {
		for d := range input {
			doubleOutput <- d * 2
		}
		close(doubleOutput)
	}()

	squareOutput := make(chan int)
	go func() {
		for d := range doubleOutput {
			squareOutput <- d * d
		}
		close(squareOutput)
	}()

	for d := range squareOutput {
		println(d)
	}
}
