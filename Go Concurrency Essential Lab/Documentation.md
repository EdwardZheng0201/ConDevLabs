# Lab 2 Notes

## What the lab covers

1. In *atomic.go*, start 10 goroutines that share a counter starting at zero. Each goroutine adds 1 a total of 1,000 times. Use an atomic operation for each addition. The main goroutine should wait for all 10 to finish and print 10 × 1,000 = 10,000.

2. In *mutex.go*, repeat the same exercise with a mutex around each addition. The final count should still be 10,000.

3. In *signalling.go*, have two goroutines print Part A and wait for each other before printing Part B. Both Part A lines should appear before either Part B line. Within each pair, either goroutine can print first.

4. In *semaphore.go*, start 20 tasks. Each task prints its number and pauses for two seconds to stand in for work. Use a channel as a semaphore so at most five tasks can be in that part of the program at the same time.

5. In *sem-ex.go*, count how many Collatz steps it takes each number from 1 to 64 to reach 1. Each step halves an even number or multiplies an odd number by 3 and adds 1. Use a semaphore to keep the number of calculations running at once within the limit set by the program.

## What I changed and why

1. In *atomic.go*, I made the counter and wait group local to *main* and passed them to the goroutines. The goroutines use *atomic.Int64.Add* to update the counter. If two ordinary additions read 17 at the same time, both could write 18, so two additions would only raise the total by one. An atomic add keeps the read and update together. The wait group makes *main* wait before printing the final count.

2. In *mutex.go*, I made the shared counter, mutex and wait group local to *main*. Each goroutine uses the same mutex. It locks before adding 1 and unlocks immediately after, so the next goroutine reads the updated value.

3. In *signalling.go*, I removed the five second pause. The first goroutine sends on an unbuffered channel after printing Part A. The second receives after printing its own Part A. The send and receive can only finish when both goroutines get there, so they can both move on to Part B at that point.

4. In *semaphore.go*, I finished the semaphore type by adding its constructor and the *acquire* and *release* methods. Taking a slot means putting an empty value into a channel with room for five values. When the channel is full, the next task waits. Each task gives its slot back when it finishes so another can start.

5. I kept the supplied code in *sem-ex.go*. It uses *runtime.GOMAXPROCS(0)* to set the number of permits. It takes one permit before starting each calculation and waits for all the permits to come back before printing the results. I added *go.mod* and *go.sum* so Go can load the same version of *golang.org/x/sync* when running the example.
