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

// CHANGED: The mapper now creates, owns, and returns its own outbound channel
func mapper(id int, sentence string) <-chan Emit {
	outCh := make(chan Emit)

	go func() {
		defer close(outCh) // Ensure the channel closes when this worker completes

		fm := FreqMap{}
		words := strings.Split(sentence, " ")
		for _, word := range words {
			word = strings.TrimSpace(word)
			word = strings.Trim(word, `.,?!;()"`)
			if len(word) > 0 {
				fm[word]++
			}
		}

		for word, count := range fm {
			outCh <- Emit{word, count}
		}
	}()

	return outCh // Return immediately as a receive-only channel
}

func fanIn(channels []<-chan Emit) <-chan Emit {
	mergedOut := make(chan Emit)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan Emit) {
			defer wg.Done()
			for emit := range c {
				mergedOut <- emit
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(mergedOut)
	}()

	return mergedOut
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
	return result
}

func reduce(emitCh <-chan Emit) <-chan FreqMap {
	out := make(chan FreqMap)
	go func() {
		globalFm := FreqMap{}
		for emit := range emitCh {
			globalFm[emit.word] += emit.count
		}
		out <- globalFm
		close(out)
	}()
	return out
}

func main() {
	text := `Here is a structured learning path for these topics arranged in ascending order, moving from fundamental Go mechanics to advanced architectural concurrency patterns.
1. Core Basics & Types
   - structs: Basic building blocks for data structures.
   - maps: Key-value store mechanics.`

	sentenceCh := splitIntoSentences(text)

	var workerChans []<-chan Emit
	workerID := 1

	// FAN-OUT: Main triggers the mapper, which immediately returns its data stream
	for sentence := range sentenceCh {
		ch := mapper(workerID, sentence) // CHANGED: Channel is generated and returned here
		workerChans = append(workerChans, ch)
		workerID++
	}

	// FAN-IN: Merge the slice of channels
	mergedEmitCh := fanIn(workerChans)

	// REDUCE: Accumulate results
	freqMapFuture := reduce(mergedEmitCh)

	// Print final aggregated results
	fmt.Printf("%v\n", <-freqMapFuture)
}
