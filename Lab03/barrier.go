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
// The barrier is not implemented!
//--------------------------------------------

package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

var counter int        //// all taken from *Go Concurrency Essential Lab*
var theLock sync.Mutex //// *Global variables shared between functions --A BAD IDEA*

var ctx = context.TODO()
var sem = semaphore.NewWeighted(10)

// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, wg *sync.WaitGroup) bool {
	time.Sleep(time.Second)
	fmt.Println("Part A", goNum)
	//we wait here until everyone has completed part A

	// count how many goroutines have finished part A
	theLock.Lock()
	counter++

	// last goroutine opens barrier
	if counter == 10 {
		sem.Release(10)
	}
	theLock.Unlock()

	// Wait until all completed
	sem.Acquire(ctx, 1)

	fmt.Println("PartB", goNum)
	wg.Done()
	return true
}

func main() {
	totalRoutines := 10
	var wg sync.WaitGroup

	// Close the barrier at the start
	sem.Acquire(ctx, 10)

	wg.Add(totalRoutines)

	////we will remove some of these
	//ctx := context.TODO()
	//var theLock sync.Mutex
	//sem := semaphore.NewWeighted(int64(totalRoutines))
	//theLock.Lock()
	//sem.Acquire(ctx, 1)
	for i := range totalRoutines {
		go doStuff(i, &wg)
	}
	//sem.Release(1)
	//theLock.Unlock()

	wg.Wait() //wait for everyone to finish before exiting
}
