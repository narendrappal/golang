package main

import (
	"fmt"
	"math"
	"sync"
	"time"
)

func mapper(prime int) <-chan float64 {
	ch := make(chan float64)

	go func() {
		defer close(ch)
		defer fmt.Println("Mapped: ", prime)
		duration := time.Duration(10-prime) * time.Second
		fmt.Println("Mapping..", prime, duration)
		time.Sleep(duration)
		ch <- math.Sqrt(float64(prime))
	}()
	return ch
}

func fanIn(inChs []<-chan float64) <-chan float64 {
	resultCh := make(chan float64)

	go func() {
		var wg sync.WaitGroup
		for _, inCh := range inChs {
			wg.Add(1)
			go func(mapCh <-chan float64) {
				defer wg.Done()
				for val := range mapCh {
					resultCh <- val
				}
			}(inCh)
		}
		wg.Wait()
		close(resultCh)
	}()
	return resultCh
}

func reduce(inChs []<-chan float64) <-chan float64 {
	resultCh := make(chan float64)

	go func() {
		defer fmt.Println("Terminating reducer...")
		var sum float64
		fannedInCh := fanIn(inChs)
		for val := range fannedInCh {
			sum += val
		}
		resultCh <- sum
	}()
	return resultCh
}
func main() {
	primes := []int{1, 2, 3, 5, 7}

	var mapperChs []<-chan float64
	for _, p := range primes {
		mapperChs = append(mapperChs, mapper(p)) // receive only channels
	}

	resultCh := reduce(mapperChs)
	fmt.Println("Result: ", <-resultCh)
}
