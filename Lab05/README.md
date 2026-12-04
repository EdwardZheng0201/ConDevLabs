# Lab 5 – Dining Philosophers

Five philosophers share five forks. Each philosopher thinks, waits for the two forks beside them, eats and returns both forks. This demo stops after each philosopher has eaten three times.

Lab 5 on GitHub https://github.com/EdwardZheng0201/ConDevLabs/tree/main/Lab05

## Running it

Open PowerShell in this folder with Go 1.19 or newer. The program uses only the Go standard library.

{

  go run .

}

The order can vary between runs. Each philosopher should start and finish meals 1, 2 and 3. Philosophers who do not share a fork can eat at the same time.

The Go program is in *dinPhil.go*. My notes are in *Documentation.md*.

## Licence

The starter code is by Joseph Kehoe and is marked GPL. The full GNU General Public License version 3 text is in *LICENSE*.
