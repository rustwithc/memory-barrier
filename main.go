package main

import (
	"fmt"
	"time"
	"memory-barrier/barrier"
	"math/rand"
)	



func main() {
	fmt.Println("Hello, World!")

	var mb *barrier.MemBarrier = barrier.NewMemBarrier(5)

	for i := range 5 {
		go func() {
			r := rand.New(rand.NewSource(time.Now().UnixNano()))
			for j := range 25 {
				sleepTime := time.Duration(r.Intn(10)) * time.Second
				time.Sleep(sleepTime)
				barrier.MemoryBarrier(mb)
				fmt.Println("Hello from a goroutine number", i, "iteration", j)
			}
		}()
	}
	time.Sleep(500 * time.Second)
}