// Dining Philosophers Template Code
// Author: Joseph Kehoe
// Created: 21/10/24
//GPL Licence
// Issues in the original template:
// 1. Readme
// 2. Full licence info.
// 3. Comments
// 4. It can Deadlock!
// Modified for Lab 5 on 4 December 2026: added a FIFO footman.

package main

import (
	"fmt"
	"sync"
	"time"
)

const philosopherCount = 5

type forkRequest struct {
	philosopher int
	ready       chan struct{}
}

type table struct {
	forks    [philosopherCount]chan struct{}
	requests chan forkRequest
}

func newTable() *table {
	t := &table{requests: make(chan forkRequest, philosopherCount)}
	for i := range t.forks {
		t.forks[i] = make(chan struct{}, 1)
	}
	return t
}

func rightFork(philosopher int) int {
	return (philosopher + 1) % philosopherCount
}

// Only the footman can take forks. It serves one request at a time in FIFO order.
func (t *table) serve() {
	for request := range t.requests {
		i := request.philosopher
		t.forks[i] <- struct{}{}
		t.forks[rightFork(i)] <- struct{}{}
		close(request.ready)
	}
}

func (t *table) getForks(philosopher int) {
	ready := make(chan struct{})
	t.requests <- forkRequest{philosopher: philosopher, ready: ready}
	<-ready
}

// Philosophers return forks directly, even if the footman is blocked taking one.
func (t *table) putForks(philosopher int) {
	<-t.forks[philosopher]
	<-t.forks[rightFork(philosopher)]
}

func think(philosopher, meal int) {
	fmt.Printf("Philosopher %d is thinking before meal %d.\n", philosopher, meal)
	time.Sleep(time.Duration((philosopher*3+meal)%philosopherCount) * 15 * time.Millisecond)
}

func eat(philosopher, meal int) {
	fmt.Printf("Philosopher %d started meal %d.\n", philosopher, meal)
	time.Sleep(45 * time.Millisecond)
	fmt.Printf("Philosopher %d finished meal %d.\n", philosopher, meal)
}

func doPhilStuff(philosopher, meals int, t *table, wg *sync.WaitGroup) {
	defer wg.Done()

	for meal := 1; meal <= meals; meal++ {
		think(philosopher, meal)
		t.getForks(philosopher)
		eat(philosopher, meal)
		t.putForks(philosopher)
	}
}

func main() {
	const mealsPerPhilosopher = 3

	t := newTable()
	footmanDone := make(chan struct{})
	go func() {
		defer close(footmanDone)
		t.serve()
	}()

	var wg sync.WaitGroup
	wg.Add(philosopherCount)
	for philosopher := 0; philosopher < philosopherCount; philosopher++ {
		go doPhilStuff(philosopher, mealsPerPhilosopher, t, &wg)
	}

	wg.Wait()
	close(t.requests)
	<-footmanDone
}
