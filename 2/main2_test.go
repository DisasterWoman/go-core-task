package main

import (
	"testing"
)

func TestSliceExample(t *testing.T) {
	testSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	expected := []int{2, 4, 6, 8, 10}
	result := sliceExample(testSlice)

	if len(result) != len(expected) {
		t.Errorf("Expected %d elements, got %d", len(expected), len(result))
	}

	for i, num := range expected {
		if result[i] != num {
			t.Errorf("At index %d: expected %d, got %d", i, num, result[i])
		}
	}
}

func TestSliceExample_Empty(t *testing.T) {
	result := sliceExample([]int{})
	if len(result) != 0 {
		t.Error("Empty slice should return empty result")
	}
}

func TestSliceExample_NoEvens(t *testing.T) {
	result := sliceExample([]int{1, 3, 5, 7, 9})
	if len(result) != 0 {
		t.Error("Should return empty slice when no even numbers")
	}
}

func TestAddElements(t *testing.T) {
	testSlice := []int{1, 2, 3}
	expected := []int{1, 2, 3, 42}
	result := addElements(testSlice, 42)

	if len(result) != len(expected) {
		t.Errorf("Expected %d elements, got %d", len(expected), len(result))
	}

	for i, num := range expected {
		if result[i] != num {
			t.Errorf("At index %d: expected %d, got %d", i, num, result[i])
		}
	}
}

func TestAddElements_Empty(t *testing.T) {
	result := addElements([]int{}, 42)
	if len(result) != 1 || result[0] != 42 {
		t.Error("Should add element to empty slice")
	}
}

func TestCopySlice(t *testing.T) {
	testSlice := []int{1, 2, 3}
	copied := copySlice(testSlice)

	copied[0] = 999

	if testSlice[0] == copied[0] {
		t.Error("Original slice should not change when copy is modified")
	}

	if len(copied) != len(testSlice) {
		t.Error("Copy should have same length as original")
	}
}

func TestCopySlice_Empty(t *testing.T) {
	emptySlice := []int{}
	copied := copySlice(emptySlice)

	if len(copied) != 0 {
		t.Error("Copy of empty slice should be empty")
	}
}

func TestRemoveElement(t *testing.T) {
	testSlice := []int{1, 2, 3, 4, 5}
	expected := []int{1, 2, 3, 5}
	result := removeElement(testSlice, 3) 

	if len(result) != len(expected) {
		t.Errorf("Expected %d elements, got %d", len(expected), len(result))
	}

	for i, num := range expected {
		if result[i] != num {
			t.Errorf("At index %d: expected %d, got %d", i, num, result[i])
		}
	}
}

func TestRemoveElement_InvalidIndex(t *testing.T) {
	testSlice := []int{1, 2, 3}

	result := removeElement(testSlice, -1)
	if len(result) != len(testSlice) {
		t.Error("Slice should not change with negative index")
	}

	result = removeElement(testSlice, 10)
	if len(result) != len(testSlice) {
		t.Error("Slice should not change with out-of-bounds index")
	}
}

func TestRemoveElement_Empty(t *testing.T) {
	result := removeElement([]int{}, 0)
	if len(result) != 0 {
		t.Error("Empty slice should remain empty after remove attempt")
	}
}

func TestGenerateRandomSlice(t *testing.T) {
	slice1 := generateRandomSlice()
	slice2 := generateRandomSlice()

	if len(slice1) != 10 || len(slice2) != 10 {
		t.Error("Generated slices should have length 10")
	}

	allSame := true
	for i := 0; i < 10; i++ {
		if slice1[i] != slice2[i] {
			allSame = false
			break
		}
	}
	if allSame {
		t.Error("Random slices should be different")
	}
}