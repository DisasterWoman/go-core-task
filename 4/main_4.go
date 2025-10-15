package main

import "fmt"

func Difference(slice1, slice2 []string) []string {
    excludeSet := make(map[string]struct{})
    for _, item := range slice2 {
        excludeSet[item] = struct{}{}
    }

    seen := make(map[string]struct{})
    result := make([]string, 0) 

    for _, item := range slice1 {
        if _, excluded := excludeSet[item]; !excluded {
            if _, alreadyAdded := seen[item]; !alreadyAdded {
                seen[item] = struct{}{}
                result = append(result, item)
            }
        }
    }
    return result
}

func main() {
    slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
    slice2 := []string{"banana", "date", "fig"}
    
    diff := Difference(slice1, slice2)
    fmt.Println("Elements present in the first slice but absent in the second:", diff)
} 