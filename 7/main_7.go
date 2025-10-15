package main

import (
	"fmt"
	"sync"
	"time"
)

func MergeChannels(channels ...<-chan int) <-chan int {
	merged := make(chan int)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for value := range c {
				merged <- value
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		defer close(ch1)
		for i := 1; i <= 3; i++ {
			ch1 <- i
			time.Sleep(100 * time.Millisecond)
		}
	}()

	go func() {
		defer close(ch2)
		for i := 4; i <= 6; i++ {
			ch2 <- i
			time.Sleep(150 * time.Millisecond)
		}
	}()

	go func() {
		defer close(ch3)
		for i := 7; i <= 9; i++ {
			ch3 <- i
			time.Sleep(200 * time.Millisecond)
		}
	}()

	merged := MergeChannels(ch1, ch2, ch3)

	fmt.Println("Merged channel output:")
	for value := range merged {
		fmt.Printf("Received: %d\n", value)
	}

	fmt.Println("All channels processed")
}