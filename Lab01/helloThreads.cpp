/// @file
/// Demonstrates one-way signalling between two threads.
#include "Semaphore.h"

#include <chrono>
#include <functional>
#include <iostream>
#include <thread>

/// Prints the first message and signals the waiting task.
void taskOne(Semaphore& semaphore, std::chrono::seconds delay) {
    std::this_thread::sleep_for(delay);
    std::cout << "I must print first" << std::endl;
    semaphore.Signal();
}

/// Waits for the first task before printing the second message.
void taskTwo(Semaphore& semaphore) {
    semaphore.Wait();
    std::cout << "This will appear second" << std::endl;
}

int main() {
    Semaphore semaphore(0);
    const std::chrono::seconds taskOneDelay(1);

    std::thread second(taskTwo, std::ref(semaphore));
    std::thread first(taskOne, std::ref(semaphore), taskOneDelay);

    std::cout << "Launched from the main thread" << std::endl;

    first.join();
    second.join();
    return 0;
}
