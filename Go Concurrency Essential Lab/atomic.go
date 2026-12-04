package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func addAtomic(total *atomic.Int64, n int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < n; i++ {
		total.Add(1)
	}
}

func main() {
	const workers = 10
	const increments = 1000

	var total atomic.Int64
	var wg sync.WaitGroup

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go addAtomic(&total, increments, &wg)
	}

	wg.Wait()
	fmt.Println(total.Load())
}
