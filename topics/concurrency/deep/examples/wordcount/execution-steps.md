Step-by-Step Execution Flow
1. Initialization and Setup (main)
The raw string text is passed into splitIntoSentences(text).
An unbuffered channel emitCh is created to hold the intermediate Emit structs.
A sync.WaitGroup is initialized, and wg.Add(3) is called because you are launching 3 mappers.
2. The Sentence Splitter (Producer)
splitIntoSentences starts a background goroutine.
It iterates through the text character by character.
The Catch: Every time it hits a punctuation mark (like ., ,, ?, or -), it treats it as a sentence boundary. It pushes whatever it has accumulated into result (which is sentenceCh in main).
Because sentenceCh is an unbuffered channel, this goroutine blocks (pauses) after sending a sentence until one of the mappers reads it.
Once the text finishes, it closes result and terminates.
3. Concurrent Mapping (Workers)
Three mapper goroutines start running concurrently.
They all block on the for sentence := range sentenceCh loop, waiting for sentences to arrive.
When the splitter pushes a sentence, exactly one idle mapper grabs it.
Internal Processing:
The mapper splits the sentence by spaces (" ").
It cleans up remaining whitespace and edge punctuation.
It builds a local FreqMap for just that specific sentence.
Emitting: The mapper iterates through its local map and pushes Emit{word, count} into emitCh.
Because emitCh is unbuffered, the mapper blocks on every single write until the reducer reads it.
4. The Reduction (Consumer)
reduce(emitCh) runs a single background goroutine.
It loops over emitCh using for emit := range emitCh.
It continuously pulls Emit values and adds them to a centralized globalFm map.
Because map writes happen sequentially inside this single goroutine, no mutexes or locks are needed to prevent data races on the final map.
5. Teardown and Termination
When the splitter finishes the text, it closes sentenceCh.
The mappers see that sentenceCh is closed, break out of their loops, execute defer wg.Done(), and exit.
wg.Wait() in main unblocks once all 3 mappers have exited.
main then closes emitCh.
The reduce goroutine sees that emitCh is closed, exits its loop, sends the final globalFm into out (the freqMapFuture channel), and closes out.
main prints the final result fetched from <-freqMapFuture and the program exits cleanly.


