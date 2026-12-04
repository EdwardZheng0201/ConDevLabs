# Lab 3 Notes

## What the lab asks us to do

1. Start 10 goroutines. Each one does Part A, then stops at a barrier. The first nine to arrive have to wait. When the tenth arrives, all ten can start Part B. The program should print ten Part A lines before any Part B line.

## What I changed and why

I moved the solution into *Barrier/barrier.go*. I kept the mutex and semaphore approach from my earlier version, but put the arrival count, mutex and semaphore in one barrier so they can be shared without global variables. The same number sets both how many goroutines start and how many must arrive.

The semaphore starts with all ten permits taken. After printing Part A, each goroutine locks the mutex, adds one to the arrival count and unlocks. The tenth one gives back all ten permits. Each goroutine then takes one permit and can print Part B.

The goroutines wait for a permit after unlocking. If the first one held the mutex while waiting, the others could never add to the count and open the barrier. The wait group has a separate job: it makes *main* wait for all ten goroutines to finish Part B before exiting.

I added *go.mod* and *go.sum* so the semaphore package is declared in the lab folder.
