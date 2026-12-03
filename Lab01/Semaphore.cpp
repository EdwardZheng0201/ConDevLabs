#include "Semaphore.h"

void Semaphore::Wait() {
    std::unique_lock<std::mutex> lock(m_mutex);
    m_condition.wait(lock, [this] {
        return m_count > 0;
    });
    --m_count;
}

void Semaphore::Signal() {
    {
        std::lock_guard<std::mutex> lock(m_mutex);
        ++m_count;
    }
    m_condition.notify_one();
}
