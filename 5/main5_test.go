package main

import (
	"testing"
)

func TestFindIntersection(t *testing.T) {
	tests := []struct {
		name           string
		slice1         []int
		slice2         []int
		expectedBool   bool
		expectedSlice  []int
	}{
		{
			name:           "basic example from assignment",
			slice1:         []int{65, 3, 58, 678, 64},
			slice2:         []int{64, 2, 3, 43},
			expectedBool:   true,
			expectedSlice:  []int{64, 3},
		},
		{
			name:           "no intersection",
			slice1:         []int{1, 2, 3},
			slice2:         []int{4, 5, 6},
			expectedBool:   false,
			expectedSlice:  []int{}, 
		},
		{
			name:           "all elements intersect",
			slice1:         []int{1, 2, 3},
			slice2:         []int{1, 2, 3},
			expectedBool:   true,
			expectedSlice:  []int{1, 2, 3},
		},
		{
			name:           "empty first slice",
			slice1:         []int{},
			slice2:         []int{1, 2, 3},
			expectedBool:   false,
			expectedSlice:  []int{},
		},
		{
			name:           "empty second slice",
			slice1:         []int{1, 2, 3},
			slice2:         []int{},
			expectedBool:   false,
			expectedSlice:  []int{},
		},
		{
			name:           "both slices empty",
			slice1:         []int{},
			slice2:         []int{},
			expectedBool:   false,
			expectedSlice:  []int{},
		},
		{
			name:           "with duplicates in both slices",
			slice1:         []int{1, 2, 2, 3, 3, 3},
			slice2:         []int{2, 2, 3, 4, 4},
			expectedBool:   true,
			expectedSlice:  []int{2, 3},
		},
		{
			name:           "single element intersection",
			slice1:         []int{1, 2, 3, 4, 5},
			slice2:         []int{5, 6, 7, 8},
			expectedBool:   true,
			expectedSlice:  []int{5},
		},
		{
			name:           "negative numbers",
			slice1:         []int{-1, -2, -3},
			slice2:         []int{-2, -4, -5},
			expectedBool:   true,
			expectedSlice:  []int{-2},
		},
		{
			name:           "mixed positive and negative",
			slice1:         []int{-1, 0, 1},
			slice2:         []int{0, 2, 3},
			expectedBool:   true,
			expectedSlice:  []int{0},
		},
		{
			name:           "large numbers",
			slice1:         []int{1000000, 2000000},
			slice2:         []int{2000000, 3000000},
			expectedBool:   true,
			expectedSlice:  []int{2000000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasIntersection, intersection := FindIntersection(tt.slice1, tt.slice2)
			
			if hasIntersection != tt.expectedBool {
				t.Errorf("FindIntersection(%v, %v) bool = %t, expected %t", 
					tt.slice1, tt.slice2, hasIntersection, tt.expectedBool)
			}
			
			if !slicesEqual(intersection, tt.expectedSlice) {
				t.Errorf("FindIntersection(%v, %v) slice = %v, expected %v", 
					tt.slice1, tt.slice2, intersection, tt.expectedSlice)
			}
		})
	}
}

func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestFindIntersection_OrderIndependence(t *testing.T) {
	slice1 := []int{1, 2, 3}
	slice2 := []int{3, 2, 4}
	
	hasIntersection1, intersection1 := FindIntersection(slice1, slice2)
	hasIntersection2, intersection2 := FindIntersection(slice2, slice1)
	
	if hasIntersection1 != hasIntersection2 {
		t.Error("Intersection detection should be commutative")
	}
	
	if len(intersection1) != len(intersection2) {
		t.Error("Intersection size should be the same regardless of order")
	}
}

func BenchmarkFindIntersection(b *testing.B) {
	slice1 := []int{65, 3, 58, 678, 64, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	slice2 := []int{64, 2, 3, 43, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		FindIntersection(slice1, slice2)
	}
}