# Lab 4 – Reusable Barrier

Ten goroutines do three rounds of work using the same barrier each time. In each round, all ten do Part A before any of them starts Part B.

Lab 4 on GitHub https://github.com/EdwardZheng0201/ConDevLabs/tree/main/Lab04

## Running it

Open PowerShell in this folder with Go 1.19 or newer.

{

  go run .

}

Check the round number on each line. For each round, all ten Part A lines should come before the first Part B line. A fast goroutine can print Part A for the next round while another is still printing Part B for the previous round.

The demo is in *barrier2.go* and the shared barrier is in *barrierStruct.go*. My notes are in *Documentation.md*.

## Licence

The channel template is copyright Dr. Joseph Kehoe and is licensed under the GNU General Public License, version 3 or later. See the notice in *barrier2.go* and the full text in *LICENSE*.
