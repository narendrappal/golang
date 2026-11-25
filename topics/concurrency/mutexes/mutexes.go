package main

import (
	"fmt"
	"strconv"
	"sync"
)

type Store struct {
	data   []int
	mutext sync.Mutex
}

var store Store

func (s *Store) Append(input ...int) {
	s.mutext.Lock()
	defer s.mutext.Unlock()
	s.data = append(s.data, input...)
}
func busyWork(iterCount int) {
	for i := range iterCount {
		for j := range iterCount {
			res := []byte(strconv.Itoa(i * j))
			store.Append(int(res[0]))
		}
	}
}

func getRandomCount() int {
	// _ = rand.Intn(100) + rand.Intn(10)
	return 10
}
func print(data string, index int, wg *sync.WaitGroup) {
	defer wg.Done()
	iterCount := getRandomCount()
	busyWork(iterCount)
	fmt.Printf("Index %d goroutine, data %s, iterCount is %d, store count %d\n", index, data, iterCount, len(store.data))
}
func mains() {
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go print("hi", i, &wg)
	}
	wg.Wait()
	fmt.Println("done")
}
