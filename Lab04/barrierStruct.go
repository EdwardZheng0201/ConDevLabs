// Based on Dr. Joseph Kehoe's barrier templates.
// See the copyright notice in barrier2.go and the GPL text in LICENSE.

package main

import "sync/atomic"

// A barrier is reused by the same number of goroutines in every round.
type barrier struct {
	total         int64
	count         atomic.Int64
	arrivalGate   chan struct{}
	departureGate chan struct{}
}

func createBarrier(total int) *barrier {
	if total < 1 {
		panic("barrier needs at least one goroutine")
	}

	b := &barrier{
		total:         int64(total),
		arrivalGate:   make(chan struct{}, 1),
		departureGate: make(chan struct{}, 1),
	}
	// A gate holds one token when open. Only the departure gate starts open.
	b.departureGate <- struct{}{}
	return b
}

func (b *barrier) wait() {
	if b.count.Add(1) == b.total {
		// The last arrival closes the departure gate and opens the arrival gate.
		<-b.departureGate
		b.arrivalGate <- struct{}{}
	}
	<-b.arrivalGate
	b.arrivalGate <- struct{}{}

	if b.count.Add(-1) == 0 {
		// The last worker to leave phase one resets the gates for the next round.
		<-b.arrivalGate
		b.departureGate <- struct{}{}
	}
	<-b.departureGate
	b.departureGate <- struct{}{}
}
