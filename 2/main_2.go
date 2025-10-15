package main

import (
	"fmt"
	"math/rand"
	"time"
)

func generateRandomSlice() []int {
	source := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(source)

	slice := make([]int, 10)
	for i := 0; i < 10; i++ {
		slice[i] = rng.Intn(100) 
	}
	return slice
}

func sliceExample(slice []int) []int {
	var result []int
	for _, num := range slice {
		if num%2 == 0 {
			result = append(result, num)
		}
	}
	return result
}

func addElements(slice []int, num int) []int {
	return append(slice, num)
}

func copySlice(slice []int) []int {
	newSlice := make([]int, len(slice))
	copy(newSlice, slice)
	return newSlice
}

func removeElement(slice []int, index int) []int {
	if index < 0 || index >= len(slice) {
		return slice 
	}
	return append(slice[:index], slice[index+1:]...)
}

func main() {
	originalSlice := generateRandomSlice()
	fmt.Println("1. Original slice:", originalSlice)

	evens := sliceExample(originalSlice)
	fmt.Println("2. Even numbers:", evens)

	withAdded := addElements(originalSlice, 42)
	fmt.Println("3. Slice with added element (42):", withAdded)

	copied := copySlice(originalSlice)
	fmt.Println("4. Copied slice:", copied)

	copied[0] = 999
	fmt.Println("5. After modifying the copy:")
	fmt.Println("   Original slice:", originalSlice)
	fmt.Println("   Copied slice:", copied)

	withRemoved := removeElement(originalSlice, 3)
	fmt.Println("6. Slice after removing element at index 3:", withRemoved)

	fmt.Println("7. Boundary cases:")
	fmt.Println("   Remove invalid index (-1):", removeElement(originalSlice, -1))
	fmt.Println("   Remove invalid index (100):", removeElement(originalSlice, 100))

	fmt.Println("\n8. Additional demonstration:")
	emptySlice := []int{}
	fmt.Println("   Empty slice:", emptySlice)
	fmt.Println("   Even numbers from empty:", sliceExample(emptySlice))
	fmt.Println("   Add to empty:", addElements(emptySlice, 10))
}