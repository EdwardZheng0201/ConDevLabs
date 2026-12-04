# Lab 6 Notes

## What the lab asks us to do

1. Share a buffer that holds up to 20 events. A producer has to wait if the buffer is full. A consumer has to wait if the buffer is empty. Only one thread should change the queue at a time.

2. Run 100 threads as 50 producers and 50 consumers. Each producer makes 10 events and each consumer takes 10, so all 500 events should be consumed, with no missing or repeated IDs.

## What I changed and why

1. In *SafeBuffer.h*, I added a queue, a mutex and two semaphores. The spaces semaphore starts at 20, and the items semaphore starts at zero. A producer takes a space before adding an event and signals an item after it unlocks the mutex. A consumer waits for an item before locking, then signals that a space is free after removing the event. Waiting before locking leaves the other kind of thread free to change the queue. I reused the supplied *Semaphore.h* and *Semaphore.cpp*.

2. In *Event.h*, I added an event with an ID. In *main.cpp*, each producer gets a separate group of 10 IDs and each consumer saves the IDs it handles in its own result list. The consumer handles its event after the buffer has been unlocked. Once the threads have joined, I check that each of the 500 IDs was seen once.

   I added the build and run steps to *README.md*, put the GPL text in *LICENSE* and made *.gitignore* ignore the executable produced by the build command.
