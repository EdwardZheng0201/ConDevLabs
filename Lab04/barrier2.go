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
// Lab 4 changes (4 December 2026): atomic counting and two channel gates.
// Original template description:
// A simple barrier implemented using mutex and unbuffered channel
// Original template issues:
// None I hope
//1. Change mutex to atomic variable
//2. Make it a reusable barrier
//--------------------------------------------

package main

import (
	"fmt"
	"sync"
	"time"
)

func doStuff(id, rounds int, gate *barrier, wg *sync.WaitGroup) {
	defer wg.Done()

	for round := 1; round <= rounds; round++ {
		// Vary the delay so workers arrive at different times in each round.
		time.Sleep(time.Duration((id+round)%5) * 5 * time.Millisecond)
		fmt.Printf("Round %d: Part A, goroutine %d\n", round, id)

		gate.wait()

		fmt.Printf("Round %d: Part B, goroutine %d\n", round, id)
	}
}

func main() {
	const totalRoutines = 10
	const rounds = 3

	gate := createBarrier(totalRoutines)
	var wg sync.WaitGroup
	wg.Add(totalRoutines)

	for id := 0; id < totalRoutines; id++ {
		go doStuff(id, rounds, gate, &wg)
	}

	wg.Wait()
}
