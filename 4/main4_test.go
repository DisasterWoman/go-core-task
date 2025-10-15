package main

import (
    "reflect"
    "testing"
)

func TestDifference(t *testing.T) {
    tests := []struct {
        name     string
        slice1   []string
        slice2   []string
        expected []string
    }{
        {
            name:     "basic case",
            slice1:   []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
            slice2:   []string{"banana", "date", "fig"},
            expected: []string{"apple", "cherry", "43", "lead", "gno1"},
        },
        {
            name:     "empty first slice",
            slice1:   []string{},
            slice2:   []string{"banana", "date", "fig"},
            expected: []string{},
        },
        {
            name:     "empty second slice",
            slice1:   []string{"apple", "banana", "cherry"},
            slice2:   []string{},
            expected: []string{"apple", "banana", "cherry"},
        },
        {
            name:     "both slices empty",
            slice1:   []string{},
            slice2:   []string{},
            expected: []string{},
        },
        {
            name:     "no common elements",
            slice1:   []string{"apple", "banana", "cherry"},
            slice2:   []string{"date", "fig", "grape"},
            expected: []string{"apple", "banana", "cherry"},
        },
        {
            name:     "all elements common",
            slice1:   []string{"apple", "banana", "cherry"},
            slice2:   []string{"apple", "banana", "cherry"},
            expected: []string{},
        },
        {
            name:     "with duplicates in first slice",
            slice1:   []string{"apple", "banana", "apple", "cherry"},
            slice2:   []string{"banana"},
            expected: []string{"apple", "cherry"},
        },
        {
            name:     "with numbers and special strings",
            slice1:   []string{"123", "abc", "!@#", "test123"},
            slice2:   []string{"123", "test123"},
            expected: []string{"abc", "!@#"},
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Difference(tt.slice1, tt.slice2)
            
            if !reflect.DeepEqual(result, tt.expected) {
                t.Errorf("Difference(%v, %v) = %v, expected %v", 
                    tt.slice1, tt.slice2, result, tt.expected)
            }
        })
    }
}

func BenchmarkDifference(b *testing.B) {
    slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
    slice2 := []string{"banana", "date", "fig"}
    
    for i := 0; i < b.N; i++ {
        Difference(slice1, slice2)
    }
}