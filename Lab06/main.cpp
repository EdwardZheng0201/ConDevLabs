#include "Event.h"
#include "SafeBuffer.h"

#include <array>
#include <functional>
#include <iostream>
#include <memory>
#include <thread>
#include <vector>

constexpr int threadCount = 100;
constexpr int producerCount = threadCount / 2;
constexpr int consumerCount = threadCount / 2;
constexpr unsigned int bufferCapacity = 20;
constexpr int eventsPerThread = 10;
constexpr int totalEvents = producerCount * eventsPerThread;

using EventBuffer = SafeBuffer<std::shared_ptr<Event>>;
using ConsumerResults = std::array<int, eventsPerThread>;

// Each producer gets a separate range of event IDs.
void producer(EventBuffer& buffer, int producerId) {
    const int firstId = producerId * eventsPerThread;
    for (int i = 0; i < eventsPerThread; ++i) {
        buffer.put(std::make_shared<Event>(firstId + i));
    }
}

void consumer(EventBuffer& buffer, ConsumerResults& results) {
    for (int& id : results) {
        // Process the removed event outside the buffer lock.
        auto event = buffer.get();
        id = event->consume();
    }
}

int main() {
    EventBuffer buffer(bufferCapacity);
    std::vector<ConsumerResults> results(consumerCount);
    std::vector<std::thread> threads;
    threads.reserve(threadCount);

    for (auto& consumerResults : results) {
        threads.emplace_back(consumer, std::ref(buffer), std::ref(consumerResults));
    }
    for (int id = 0; id < producerCount; ++id) {
        threads.emplace_back(producer, std::ref(buffer), id);
    }
    for (auto& thread : threads) {
        thread.join();
    }

    // There are exactly totalEvents result slots. Checking the range and
    // rejecting duplicates proves that all expected event IDs were consumed.
    std::array<bool, totalEvents> seen{};
    for (const auto& consumerResults : results) {
        for (int id : consumerResults) {
            if (id < 0 || id >= totalEvents || seen[id]) {
                std::cerr << "Invalid or duplicate event ID: " << id << '\n';
                return 1;
            }
            seen[id] = true;
        }
    }

    std::cout << "Consumed all " << totalEvents << " events exactly once.\n";
}
