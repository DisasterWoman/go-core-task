package main

import (
	"fmt"
	"time"
)

func NumberPipeline(input <-chan uint8, output chan<- float64) {
	go func() {
		defer close(output)
		for num := range input {
			floatNum := float64(num)
			cubed := floatNum * floatNum * floatNum
			output <- cubed
		}
	}()
}

func main() {
	input := make(chan uint8)
	output := make(chan float64)

	NumberPipeline(input, output)

	go func() {
		defer close(input)
		numbers := []uint8{1, 2, 3, 4, 5, 10, 15, 20}
		for _, num := range numbers {
			fmt.Printf("Sending to input: %d\n", num)
			input <- num
			time.Sleep(100 * time.Millisecond)
		}
	}()

	fmt.Println("Receiving cubed numbers:")
	for cubed := range output {
		fmt.Printf("Received cubed: %.2f\n", cubed)
	}

	fmt.Println("Pipeline completed!")
}