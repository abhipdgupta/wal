package main

import (
	"fmt"
	"time"
	"wal/core"
)

func main() {
	w, err := core.NewWal()

	if err != nil {
		panic(err)
	}

	fmt.Println("Using core package:", w)

	c := time.Tick(1000 * time.Millisecond)
	for range c {
		w.GetBuffer().Write([]byte("Hello writing some data\n"))
	}

}
