# Lab 1 Notes

## What the lab asks us to do

Complete two C++ exercises using a semaphore.

1. In *helloThreads.cpp*, start two threads and use a semaphore to make the first task print before the second task.

2. In *mutualEx.cpp*, start with a counter of 0 and have 100 threads share it. Each thread adds 1 exactly 1,000 times. Use a semaphore to let one thread update the counter at a time, then print the final count once all threads finish. The expected count is 100 × 1,000 = 100,000.

## What I changed and why

In *helloThreads.cpp*, I started the semaphore at 0. The second task waits for a permit. The first task prints its message and then signals, so the second task can carry on. The short delay makes the wait easier to see.

In *mutualEx.cpp*, I started the semaphore at 1. Each thread takes the permit before it reads the counter, adds 1, and writes the new value. It gives the permit back when all three steps are done, so the next thread reads the updated value. The main thread waits for all 100 workers before printing the total.

Both programs use the same *Semaphore.h* and *Semaphore.cpp*. A mutex protects the permit count, and a condition variable lets a thread sleep while it waits for a permit. I updated the three Makefiles to link that shared code. I also added comments and a *Doxyfile* so Doxygen can generate the source docs.
