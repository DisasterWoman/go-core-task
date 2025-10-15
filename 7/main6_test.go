package main

import (
	"sync"
	"testing"
	"time"
)

func TestMergeChannels(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		defer close(ch1)
		ch1 <- 1
		ch1 <- 2
		ch1 <- 3
	}()

	go func() {
		defer close(ch2)
		ch2 <- 4
		ch2 <- 5
	}()

	go func() {
		defer close(ch3)
		ch3 <- 6
	}()

	merged := MergeChannels(ch1, ch2, ch3)

	expected := map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 6: true}
	received := make(map[int]bool)

	for value := range merged {
		received[value] = true
	}

	if len(received) != len(expected) {
		t.Errorf("Expected %d values, received %d", len(expected), len(received))
	}

	for val := range expected {
		if !received[val] {
			t.Errorf("Value %d not received", val)
		}
	}
}

func TestMergeChannels_SingleChannel(t *testing.T) {
	ch := make(chan int)

	go func() {
		defer close(ch)
		ch <- 1
		ch <- 2
	}()

	merged := MergeChannels(ch)

	var results []int
	for value := range merged {
		results = append(results, value)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 values, got %d", len(results))
	}
}

func TestMergeChannels_NoChannels(t *testing.T) {
	merged := MergeChannels()

	select {
	case _, ok := <-merged:
		if ok {
			t.Error("Channel should be closed when no input channels")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Channel should be immediately closed when no input channels")
	}
}

func TestMergeChannels_EmptyChannels(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		close(ch1)
	}()
	go func() {
		close(ch2)
	}()

	merged := MergeChannels(ch1, ch2)

	select {
	case _, ok := <-merged:
		if ok {
			t.Error("Merged channel should be closed when all input channels are closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Merged channel should close promptly")
	}
}

func TestMergeChannels_Concurrent(t *testing.T) {
	const numChannels = 10
	const valuesPerChannel = 5

	channels := make([]<-chan int, numChannels)
	var wg sync.WaitGroup

	for i := 0; i < numChannels; i++ {
		ch := make(chan int)
		channels[i] = ch

		wg.Add(1)
		go func(channelNum int, c chan int) {
			defer wg.Done()
			defer close(c)

			for j := 0; j < valuesPerChannel; j++ {
				c <- channelNum*100 + j
				time.Sleep(10 * time.Millisecond)
			}
		}(i, ch)
	}

	merged := MergeChannels(channels...)

	received := make(map[int]bool)
	totalExpected := numChannels * valuesPerChannel

	for value := range merged {
		received[value] = true
	}

	if len(received) != totalExpected {
		t.Errorf("Expected %d values, received %d", totalExpected, len(received))
	}

	wg.Wait()
}

func TestMergeChannels_OrderIndependence(t *testing.T) {
	ch1 := make(chan int, 2)
	ch2 := make(chan int, 2)

	ch1 <- 1
	ch1 <- 2
	ch2 <- 3
	ch2 <- 4

	close(ch1)
	close(ch2)

	merged := MergeChannels(ch1, ch2)

	count := 0
	for range merged {
		count++
	}

	if count != 4 {
		t.Errorf("Expected 4 values, got %d", count)
	}
}

func BenchmarkMergeChannels(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ch1 := make(chan int, 10)
		ch2 := make(chan int, 10)
		ch3 := make(chan int, 10)

		for j := 0; j < 10; j++ {
			ch1 <- j
			ch2 <- j + 10
			ch3 <- j + 20
		}

		close(ch1)
		close(ch2)
		close(ch3)

		merged := MergeChannels(ch1, ch2, ch3)

		for range merged {
		}
	}
}