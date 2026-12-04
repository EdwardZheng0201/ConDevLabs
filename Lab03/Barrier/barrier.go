//Barrier.go Template Code
//Copyright (C) 2024 Dr. Joseph Kehoe

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

//--------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by:
// Issues:
// Original template issue: the barrier was not implemented.
//--------------------------------------------

package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

// A barrier waits for one group of goroutines to arrive.
type barrier struct {
	total   int64
	arrived int64
	mu      sync.Mutex
	gate    *semaphore.Weighted
}

func newBarrier(total int64) *barrier {
	if total < 1 {
		panic("barrier needs at least one goroutine")
	}

	gate := semaphore.NewWeighted(total)
	// Take all permits so the gate starts closed.
	if err := gate.Acquire(context.Background(), total); err != nil {
		panic(err)
	}
	return &barrier{total: total, gate: gate}
}

func (b *barrier) wait() {
	b.mu.Lock()
	b.arrived++
	lastToArrive := b.arrived == b.total
	b.mu.Unlock()

	if lastToArrive {
		// Everyone has reached the barrier. Give each goroutine one permit.
		b.gate.Release(b.total)
	}

	// Wait outside the mutex so other goroutines can update the count.
	if err := b.gate.Acquire(context.Background(), 1); err != nil {
		panic(err)
	}
}

func doStuff(goNum int, gate *barrier, wg *sync.WaitGroup) {
	defer wg.Done()

	// Stagger the work so the goroutines reach the barrier at different times.
	time.Sleep(time.Duration(goNum+1) * 50 * time.Millisecond)
	fmt.Println("Part A", goNum)

	gate.wait()

	fmt.Println("Part B", goNum)
}

func main() {
	const totalRoutines = 10
	gate := newBarrier(totalRoutines)

	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	for i := 0; i < totalRoutines; i++ {
		go doStuff(i, gate, &wg)
	}

	wg.Wait()
}
