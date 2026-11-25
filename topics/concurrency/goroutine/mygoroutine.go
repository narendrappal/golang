package main

import (
	"fmt"
	"sync"
)

func main() {
	var waitGroup sync.WaitGroup
	for i := range 5 {
		waitGroup.Add(1)
		go printData("message", i, &waitGroup)
	}
	waitGroup.Wait()
}

func printData(message string, counter int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Printing %s for counter %d\n", message, counter)
}
