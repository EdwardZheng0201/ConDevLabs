# Lab 2 – Go Concurrency Essentials

This lab has five Go examples. They cover updating a shared counter, using a channel to make two goroutines wait for each other, and using a semaphore to limit how many tasks can work at once.

Lab 2 on GitHub https://github.com/EdwardZheng0201/ConDevLabs/tree/main/Go%20Concurrency%20Essential%20Lab

## Running it

Open PowerShell in this folder with Go 1.25 or newer. Run each command separately because each example has its own *main* function. The first command downloads the dependency used by the Collatz example.

{

  go mod download

  go run atomic.go

  go run mutex.go

  go run signalling.go

  go run semaphore.go

  go run sem-ex.go

}

Both counter programs should print *10000*. The signalling program should print both Part A lines before either Part B line. The channel semaphore allows up to five of its 20 tasks to work at once. The last program prints the Collatz step counts for 1 to 64.

My notes are in *Documentation.md*.
