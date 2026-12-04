# Lab 4 Notes

## What the lab asks us to do

1. Change the simple barrier so it counts arrivals with an atomic variable. Ten goroutines do Part A and wait for each other. In each round, all ten have to finish Part A before anyone starts Part B.

2. Make the same barrier work for more than one round. The same ten goroutines do three rounds, and a goroutine that finishes early must still wait for the other nine at the barrier on the next round.

## What I changed and why

1. In *barrierStruct.go*, I put the shared count and channels inside the barrier type. Each arrival adds 1 with *atomic.Int64.Add*. The result tells that goroutine how many have arrived, so the one that gets 10 can open the first gate.

2. In *barrierStruct.go*, I used two channels as gates. Each open gate has one token. A goroutine takes the token to pass and puts it back for the next one. The tenth arrival closes the second gate before opening the first. After passing the first gate, each goroutine subtracts 1 from the count. The one that gets zero closes the first gate before opening the second. This resets the barrier before any goroutine can return and use it again.

   In *barrier2.go*, I changed the demo to create one barrier and pass it to the ten goroutines. Each goroutine runs through the same loop three times. I added the round number to the output so I can check the order within each round.
