package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCustomWaitGroup_Basic(t *testing.T) {
	wg := NewCustomWaitGroup()
	const numGoroutines = 5

	wg.Add(numGoroutines)

	var counter int32
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			atomic.AddInt32(&counter, 1)
		}()
	}

	wg.Wait()

	if counter != numGoroutines {
		t.Errorf("Expected %d goroutines to complete, got %d", numGoroutines, counter)
	}
}

func TestCustomWaitGroup_ZeroCounter(t *testing.T) {
	wg := NewCustomWaitGroup()

	done := make(chan bool)
	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Error("Wait on zero counter should complete immediately")
	}
}

func TestCustomWaitGroup_NegativeCounter(t *testing.T) {
	wg := NewCustomWaitGroup()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic when counter goes negative")
		}
	}()

	wg.Add(-1)
}

func TestCustomWaitGroup_ConcurrentAdd(t *testing.T) {
	wg := NewCustomWaitGroup()
	const numAdds = 100

	var wgSync sync.WaitGroup
	for i := 0; i < numAdds; i++ {
		wgSync.Add(1)
		go func() {
			defer wgSync.Done()
			wg.Add(1)
		}()
	}
	wgSync.Wait()

	if wg.GetCounter() != int32(numAdds) {
		t.Errorf("Expected counter %d, got %d", numAdds, wg.GetCounter())
	}

	for i := 0; i < numAdds; i++ {
		wgSync.Add(1)
		go func() {
			defer wgSync.Done()
			wg.Done()
		}()
	}
	wgSync.Wait()

	if wg.GetCounter() != 0 {
		t.Errorf("Expected counter 0, got %d", wg.GetCounter())
	}
}

func TestCustomWaitGroup_MultipleWait(t *testing.T) {
	wg := NewCustomWaitGroup()
	const numGoroutines = 3

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			time.Sleep(50 * time.Millisecond)
		}()
	}

	done := make(chan bool, 3)
	for i := 0; i < 3; i++ {
		go func() {
			wg.Wait()
			done <- true
		}()
	}

	for i := 0; i < 3; i++ {
		select {
		case <-done:
		case <-time.After(200 * time.Millisecond):
			t.Error("All Wait calls should complete")
		}
	}
}

func TestCustomWaitGroup_GetCounter(t *testing.T) {
	wg := NewCustomWaitGroup()

	if wg.GetCounter() != 0 {
		t.Error("Initial counter should be 0")
	}

	wg.Add(3)
	if wg.GetCounter() != 3 {
		t.Error("Counter should be 3 after Add(3)")
	}

	wg.Done()
	if wg.GetCounter() != 2 {
		t.Error("Counter should be 2 after Done()")
	}

	wg.Add(-2)
	if wg.GetCounter() != 0 {
		t.Error("Counter should be 0 after Add(-2)")
	}
}

func TestCustomWaitGroup_Reuse(t *testing.T) {
	wg := NewCustomWaitGroup()

	wg.Add(2)
	go func() {
		time.Sleep(10 * time.Millisecond)
		wg.Done()
	}()
	go func() {
		time.Sleep(10 * time.Millisecond)
		wg.Done()
	}()
	wg.Wait()

	wg2 := NewCustomWaitGroup()
	wg2.Add(1)
	go func() {
		wg2.Done()
	}()
	wg2.Wait()
}

func BenchmarkCustomWaitGroup(b *testing.B) {
	for i := 0; i < b.N; i++ {
		wg := NewCustomWaitGroup()
		wg.Add(1)
		go func() {
			wg.Done()
		}()
		wg.Wait()
	}
}

func BenchmarkCustomWaitGroup_Parallel(b *testing.B) {
	wg := NewCustomWaitGroup()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			wg.Add(1)
			go func() {
				wg.Done()
			}()
		}
	})
	wg.Wait()
}