package main

import (
	"fmt"
	"sync"
	"time"
)

func myworker(workerid int, jobs <-chan int, result chan<- int) {
	for job := range jobs {
		time.Sleep(time.Microsecond * 500)
		fmt.Printf("worker id %d started job %d\n", workerid, job)
		result <- job * 2
		fmt.Printf("worker id %d ended job %d\n", workerid, job)
	}
}
func main() {
	mynumjobs := 10
	myjobs := make(chan int, mynumjobs)
	myresults := make(chan int, mynumjobs)
	myWorkers := 3
	var myWg sync.WaitGroup
	// Iterate through the worker and call the my worker for job execution
	for i := range myWorkers {
		myWg.Add(1)
		go func(workerId int) {
			defer myWg.Done()
			myworker(workerId, myjobs, myresults)
		}(i)
	}
	// Enque job
	for i := range mynumjobs {
		myjobs <- i
	}
	close(myjobs)

	// Add coordinator for closing the myresults channel

	go func() {
		myWg.Wait()
		close(myresults)
	}()

	for {
		res, open := <-myresults
		if !open {
			break
		}
		fmt.Println(res)
	}
}
