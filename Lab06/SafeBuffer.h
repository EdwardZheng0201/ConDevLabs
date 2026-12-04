/* SafeBuffer.h ---
 *
 * Filename: SafeBuffer.h
 * Description:
 * Author: Joseph
 * Maintainer:
 * Created: Tue Jan  8 12:30:23 2019 (+0000)
 * Version:
 * Package-Requires: ()
 * Last-Updated: Tue Jan  8 12:30:25 2019 (+0000)
 *           By: Joseph
 *     Update #: 1
 * URL:
 * Doc URL:
 * Keywords:
 * Compatibility:
 *
 */

/* Commentary:
 *
 *
 *
 */

/* Change Log:
 *
 *
 */

/* This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or (at
 * your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but
 * WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU
 * General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with GNU Emacs.  If not, see <http://www.gnu.org/licenses/>.
 */

/* Code: */



// Modified for Lab 6 on 4 December 2026: added the finite, thread-safe buffer.

#ifndef LAB06_SAFE_BUFFER_H
#define LAB06_SAFE_BUFFER_H

#include "Semaphore.h"

#include <mutex>
#include <queue>
#include <stdexcept>
#include <type_traits>
#include <utility>

template<typename T>
class SafeBuffer {
    static_assert(std::is_nothrow_move_constructible<T>::value,
                  "SafeBuffer needs items that can be moved without throwing");

public:
    explicit SafeBuffer(unsigned int capacity) : spaces_(capacity) {
        if (capacity == 0) {
            throw std::invalid_argument("buffer capacity must be positive");
        }
    }

    void put(T item) {
        // Wait for space before taking the mutex so a consumer can make room.
        spaces_.Wait();
        try {
            std::lock_guard<std::mutex> lock(mutex_);
            queue_.push(std::move(item));
        } catch (...) {
            spaces_.Signal();
            throw;
        }
        items_.Signal();
    }

    T get() {
        // Wait for an item before taking the mutex so a producer can add one.
        items_.Wait();
        std::unique_lock<std::mutex> lock(mutex_);
        T item = std::move(queue_.front());
        queue_.pop();
        lock.unlock();
        spaces_.Signal();
        return item;
    }

private:
    std::queue<T> queue_;
    std::mutex mutex_;
    Semaphore items_{0};
    Semaphore spaces_;
};

#endif

/* SafeBuffer.h ends here */
