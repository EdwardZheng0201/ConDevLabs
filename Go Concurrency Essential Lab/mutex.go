package main

import (
	"fmt"
	"sync"
)

func addWithMutex(total *int64, lock *sync.Mutex, n int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < n; i++ {
		lock.Lock()
		*total += 1
		lock.Unlock()
	}
}

func main() {
	const workers = 10
	const increments = 1000

	var total int64
	var lock sync.Mutex
	var wg sync.WaitGroup

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go addWithMutex(&total, &lock, increments, &wg)
	}

	wg.Wait()
	fmt.Println(total)
}
