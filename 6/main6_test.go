package main

import (
	"testing"
	"time"
)

func TestRandomGenerator(t *testing.T) {
	done := make(chan struct{})
	max := 100
	randomCh := RandomGenerator(done, max)
	
	for i := 0; i < 10; i++ {
		select {
		case num := <-randomCh:
			if num < 0 || num >= max {
				t.Errorf("Generated number %d is out of range [0, %d)", num, max)
			}
		case <-time.After(1 * time.Second):
			t.Fatal("Timeout waiting for random number")
		}
	}
	
	close(done)
	
	select {
	case _, ok := <-randomCh:
		if ok {
			t.Error("Channel should be closed after done signal")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Channel should be closed promptly after done signal")
	}
}

func TestRandomGenerator_ZeroMax(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	
	randomCh := RandomGenerator(done, 1)
	
	select {
	case num := <-randomCh:
		if num != 0 {
			t.Errorf("Expected 0 when max=1, got %d", num)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for random number")
	}
}

func TestRandomGenerator_DifferentRanges(t *testing.T) {
	tests := []struct {
		name string
		max  int
	}{
		{"small range", 5},
		{"medium range", 100},
		{"large range", 10000},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			done := make(chan struct{})
			randomCh := RandomGenerator(done, tt.max)
			
			for i := 0; i < 5; i++ {
				select {
				case num := <-randomCh:
					if num < 0 || num >= tt.max {
						t.Errorf("Number %d out of range [0, %d)", num, tt.max)
					}
				case <-time.After(1 * time.Second):
					t.Fatal("Timeout waiting for random number")
				}
			}
			
			close(done)
		})
	}
}

func TestRandomGenerator_ConcurrentUsage(t *testing.T) {
	done := make(chan struct{})
	max := 1000
	randomCh := RandomGenerator(done, max)
	
	results := make(chan int, 10)
	
	for i := 0; i < 3; i++ {
		go func() {
			for j := 0; j < 3; j++ {
				select {
				case num := <-randomCh:
					results <- num
				case <-time.After(1 * time.Second):
					return
				}
			}
		}()
	}
	
	received := 0
	timeout := time.After(2 * time.Second)
	for received < 9 {
		select {
		case num := <-results:
			if num < 0 || num >= max {
				t.Errorf("Number %d out of range [0, %d)", num, max)
			}
			received++
		case <-timeout:
			t.Fatalf("Timeout: received only %d numbers out of 9", received)
		}
	}
	
	close(done)
}

func BenchmarkRandomGenerator(b *testing.B) {
	done := make(chan struct{})
	randomCh := RandomGenerator(done, 1000)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		<-randomCh
	}
	
	b.StopTimer()
	close(done)
}