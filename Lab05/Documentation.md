# Lab 5 Notes

## What the lab asks us to do

1. Seat five philosophers around a table with five forks, one between each pair of neighbours. Each philosopher needs both adjacent forks to eat. Only one person can hold a fork at a time, but two people who need different forks should be able to eat together.

2. Make sure nobody gets stuck. If everyone takes one fork and holds it while waiting for the next, nobody can eat or return a fork. A philosopher who asks for forks also needs to get a turn, even if other philosophers keep asking for more meals.

## What I changed and why

1. In *dinPhil.go*, I kept one channel with room for one value per fork. Putting a value in the channel reserves the fork and taking the value out returns it. The footman gives a philosopher permission to start eating only after it has reserved both forks. It can then serve the next request while that philosopher is still eating.

2. I used the footman idea from the lecture and gave it a request queue. The footman takes requests in the order they enter the queue. Only the footman can reserve a fork, so there cannot be a circle of philosophers each holding one fork. If a fork is busy, the philosopher using it can finish eating and return it without waiting for the footman. Once a request is queued, newer requests cannot pass it.

   I changed the demo to run three meals per philosopher. That gives it a clear end and makes it easy to check that all five philosophers got their turns.
