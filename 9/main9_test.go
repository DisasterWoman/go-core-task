package main

import (
	"testing"
	"time"
)

func TestNumberPipeline(t *testing.T) {
	input := make(chan uint8)
	output := make(chan float64)

	NumberPipeline(input, output)

	testCases := []struct {
		input  uint8
		output float64
	}{
		{1, 1},
		{2, 8},
		{3, 27},
		{4, 64},
		{5, 125},
		{10, 1000},
	}

	go func() {
		for _, tc := range testCases {
			input <- tc.input
		}
		close(input)
	}()

	for _, tc := range testCases {
		select {
		case result := <-output:
			if result != tc.output {
				t.Errorf("For input %d expected %.2f, got %.2f", tc.input, tc.output, result)
			}
		case <-time.After(1 * time.Second):
			t.Fatalf("Timeout waiting for output for input %d", tc.input)
		}
	}
}

func TestNumberPipeline_EmptyInput(t *testing.T) {
	input := make(chan uint8)
	output := make(chan float64)

	NumberPipeline(input, output)

	close(input)

	select {
	case _, ok := <-output:
		if ok {
			t.Error("Output channel should be closed when input is closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Output channel should close promptly after input")
	}
}

func TestNumberPipeline_ZeroValue(t *testing.T) {
	input := make(chan uint8)
	output := make(chan float64)

	NumberPipeline(input, output)

	go func() {
		input <- 0
		close(input)
	}()

	select {
	case result := <-output:
		if result != 0 {
			t.Errorf("For input 0 expected 0, got %.2f", result)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for output for input 0")
	}
}

func TestNumberPipeline_MaxUint8(t *testing.T) {
	input := make(chan uint8)
	output := make(chan float64)

	NumberPipeline(input, output)

	maxUint8 := uint8(255)
	expected := float64(maxUint8) * float64(maxUint8) * float64(maxUint8)

	go func() {
		input <- maxUint8
		close(input)
	}()

	select {
	case result := <-output:
		if result != expected {
			t.Errorf("For input %d expected %.2f, got %.2f", maxUint8, expected, result)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for output for max uint8")
	}
}

func TestNumberPipeline_Concurrent(t *testing.T) {
	input := make(chan uint8, 10)
	output := make(chan float64, 10)

	NumberPipeline(input, output)

	numbers := []uint8{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	for _, num := range numbers {
		input <- num
	}
	close(input)

	received := 0
	for range output {
		received++
	}

	if received != len(numbers) {
		t.Errorf("Expected %d results, got %d", len(numbers), received)
	}
}

func TestNumberPipeline_OrderPreservation(t *testing.T) {
	input := make(chan uint8)
	output := make(chan float64)

	NumberPipeline(input, output)

	numbers := []uint8{3, 1, 4, 2}
	expected := []float64{27, 1, 64, 8}

	go func() {
		for _, num := range numbers {
			input <- num
		}
		close(input)
	}()

	for i, expectedValue := range expected {
		select {
		case result := <-output:
			if result != expectedValue {
				t.Errorf("At position %d: expected %.2f, got %.2f", i, expectedValue, result)
			}
		case <-time.After(1 * time.Second):
			t.Fatalf("Timeout waiting for output at position %d", i)
		}
	}
}

func BenchmarkNumberPipeline(b *testing.B) {
	for i := 0; i < b.N; i++ {
		input := make(chan uint8, 100)
		output := make(chan float64, 100)

		NumberPipeline(input, output)

		go func() {
			for j := 0; j < 100; j++ {
				input <- uint8(j % 256)
			}
			close(input)
		}()

		for range output {
		}
	}
}