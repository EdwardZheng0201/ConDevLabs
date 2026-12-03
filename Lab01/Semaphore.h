#ifndef SEMAPHORE_H
#define SEMAPHORE_H

#include <chrono>
#include <condition_variable>
#include <mutex>

/// A counting semaphore for handing permits between threads.
class Semaphore {
public:
    explicit Semaphore(unsigned int initialCount = 0)
        : m_count(initialCount) {}

    /// Blocks until a permit is available and consumes it.
    void Wait();

    /// Consumes a permit if one becomes available before the timeout.
    /// Returns false if the wait times out.
    template <typename Rep, typename Period>
    bool Wait(const std::chrono::duration<Rep, Period>& timeout) {
        std::unique_lock<std::mutex> lock(m_mutex);
        if (!m_condition.wait_for(lock, timeout, [this] {
                return m_count > 0;
            })) {
            return false;
        }

        --m_count;
        return true;
    }

    /// Returns a permit and wakes one waiting thread.
    void Signal();

private:
    unsigned int m_count;
    std::mutex m_mutex;
    std::condition_variable m_condition;
};

#endif
