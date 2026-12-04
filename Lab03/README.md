# Lab 3 – Simple Barrier

Ten goroutines do Part A and wait for each other. Part B starts after all ten have finished Part A.

Lab 3 on GitHub https://github.com/EdwardZheng0201/ConDevLabs/tree/main/Lab03

## Running it

Open PowerShell in this folder with Go 1.25 or newer. Run each command separately.

{

  go mod download

  go run ./Barrier

}

You should see ten *Part A* lines before any *Part B* lines. The order of the goroutine numbers within each part can vary.

The solution is in *Barrier/barrier.go*. The supplied *rendezvous.go* is a separate starter example. My notes are in *Documentation.md*.

## Licence

The barrier template is copyright Dr. Joseph Kehoe and is licensed under the GNU General Public License, version 3 or later. The notice is at the top of *Barrier/barrier.go* and the full GPL text is in *LICENSE* in this folder.

I worked with Feng Guanshuo to discuss the ideas and help translate the instructions.
