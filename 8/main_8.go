package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

type CustomWaitGroup struct {
	counter int32
	done    chan struct{}
	mu      chan struct{}
}

func NewCustomWaitGroup() *CustomWaitGroup {
	return &CustomWaitGroup{
		done: make(chan struct{}),
		mu:   make(chan struct{}, 1),
	}
}

func (wg *CustomWaitGroup) Add(delta int) {
	wg.mu <- struct{}{}
	defer func() { <-wg.mu }()

	newCounter := atomic.AddInt32(&wg.counter, int32(delta))

	if newCounter < 0 {
		panic("negative counter")
	}

	if newCounter == 0 {
		select {
		case <-wg.done:
		default:
			close(wg.done)
		}
	}
}

func (wg *CustomWaitGroup) Done() {
	wg.Add(-1)
}

func (wg *CustomWaitGroup) Wait() {
	<-wg.done
}

func (wg *CustomWaitGroup) GetCounter() int32 {
	return atomic.LoadInt32(&wg.counter)
}

func main() {
	wg := NewCustomWaitGroup()

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Goroutine %d started\n", id)
			time.Sleep(time.Duration(id) * 100 * time.Millisecond)
			fmt.Printf("Goroutine %d finished\n", id)
		}(i)
	}

	fmt.Println("Main waiting for all goroutines...")
	wg.Wait()
	fmt.Println("All goroutines completed!")

	fmt.Println("\nTesting with zero counter:")
	wg2 := NewCustomWaitGroup()
	wg2.Wait()
	fmt.Println("Wait on zero counter completed immediately")
}