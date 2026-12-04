# Lab 6 – Producer–Consumer

Fifty producers put events into a shared buffer with room for 20 events. Fifty consumers take the events out. Each thread handles 10 events, so the program checks that all 500 event IDs were consumed once.

Lab 6 on GitHub https://github.com/EdwardZheng0201/ConDevLabs/tree/main/Lab06

## Running it

Open PowerShell in this folder with MinGW g++ installed. Run the two lines inside the braces separately.

{

  g++ -std=c++11 -Wall -Wextra -pedantic -pthread main.cpp Semaphore.cpp -o producerConsumer.exe

  .\producerConsumer.exe

}

The program should print *Consumed all 500 events exactly once.*

*main.cpp* starts the threads and checks the results. *Event.h* defines an event. *SafeBuffer.h* holds the queue and controls access to it. *Semaphore.h* and *Semaphore.cpp* are the semaphore code supplied with the template. My notes are in *Documentation.md*.

## Licence

The starter code is by Joseph Kehoe. The template headers specify the GNU General Public License, version 3 or later. The full text is in *LICENSE*.
