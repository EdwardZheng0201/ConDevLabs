/// @file
/// Demonstrates mutual exclusion while updating a shared counter.
#include "Semaphore.h"

#include <functional>
#include <iostream>
#include <thread>
#include <vector>

namespace {

const int threadCount = 100;
const int updatesPerThread = 1000;
int sharedVariable = 0;

/// Protects each shared counter increment with the semaphore.
void updateTask(Semaphore& semaphore, int updateCount) {
    for (int i = 0; i < updateCount; ++i) {
        semaphore.Wait();
        ++sharedVariable;
        semaphore.Signal();
    }
}

}  // namespace

int main() {
    Semaphore semaphore(1);
    std::vector<std::thread> threads;
    threads.reserve(threadCount);

    for (int i = 0; i < threadCount; ++i) {
        threads.emplace_back(updateTask, std::ref(semaphore), updatesPerThread);
    }

    std::cout << "Launched from the main thread" << std::endl;

    for (std::thread& thread : threads) {
        thread.join();
    }

    std::cout << "Final shared value: " << sharedVariable << std::endl;
    return 0;
}
