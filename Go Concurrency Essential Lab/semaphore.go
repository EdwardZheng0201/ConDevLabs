package main

import (
	"fmt"
	"sync"
	"time"
)

type semaphore struct {
	slots chan struct{}
}

func newSemaphore(capacity int) *semaphore {
	return &semaphore{slots: make(chan struct{}, capacity)}
}

// A token occupies one slot. Sending blocks when every slot is taken.
func (s *semaphore) acquire() {
	s.slots <- struct{}{}
}

func (s *semaphore) release() {
	<-s.slots
}

func main() {
	const maxConcurrentTasks = 5
	const taskCount = 20

	sem := newSemaphore(maxConcurrentTasks)

	var wg sync.WaitGroup
	wg.Add(taskCount)

	for i := 0; i < taskCount; i++ {
		go func(task int) {
			defer wg.Done()

			sem.acquire()
			defer sem.release()

			fmt.Printf("Running task %d\n", task)
			time.Sleep(2 * time.Second)
		}(i)
	}

	wg.Wait()
}
