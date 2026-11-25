package main

import (
	"fmt"
	"os"
)

type Writer interface {
	Write(p []byte) (n int, err error)
}

type MyWriter[T any] interface {
	Write(p []T) (n int, err error)
}

func main() {
	var w Writer
	w = os.Stdout
	fmt.Fprintf(w, "hello, writer\n")

	var mw MyWriter[byte]
	mw = os.Stdout
	fmt.Fprintf(mw, "hello, new writer\n")
}
