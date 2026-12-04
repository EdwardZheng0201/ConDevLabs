package main

import (
	"fmt"
	"sync"
)

func main() {
	ready := make(chan struct{})

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		fmt.Println("StuffOne - Part A")
		// The send waits until the other goroutine reaches its receive.
		ready <- struct{}{}
		fmt.Println("StuffOne - Part B")
	}()

	go func() {
		defer wg.Done()

		fmt.Println("StuffTwo - Part A")
		<-ready
		fmt.Println("StuffTwo - Part B")
	}()

	wg.Wait()
}
