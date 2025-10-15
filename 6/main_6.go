package main

import (
	"fmt"
	"math/rand"
	"time"
)

func RandomGenerator(done <-chan struct{}, max int) <-chan int {
	ch := make(chan int)
	
	go func() {
		defer close(ch)
		
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		
		for {
			select {
			case ch <- rng.Intn(max):
			case <-done:
				return
			}
		}
	}()
	
	return ch
}

func main() {
	done := make(chan struct{})
	randomCh := RandomGenerator(done, 100)
	
	fmt.Println("Generating 10 random numbers:")
	for i := 0; i < 10; i++ {
		num := <-randomCh
		fmt.Printf("Received: %d\n", num)
	}
	
	close(done)
	fmt.Println("Generator stopped")
	
	done2 := make(chan struct{})
	randomCh2 := RandomGenerator(done2, 50)
	
	timeout := time.After(100 * time.Millisecond)
numbersLoop:
	for {
		select {
		case num := <-randomCh2:
			fmt.Printf("Received: %d\n", num)
		case <-timeout:
			fmt.Println("Timeout reached")
			close(done2)
			break numbersLoop
		}
	}
}