package main

import (
	"fmt"
	"strings"
	"sync"
)

type Emit struct {
	word  string
	count int
}
type FreqMap map[string]int

func mapper(id int, sentenceCh <-chan string, emitCh chan<- Emit, wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Printf("Mapper %d is terminating..\n", id)
	fmt.Printf("Mapper %d is starting...\n", id) // Fixed: Printf

	for sentence := range sentenceCh {
		fmt.Printf("Sentance: \"%s\",From Mapper: %d\n", sentence, id)
		fm := FreqMap{}
		words := strings.Split(sentence, " ")
		for _, word := range words {
			word = strings.TrimSpace(word)
			// Basic cleanup of remaining punctuation inside the line
			word = strings.Trim(word, `.,?!;()"`)
			if len(word) > 0 {
				fm[word]++
			}
		}

		for word, count := range fm {
			emitValue := Emit{word, count}
			fmt.Println("Emitting: ", emitValue, "from: Mapper", id)
			emitCh <- emitValue
		}
	}
}

func splitIntoSentences(text string) <-chan string {
	result := make(chan string)

	go func() {
		var sentence = []rune{}
		for _, el := range text {
			if strings.Contains(`.,?!;()"`, string(el)) {
				if len(sentence) > 0 {
					result <- string(sentence)
				}
				sentence = nil
			} else {
				sentence = append(sentence, el)
			}
		}
		if len(sentence) > 0 {
			result <- string(sentence)
		}
		close(result)
	}()
	return result // Fixed: Missing return statement
}

// Simple implementation of your reduce function
func reduce(emitCh <-chan Emit) <-chan FreqMap {
	out := make(chan FreqMap)
	go func() {
		globalFm := FreqMap{}
		for emit := range emitCh {
			fmt.Println("\tConsuming:", emit)
			globalFm[emit.word] += emit.count
		}
		out <- globalFm
	}()
	return out
}

func main() {
	text := `Here is a structured learning path for these topics arranged in ascending order, moving from fundamental Go mechanics to advanced architectural concurrency patterns.
1. Core Basics & Types
   - structs: Basic building blocks for data structures.
   - maps: Key-value store mechanics.
   - pointers: Memory addresses and value vs. pointer semantics.
2. Object-Oriented Patterns & Behaviors
   - methods: Adding behaviors to your types.
   - interfaces / interfaces-1 / interface-example: Defining behavior contracts.
   - implementing-interface: Concrete implementation of contracts.
   - inheritance / inheritance_2: Understanding struct embedding (Go's version of composition/inheritance).
3. Functional Concepts
   - higher-order-function: Passing functions as arguments or returning them.
   - closures: Functions binding to their surrounding lexical scope.
4. Advanced Language Features
   - errors: Idiomatic Go error handling and wrapping patterns.
   - generics: Writing type-independent, reusable code.
5. Introductory Concurrency
   - goroutine: Spinning up lightweight, concurrent execution threads.
   - mutexes: Data synchronization and preventing race conditions using locks.
6. Intermediate Concurrency & Messaging
   - channels / channels_deep: Synchronizing and passing data between goroutines.
   - selects: Handling multiplexed, non-blocking channel operations.
7. Advanced Concurrency Architectural Patterns
   - deep/a_1_workepool: Managing a bounded set of workers to handle incoming tasks.
   - deep/a_2_pipeline: Chaining multi-stage data processing streams.
   - deep/a_3_fan_in_out: Distributing work across multiple workers (fan-out) and multiplexing results back into a single stream (fan-in).
8. Web Foundations
   - simple-server: Putting everything together to handle HTTP requests over the network.`

	sentenceCh := splitIntoSentences(text)

	emitCh := make(chan Emit) // Unbufferred

	var wg sync.WaitGroup
	wg.Add(3)

	go mapper(1, sentenceCh, emitCh, &wg)
	go mapper(2, sentenceCh, emitCh, &wg)
	go mapper(3, sentenceCh, emitCh, &wg)

	freqMapFuture := reduce(emitCh)
	wg.Wait()
	close(emitCh)
	fmt.Printf("%v\n", <-freqMapFuture)
}
