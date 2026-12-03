# Lab 1 – Semaphores

This lab has two small C++ programs. One makes two threads print in order. The other lets 100 threads update the same counter safely.

Lab 1 on GitHub https://github.com/EdwardZheng0201/ConDevLabs/tree/main/Lab01

## Running it

In this folder, run these commands in PowerShell with MinGW installed.

{
  mingw32-make -f Makefile2 all
  .\helloThreads.exe
  .\mutualEx.exe
}

In the first program, *I must print first* should appear before *This will appear second*. In the second, the final count should be *100000*.

My notes are in *Documentation.md*. To generate the source docs, run *doxygen Doxyfile* and open *doxygen-output/html/index.html*.

The starter code came from Joseph Kehoe’s Blackboard materials. The repository licence is in *../LICENSE*.
